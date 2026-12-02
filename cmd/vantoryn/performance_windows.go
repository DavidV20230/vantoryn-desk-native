//go:build windows

package main

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/performance"
)

type fpsSnapshot = performance.Snapshot

type fpsSampleInput struct {
	path string
	pid  uint32
}

type fpsSampleResult struct {
	input fpsSampleInput
	data  fpsSnapshot
}

func (a *Application) liveGameFPS() bool { return a.liveFPSSnapshot().Active }

const (
	liveCSVFPSHold  = 1600 * time.Millisecond
	liveRTSSFPSHold = 1600 * time.Millisecond
)

func (a *Application) liveFPSSnapshot() fpsSnapshot {
	if a.handles["gaming"] == 0 || a.gameTargetPID == 0 || a.gameTargetPID == a.gameCaptureManualStopPID || !a.fpsTargetInCurrentScope() {
		return fpsSnapshot{}
	}
	if service := a.livePMServiceFPS(); service.Active && validFPSAt(service, time.Now(), serviceFPSHold) {
		return service
	}
	if a.livePresentMonFPS() {
		return a.performanceFPS
	}
	if rtss := a.liveRTSSFPS(); validFPSAt(rtss, time.Now(), liveRTSSFPSHold) && a.fpsAfterResume(rtss) {
		return rtss
	}
	return fpsSnapshot{}
}
func validForegroundFPS(v fpsSnapshot, now time.Time) bool {
	return validFPSAt(v, now, gamingFPSFreshFor)
}
func validFPSAt(v fpsSnapshot, now time.Time, hold time.Duration) bool {
	age := now.Sub(v.Updated)
	return v.Active && v.Err == nil && gamingSampleValid(v.FPS) && !v.Updated.IsZero() && age >= 0 && age <= hold
}
func (a *Application) fpsAfterResume(v fpsSnapshot) bool {
	return a.fpsFocusPID != a.gameTargetPID || a.fpsResumedAt.IsZero() || v.Updated.After(a.fpsResumedAt)
}
func (a *Application) livePresentMonFPS() bool {
	a.perfMu.Lock()
	running := a.perfCmd != nil && !a.perfStopping
	a.perfMu.Unlock()
	v := a.performanceFPS
	return running && a.gameTargetPID != 0 && a.fpsInput == a.currentFPSInput() && validFPSAt(v, time.Now(), liveCSVFPSHold) && a.fpsAfterResume(v)
}

func (a *Application) currentFPSInput() fpsSampleInput {
	input := a.gameTelemetry.ownedFPS
	if a.gameTargetPID == 0 || input.pid != a.gameTargetPID || !a.fpsTargetInCurrentScope() {
		return fpsSampleInput{}
	}
	return input
}

func (a *Application) sampleFPS() {
	input := a.currentFPSInput()
	if input != a.fpsInput {
		a.fpsInput = input
		a.performanceFPS = fpsSnapshot{}
		a.lastCheckedFPS = time.Time{}
	}
	if input.path == "" || input.pid == 0 || a.fpsReadPending || time.Since(a.lastCheckedFPS) < 500*time.Millisecond {
		return
	}
	a.lastCheckedFPS = time.Now()
	a.fpsReadPending = true
	go func(target fpsSampleInput) {
		data := performance.ReadLiveCSVForPID(target.path, target.pid)
		if target.pid == 0 {
			data.Active = false // imported historical record is never live FPS
		}
		a.fpsReadResult <- fpsSampleResult{target, data}
		pPostMessage.Call(a.hwnd, WM_USER+26, 0, 0)
	}(input)
}

func (a *Application) acceptFPS() {
	select {
	case result := <-a.fpsReadResult:
		a.fpsReadPending = false
		if result.input != a.currentFPSInput() || result.input != a.fpsInput || a.handles["gaming"] == 0 {
			return
		}
		a.performanceFPS = result.data

		a.redrawWidgets("gaming")
	default:
	}
}
func openWindowsAudioSettings(input bool) {
	page := "mmsys.cpl,,0"
	if input {
		page = "mmsys.cpl,,1"
	}
	shell32 := syscall.NewLazyDLL("shell32.dll")
	p := shell32.NewProc("ShellExecuteW")
	p.Call(0, uintptr(unsafe.Pointer(str("open"))), uintptr(unsafe.Pointer(str("control.exe"))), uintptr(unsafe.Pointer(str(page))), 0, SW_SHOW)
}
