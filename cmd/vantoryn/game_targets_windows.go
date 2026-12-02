//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

type gameTarget struct {
	PID                                  uint32
	HWND                                 uintptr
	Title                                string
	Exe                                  string
	Path                                 string
	Width, Height, AreaWidth, AreaHeight int
}

var enumWindows = user32.NewProc("EnumWindows")
var getWindow = user32.NewProc("GetWindow")
var isWindowVisible = user32.NewProc("IsWindowVisible")
var getWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
var openProcess = kernel32.NewProc("OpenProcess")
var queryFullProcessImageName = kernel32.NewProc("QueryFullProcessImageNameW")
var closeHandle = kernel32.NewProc("CloseHandle")
var getForegroundWindow = user32.NewProc("GetForegroundWindow")
var getExitCodeProcess = kernel32.NewProc("GetExitCodeProcess")

func foregroundTarget(self uint32) gameTarget {
	hwnd, _, _ := getForegroundWindow.Call()
	if hwnd == 0 {
		return gameTarget{}
	}
	var pid uint32
	getWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 || pid == self {
		return gameTarget{}
	}
	target := gameTarget{PID: pid, HWND: hwnd, Title: strings.TrimSpace(windowText(hwnd))}
	if target.Title == "" {
		return gameTarget{}
	}
	process, _, _ := openProcess.Call(0x1000, 0, uintptr(pid))
	if process != 0 {
		buf := make([]uint16, 1024)
		n := uint32(len(buf))
		ok, _, _ := queryFullProcessImageName.Call(process, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
		closeHandle.Call(process)
		if ok != 0 && n > 0 && int(n) <= len(buf) {
			target.Path = syscall.UTF16ToString(buf[:n])
			target.Exe = filepath.Base(target.Path)
		}
	}
	if target.Exe == "" {
		for _, c := range knownGameRenderProcesses() {
			if c.PID == target.PID {
				target.Exe = c.Exe
				break
			}
		}
	}
	wr, wa := getRect(hwnd), workArea(hwnd)
	if !safeAutoGameWindow(target.Exe, target.Path, target.Title, int(wr.Right-wr.Left), int(wr.Bottom-wr.Top), int(wa.Right-wa.Left), int(wa.Bottom-wa.Top)) {
		return gameTarget{}
	}
	return target
}

func (a *Application) autoDetectGameTarget() {
	widget := a.handles["gaming"]
	if widget == 0 || !a.store.GameFPSFollowsDisplay() {
		a.fpsMonitor = fpsMonitorSelection{}
		return
	}
	monitor := fpsWindowMonitor(widget)
	if b := &a.gameBench; b.auto && b.running && a.gameTargetPID == b.pid &&
		a.gameTargetHWND != 0 && fpsWindowMonitor(a.gameTargetHWND) == monitor &&
		monitor != 0 && a.fpsMonitor.monitor == monitor {
		return // an explicit comparison owns its selected source until it ends
	}
	if a.fpsMonitor.move(monitor) {
		// Do not show a previous monitor's frame, even during the settle period.
		a.changeFPSForegroundTarget(gameTarget{})
	}
	if a.gameTargetHWND != 0 {
		if targetMonitor := fpsWindowMonitor(a.gameTargetHWND); targetMonitor != 0 && targetMonitor != monitor {
			a.changeFPSForegroundTarget(gameTarget{})
			a.fpsMonitor.pendingSince = time.Time{}
		}
	}
	target := fpsTargetOnMonitor(monitor)
	if a.fpsMonitor.settle(a.gameTargetPID, target.PID, time.Now()) {
		a.changeFPSForegroundTarget(target)
	} else if target.PID != 0 && target.PID == a.gameTargetPID {
		// Multiple windows of one process can update location without losing
		// its measured history or relabelling a tab as a new app.
		a.gameTargetHWND = target.HWND
		a.gameTargetTitle = target.Title
	}
	pid := a.gameTargetPID
	running, _ := a.presentMonStatus()
	if !running && a.fpsSetup != fpsChecking && shouldAutoCaptureGame(pid, a.gameAutoCaptureAttemptPID, a.gameCaptureManualStopPID, a.presentMonPermissionDenied()) {
		a.gameAutoCaptureAttemptPID = pid
		a.startPresentMon(false)
	}
}

// In automatic mode no provider may display data for a moved widget or
// an exited, minimized, or other-monitor window. A same-monitor fullscreen
// compositor handoff may briefly hide its HWND; discovery already debounces
// loss and providers must still prove current frames during that interval.
func (a *Application) fpsTargetInCurrentScope() bool {
	if a.store == nil || !a.store.GameFPSFollowsDisplay() {
		return true
	}
	monitor := fpsWindowMonitor(a.handles["gaming"])
	return monitor != 0 && a.fpsMonitor.monitor == monitor &&
		fpsWindowMonitor(a.gameTargetHWND) == monitor && !fpsTargetIsMinimized(a.gameTargetHWND)
}

func fpsTargetIsMinimized(hwnd uintptr) bool {
	minimized, _, _ := mimiIsIconic.Call(hwnd)
	return minimized != 0
}

func (a *Application) changeFPSForegroundTarget(target gameTarget) {
	// Retire the old observation before waiting for either backend to stop.
	// Neither a delayed file result nor the old service worker can match the new PID.
	a.resetEndedGameTelemetry()
	a.fpsInput = fpsSampleInput{}
	a.fpsFocusPID, a.fpsHadForeground, a.fpsResumedAt = 0, false, time.Time{}
	a.gameTargetPID, a.gameTargetTitle, a.gameTargetExe, a.gameTargetHWND = target.PID, target.Title, target.Exe, target.HWND
	if target.PID != 0 {
		a.gameTargetSince = time.Now()
	}
	invalidate(a.handles["gaming"])
}

// All callers run on the main OS thread; EnumWindows invokes this
// reusable callback synchronously. NewCallback slots are never released.
var windowTargetScan map[uint32]gameTarget
var windowTargetSelf = uint32(os.Getpid())
var windowTargetCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
	visible, _, _ := isWindowVisible.Call(hwnd)
	owner, _, _ := getWindow.Call(hwnd, 4) // GW_OWNER
	if visible == 0 || owner != 0 {
		return 1
	}
	title := strings.TrimSpace(windowText(hwnd))
	if title == "" {
		return 1
	}
	var pid uint32
	getWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 || pid == windowTargetSelf {
		return 1
	}

	wr, wa := getRect(hwnd), workArea(hwnd)
	target := gameTarget{PID: pid, HWND: hwnd, Title: title, Width: int(wr.Right - wr.Left), Height: int(wr.Bottom - wr.Top), AreaWidth: int(wa.Right - wa.Left), AreaHeight: int(wa.Bottom - wa.Top)}
	process, _, _ := openProcess.Call(0x1000, 0, uintptr(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if process != 0 {
		buf := make([]uint16, 1024)
		n := uint32(len(buf))
		ok, _, _ := queryFullProcessImageName.Call(process, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
		closeHandle.Call(process)
		if ok != 0 && n > 0 && int(n) <= len(buf) {
			target.Path = syscall.UTF16ToString(buf[:n])
			target.Exe = filepath.Base(target.Path)
		}
	}
	if previous, exists := windowTargetScan[pid]; !exists ||
		(!safeAutoGameWindow(previous.Exe, previous.Path, previous.Title, previous.Width, previous.Height, previous.AreaWidth, previous.AreaHeight) &&
			safeAutoGameWindow(target.Exe, target.Path, target.Title, target.Width, target.Height, target.AreaWidth, target.AreaHeight)) {
		windowTargetScan[pid] = target
	}
	return 1
})

func runningWindowTargets() []gameTarget {
	windowTargetScan = make(map[uint32]gameTarget)
	defer func() { windowTargetScan = nil }()
	enumWindows.Call(windowTargetCallback, 0)
	result := make([]gameTarget, 0, len(windowTargetScan))
	for _, target := range windowTargetScan {
		result = append(result, target)
	}
	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].Title) < strings.ToLower(result[j].Title)
	})
	return result
}

func (a *Application) chooseGameTarget(hwnd uintptr) bool {
	a.perfMu.Lock()
	running := a.perfCmd != nil
	a.perfMu.Unlock()
	if running {
		message(hwnd, "遊戲目標", "請先停止目前的 PresentMon 擷取，再切換目標程式。")
		return false
	}
	targets := runningWindowTargets()
	if len(targets) > 40 {
		targets = targets[:40]
	}
	if len(targets) == 0 {
		message(hwnd, "遊戲目標", "找不到有視窗的執行中程式。請先啟動遊戲。")
		return false
	}
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return false
	}
	pAppendMenu.Call(menu, MF_STRING, 3000, uintptr(unsafe.Pointer(str(uiText("清除目標")))))
	for i, target := range targets {
		name := target.Exe
		if name == "" {
			name = "程式"
		}
		title := []rune(target.Title)
		if len(title) > 32 {
			title = append(title[:31], '…')
		}
		label := fmt.Sprintf("%s · %s (PID %d)", name, string(title), target.PID)
		pAppendMenu.Call(menu, MF_STRING, uintptr(3001+i), uintptr(unsafe.Pointer(str(uiText(label)))))
	}
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	sel, _, _ := pTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	pDestroyMenu.Call(menu)
	if sel == 3000 {
		a.fpsMonitor = fpsMonitorSelection{}
		a.changeFPSForegroundTarget(gameTarget{})
		a.update(func(c *state.Config) { c.GameAutoTarget = false; c.PerformanceCSVPath = "" })
		invalidate(hwnd)
		return false
	}
	if sel < 3001 || sel >= uintptr(3001+len(targets)) {
		return false
	}
	a.fpsMonitor = fpsMonitorSelection{}
	target := targets[int(sel-3001)]
	target = normalizeFPSWindowTarget(target)
	targetChanged := target.PID != a.gameTargetPID || !strings.EqualFold(target.Exe, a.gameTargetExe)
	if targetChanged {
		a.changeFPSForegroundTarget(target)
		a.pmLastTry = time.Time{}
	}
	a.gameCaptureManualStopPID = 0
	a.gameTargetPID = target.PID
	a.gameTargetHWND = target.HWND
	a.gameTargetTitle = target.Title
	a.gameTargetExe = target.Exe
	a.update(func(c *state.Config) {
		c.GameAutoTarget = false
		if targetChanged {
			c.PerformanceCSVPath = ""
		}
	})
	invalidate(hwnd)
	return true
}

// Do not display cached samples for a process Windows has confirmed exited.
func (a *Application) clearEndedGamePID() bool {
	pid := a.gameTargetPID
	if pid == 0 {
		return false
	}
	h, _, err := openProcess.Call(0x1000, 0, uintptr(pid))
	ended := false
	if h != 0 {
		var code uint32
		ok, _, _ := getExitCodeProcess.Call(h, uintptr(unsafe.Pointer(&code)))
		closeHandle.Call(h)
		ended = ok != 0 && code != 259
	} else if err == syscall.Errno(87) {
		ended = true // Invalid PID, not access denied.
	}
	if !ended {
		return false
	}
	a.resetEndedGameTelemetry()
	return true
}

func (a *Application) resetEndedGameTelemetry() {
	a.fpsGeneration++
	a.pmLastTry = time.Time{}
	a.stopOwnedPresentMon()
	if a.pmFPSWorker != nil && a.pmFPSWorker.cancel != nil {
		a.pmFPSWorker.cancel()
	}
	a.gameTargetPID, a.gameTargetHWND, a.gameTargetExe, a.gameTargetTitle = 0, 0, "", ""
	a.gameTargetSince, a.lastGameBackgroundScan = time.Time{}, time.Time{}
	a.pmFPS, a.performanceFPS = fpsSnapshot{}, fpsSnapshot{}
	a.rtssFPS = rtssFPSState{}
	a.gameFPSHistory = gamingFPSHistory{}
	a.gameCaptureManualStopPID, a.gameAutoCaptureAttemptPID = 0, 0
	a.gameTelemetry.probe = gameProbe{}
	a.gameTelemetry.tcpAvailability = gameTCPAvailability{}
	a.gameTelemetry.ownedFPS = fpsSampleInput{}
}

func (a *Application) gameTargetAvailable() bool {
	if a.gameTargetPID == 0 {
		return false
	}
	// A selected game can be temporarily minimized without disappearing.
	if process, _, _ := openProcess.Call(0x1000, 0, uintptr(a.gameTargetPID)); process != 0 {
		defer closeHandle.Call(process)
		var exit uint32
		if ok, _, _ := getExitCodeProcess.Call(process, uintptr(unsafe.Pointer(&exit))); ok != 0 && exit != 259 {
			return false
		}
		buf := make([]uint16, 1024)
		n := uint32(len(buf))
		if ok, _, _ := queryFullProcessImageName.Call(process, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); ok != 0 && n > 0 && int(n) <= len(buf) {
			return a.gameTargetExe == "" || strings.EqualFold(filepath.Base(syscall.UTF16ToString(buf[:n])), a.gameTargetExe)
		}
	}
	if renderProcessGameTitle(a.gameTargetExe) != "" {
		for _, target := range knownGameRenderProcesses() {
			if target.PID == a.gameTargetPID && strings.EqualFold(target.Exe, a.gameTargetExe) {
				return true
			}
		}
	}
	for _, target := range runningWindowTargets() {
		if target.PID == a.gameTargetPID && (a.gameTargetExe == "" || target.Exe == "" || strings.EqualFold(target.Exe, a.gameTargetExe)) {
			return true
		}
	}
	return false
}
