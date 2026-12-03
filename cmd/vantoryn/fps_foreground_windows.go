//go:build windows

package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var fpsEnumChildWindows = user32.NewProc("EnumChildWindows")
var fpsGetClassName = user32.NewProc("GetClassNameW")

func fpsWindowPID(hwnd uintptr) (pid uint32) {
	if hwnd != 0 {
		getWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	}
	return
}
func fpsProcessPath(pid uint32) string {
	if pid == 0 {
		return ""
	}
	h, _, _ := openProcess.Call(0x1000, 0, uintptr(pid))
	if h == 0 {
		return ""
	}
	defer closeHandle.Call(h)
	var path [1024]uint16
	n := uint32(len(path))
	ok, _, _ := queryFullProcessImageName.Call(h, 0, uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 || n == 0 || n > uint32(len(path)) {
		return ""
	}
	return syscall.UTF16ToString(path[:n])
}

// Chromium's Windows compositor may present from a GPU subprocess rather
// than the process which owns the visible top-level HWND. Use only the
// documented Chromium child surface underneath that specific window, and
// verify that its binary is the same browser installation. Never inspect
// tabs or child command lines and never scan unrelated background games.
type fpsBrowserChildren struct {
	root    uint32
	exePath string
	pids    []uint32
}

var fpsCurrentChildScan *fpsBrowserChildren // synchronous, main UI thread only
var fpsChildCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
	c := fpsCurrentChildScan
	if c == nil {
		return 0
	}
	visible, _, _ := isWindowVisible.Call(hwnd)
	if visible == 0 {
		return 1
	}
	var class [96]uint16
	if n, _, _ := fpsGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class))); n == 0 ||
		syscall.UTF16ToString(class[:]) != "Intermediate D3D Window" {
		return 1
	}
	pid := fpsWindowPID(hwnd)
	if pid == 0 || pid == c.root {
		return 1
	}
	r := getRect(hwnd)
	if r.Right-r.Left < 100 || r.Bottom-r.Top < 60 {
		return 1
	}
	for _, known := range c.pids {
		if known == pid {
			return 1
		}
	}
	if strings.EqualFold(fpsProcessPath(pid), c.exePath) {
		c.pids = append(c.pids, pid)
	}
	if len(c.pids) > 1 {
		return 0
	} // conflict: no cross-child attribution
	return 1
})

func chromiumFPSPID(t gameTarget) uint32 {
	if !chromiumFPSExecutable(t.Exe) || t.Path == "" || t.HWND == 0 || fpsCurrentChildScan != nil {
		return t.PID
	}
	c := fpsBrowserChildren{root: t.PID, exePath: t.Path}
	fpsCurrentChildScan = &c
	fpsEnumChildWindows.Call(t.HWND, fpsChildCallback, 0)
	fpsCurrentChildScan = nil
	return uniquelyOwnedFPSChild(t.PID, c.pids)
}

func normalizeFPSWindowTarget(t gameTarget) gameTarget {
	if t.Exe != "" {
		label := fpsAppLabel(t.Exe)
		if e := normalizedFPSExecutable(t.Exe); (e == "java.exe" || e == "javaw.exe") && strongGameWindow(t.Exe, t.Path, t.Title) {
			label = "Minecraft"
		}
		t.Title = label
	} else {
		t.Title = uiPick("程式", "程序", "App", "アプリ")
	}
	t.PID = chromiumFPSPID(t)
	return t
}
func fpsMonitorWindowTarget(hwnd, monitor uintptr, self uint32, knownRenderer func(uint32) string) (gameTarget, bool) {
	pid := fpsWindowPID(hwnd)
	if pid == 0 || pid == self || monitor == 0 || fpsWindowMonitor(hwnd) != monitor || !desktopLayerActive(hwnd) {
		return gameTarget{}, false
	}
	path := fpsProcessPath(pid)
	exe := ""
	if path != "" {
		exe = filepath.Base(path)
	} else {
		exe = fpsKnownRendererFallback(pid, knownRenderer)
	}
	title := windowText(hwnd)
	r := getRect(hwnd)
	if !foregroundFPSCandidate(exe, title, int(r.Right-r.Left), int(r.Bottom-r.Top)) {
		return gameTarget{}, false
	}
	return normalizeFPSWindowTarget(gameTarget{PID: pid, HWND: hwnd, Title: title, Exe: exe, Path: path}), true
}

// Use the monitor with the largest window intersection. Never map a
// completely off-screen app to a nearby screen.
func fpsWindowMonitor(hwnd uintptr) uintptr {
	if hwnd == 0 {
		return 0
	}
	monitor, _, _ := pMonitorFromWindow.Call(hwnd, 0) // MONITOR_DEFAULTTONULL
	return monitor
}

func fpsTargetOnMonitor(monitor uintptr) gameTarget {
	if monitor == 0 {
		return gameTarget{}
	}
	foreground, _, _ := getForegroundWindow.Call()
	top, _, _ := desktopLayerTop.Call(0)
	h := top
	seen := make(map[uintptr]bool, 32)
	// Build at most one same-session snapshot per monitor scan, only if
	// a visible window cannot be identified by its process image path.
	var known map[uint32]string
	knownRenderer := func(pid uint32) string {
		if known == nil {
			known = make(map[uint32]string)
			for _, renderer := range knownGameRenderProcesses() {
				known[renderer.PID] = renderer.Exe
			}
		}
		return known[pid]
	}
	target, _ := pickFPSMonitorWindow(foreground, func() uintptr {
		if h == 0 || seen[h] || len(seen) >= 512 {
			return 0
		}
		current := h
		seen[h] = true
		h, _, _ = getWindow.Call(h, 2) // GW_HWNDNEXT
		return current
	}, func(hwnd uintptr) (gameTarget, bool) {
		return fpsMonitorWindowTarget(hwnd, monitor, windowTargetSelf, knownRenderer)
	})
	return target
}
