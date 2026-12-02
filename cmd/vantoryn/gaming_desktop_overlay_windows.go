//go:build windows

package main

import (
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// The shortcut opens the actual compact panel, not just the selection window.
// Place it on the active game's display first, falling back to the primary.
func (a *Application) openPinnedGamingOverlay() {
	fg, _, _ := getForegroundWindow.Call()
	area := workArea(fg)
	if fg == 0 {
		area = workArea(a.hwnd)
	}
	width := min(350, int(area.Right-area.Left)-20)
	if width < 160 {
		width = 350
	}
	a.store.Mutate(func(c *state.Config) {
		v := c.Widgets["gaming"]
		v.Compact, v.Visible = true, true
		v.EdgeDock = ""
		v.Width, v.Height = width, state.GamingStripHeight
		if !v.GamePositionManual && widgetLayer(v) == "follow" {
			v.X, v.Y = gameFollowCorner(area, width, state.GamingStripHeight)
		}
		c.Widgets["gaming"] = v
	})
	a.showWidget("gaming")
}

func (a *Application) refreshGamingFollow() {
	hwnd := a.handles["gaming"]
	if hwnd == 0 || a.sizingWindow == hwnd {
		return
	}
	cfg, _ := a.store.Widget("gaming")
	if widgetLayer(cfg) != "follow" {
		return
	}
	target, pid := a.gameTargetHWND, a.gameTargetPID
	var targetOwner, foregroundOwner uint32
	if target != 0 {
		getWindowThreadProcessID.Call(target, uintptr(unsafe.Pointer(&targetOwner)))
	}
	foreground, _, _ := getForegroundWindow.Call()
	if foreground != 0 {
		getWindowThreadProcessID.Call(foreground, uintptr(unsafe.Pointer(&foregroundOwner)))
	}
	ownedTarget := pid != 0 && (pid == targetOwner || chromiumFPSExecutable(a.gameTargetExe) && targetOwner != 0)
	shouldTop := ownedTarget && (foreground == target || foregroundOwner == targetOwner || foreground == hwnd)
	if isPinned(hwnd) != shouldTop {
		mode := "follow"
		if shouldTop {
			mode = "top"
		}
		applyLayer(hwnd, mode)
	}
	_, iconOnly := a.dockStatus("gaming")
	if iconOnly || cfg.GamePositionManual || target == 0 || !ownedTarget || a.store.GameFPSFollowsDisplay() {
		return
	}
	targetMonitor, _, _ := pMonitorFromWindow.Call(target, MONITOR_DEFAULTTONEAREST)
	ownMonitor, _, _ := pMonitorFromWindow.Call(hwnd, MONITOR_DEFAULTTONEAREST)
	if targetMonitor == 0 || targetMonitor == ownMonitor {
		return
	}
	area, r := workArea(target), getRect(hwnd)
	x, y := gameFollowCorner(area, int(r.Right-r.Left), int(r.Bottom-r.Top))
	pSetWindowPos.Call(hwnd, 0, signed(x), signed(y), 0, 0, SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE)
}

func gameFollowCorner(area RECT, width, height int) (int, int) {
	const margin = 20
	return max(int(area.Left), int(area.Right)-width-margin), max(int(area.Top), min(int(area.Top)+margin, int(area.Bottom)-height))
}

// Reads the existing socket's RTT where Windows already collects it.
// No probe packets, process injection, or changes to the TCP stack.
func existingGameTCPRTT(row []byte, family int) time.Duration {
	dll := gameSystemDLL("iphlpapi.dll")
	if dll == nil {
		return 0
	}
	var socket [52]byte
	name := "GetPerTcpConnectionEStats"
	if family == gameIPv4 && len(row) == 24 {
		copy(socket[:20], row[:20])
	} else if family == gameIPv6 && len(row) == 56 {
		name = "GetPerTcp6ConnectionEStats"
		copy(socket[:4], row[48:52])
		copy(socket[4:], row[:48])
	} else {
		return 0
	}
	p := dll.NewProc(name)
	if p.Find() != nil {
		return 0
	}
	var enabled uint8
	var data [40]uint32
	status, _, _ := p.Call(uintptr(unsafe.Pointer(&socket[0])), 3, uintptr(unsafe.Pointer(&enabled)), 0, 1, 0, 0, 0,
		uintptr(unsafe.Pointer(&data[0])), 0, uintptr(unsafe.Sizeof(data)))
	if status != 0 || enabled != 1 || data[32] == 0 || data[27] == 0 {
		return 0
	}
	return time.Duration(data[27]) * time.Millisecond
}
