//go:build windows

package main

import (
	"time"
	"unsafe"
)

// A verified, actively monitored game must be the actual foreground process.
// A wallpaper, launcher or stale background target never enters this mode.
func gameFocusWanted(enabled bool, monitor, foreground uintptr, monitoredPID, foregroundPID uint32) bool {
	return enabled && monitor != 0 && foreground != 0 && monitoredPID != 0 && monitoredPID == foregroundPID
}

func (a *Application) syncGameFocus(enabled bool) {
	a.gameFocusArmed = enabled
	if b := &a.gameBench; b.auto && b.running {
		// The comparison changes only Vantoryn's own workload; use the
		// exact captured window even for a game not in the heuristic list.
		a.setGameFocus(b.slot == 1 && a.benchmarkTargetForeground(b.pid))
		return
	}
	var f uintptr
	var pid uint32
	monitor := a.handles["gaming"]
	if enabled && monitor != 0 && a.gameTargetPID != 0 && a.gameTargetHWND != 0 &&
		strongGameWindow(a.gameTargetExe, fpsProcessPath(a.gameTargetPID), windowText(a.gameTargetHWND)) &&
		!chromiumFPSExecutable(a.gameTargetExe) {
		f, _, _ = getForegroundWindow.Call()
		if f != 0 {
			getWindowThreadProcessID.Call(f, uintptr(unsafe.Pointer(&pid)))
		}
	}
	a.setGameFocus(gameFocusWanted(enabled, monitor, f, a.gameTargetPID, pid))
}

func (a *Application) setGameFocus(active bool) {
	if a.gameFocusActive == active {
		return
	}
	a.gameFocusActive = active
	if active {
		// Release the sole live market connection. REST histories and
		// saved widget state are retained; nothing outside this app is touched.
		a.selectCryptoStream("")
	}
	// Expire the periodic cadence on return. Existing in-flight results
	// may finish, but no queued aggregate backfill is forced.
	a.lastCryptoFetch = time.Time{}
	a.lastStockTapeFetch = time.Time{}
	a.lastFetch = time.Time{}
	for hwnd, m := range a.comic {
		if m != nil {
			m.studio.stop(hwnd)
		}
	}
	invalidate(a.hwnd)
	for hwnd := range a.windows {
		invalidate(hwnd)
	}
}
