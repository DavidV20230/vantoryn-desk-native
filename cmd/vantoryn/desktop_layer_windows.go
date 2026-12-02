//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var (
	desktopLayerShell   = user32.NewProc("GetShellWindow")
	desktopLayerTop     = user32.NewProc("GetTopWindow")
	desktopLayerChild   = user32.NewProc("FindWindowExW")
	desktopLayerCloaked = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
)

const widgetLayerPositionFlags = SWP_NOMOVE | SWP_NOSIZE | SWP_NOACTIVATE | 0x0200 // SWP_NOOWNERZORDER

func desktopLayerActive(hwnd uintptr) bool {
	if v, _, _ := isWindowVisible.Call(hwnd); v == 0 {
		return false
	}
	if v, _, _ := mimiIsIconic.Call(hwnd); v != 0 {
		return false
	}
	var cloaked uint32
	if desktopLayerCloaked.Find() == nil {
		hr, _, _ := desktopLayerCloaked.Call(hwnd, 14, uintptr(unsafe.Pointer(&cloaked)), 4) // DWMWA_CLOAKED
		if uint32(hr) == 0 && cloaked != 0 {
			return false
		}
	}
	return true
}

// An Explorer WorkerW without the icons is a fallback only when no visible
// shell or icon host exists. Ignore internal zero-size and incidental windows.
func desktopSizedExplorerWorker(hwnd uintptr) bool {
	var class [32]uint16
	mimiWindowClassName.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	if syscall.UTF16ToString(class[:]) != "WorkerW" {
		return false
	}
	r, area := getRect(hwnd), workArea(hwnd)
	return area.Right > area.Left && area.Bottom > area.Top &&
		r.Left <= area.Left && r.Top <= area.Top && r.Right >= area.Right && r.Bottom >= area.Bottom
}

func snapshotDesktopLayer() []desktopLayerWindow {
	shell, _, _ := desktopLayerShell.Call()
	if shell == 0 {
		return nil
	}
	var shellPID uint32
	getWindowThreadProcessID.Call(shell, uintptr(unsafe.Pointer(&shellPID)))
	top, _, _ := desktopLayerTop.Call(0)
	// GetWindow supplies explicit z order. Stop at the first actual desktop
	// surface; a bound and duplicate guard handle concurrent window changes.
	order := make([]desktopLayerWindow, 0, 32)
	seen := make(map[uintptr]bool, 32)
	workerFallback := -1
	for h := top; h != 0 && !seen[h] && len(order) < 512; {
		seen[h] = true
		w := desktopLayerWindow{hwnd: h, active: desktopLayerActive(h)}
		if w.active {
			w.topmost = isPinned(h)
			w.shell = h == shell
			if !w.shell && shellPID != 0 {
				var pid uint32
				getWindowThreadProcessID.Call(h, uintptr(unsafe.Pointer(&pid)))
				if pid == shellPID {
					// Explorer can move its desktop icons into a WorkerW
					// rather than keeping them inside its main shell window.
					child, _, _ := desktopLayerChild.Call(h, 0, uintptr(unsafe.Pointer(str("SHELLDLL_DefView"))), 0)
					w.shell = child != 0
					if !w.shell && !w.topmost && workerFallback < 0 && desktopSizedExplorerWorker(h) {
						workerFallback = len(order)
					}
				}
			}
		}
		order = append(order, w)
		if w.shell {
			return order
		}
		h, _, _ = getWindow.Call(h, 2) // GW_HWNDNEXT
	}
	if workerFallback >= 0 {
		order[workerFallback].shell = true
		return order[:workerFallback+1]
	}
	return nil
}

func placeWidgetAboveDesktop(hwnd, after uintptr) bool {
	if isPinned(hwnd) {
		if ok, _, _ := pSetWindowPos.Call(hwnd, HWND_NOTOPMOST, 0, 0, 0, 0, widgetLayerPositionFlags); ok == 0 {
			return false
		}
	}
	// after == 0 is HWND_TOP. With no ordinary window above Explorer,
	// the top of the non-topmost band is also the desktop-facing layer.
	// HWND_NOTOPMOST alone would not move an already ordinary window.
	ok, _, _ := pSetWindowPos.Call(hwnd, after, 0, 0, 0, 0, widgetLayerPositionFlags)
	return ok != 0 && !isPinned(hwnd)
}

func (a *Application) repairDesktopBottomLayer(c state.Config) {
	if a.exiting {
		return
	}
	var bottom map[uintptr]bool
	for id, hwnd := range a.handles {
		cfg := c.Widgets[id]
		if hwnd == 0 || !cfg.Visible || widgetLayer(cfg) != "bottom" || !desktopLayerActive(hwnd) {
			continue
		}
		if bottom == nil {
			bottom = make(map[uintptr]bool)
		}
		bottom[hwnd] = true
	}
	if len(bottom) == 0 {
		return
	}
	order := snapshotDesktopLayer()
	for hwnd := range bottom {
		after, belowDesktop, ok := desktopLayerPlacement(order, hwnd, bottom)
		if ok && belowDesktop && a.sizingWindow != hwnd && a.titleDrag.hwnd != hwnd {
			// Only repair windows that actually slipped behind the desktop.
			// Do not show minimized/hidden windows, change current focus, or
			// lower a widget after the person has clicked it to interact.
			placeWidgetAboveDesktop(hwnd, after)
		}
	}
}
