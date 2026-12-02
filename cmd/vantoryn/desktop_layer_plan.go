package main

// A snapshot of the top-level z order, from front to back. A window with
// active=false is hidden, minimized, or on an inactive virtual desktop.
type desktopLayerWindow struct {
	hwnd                   uintptr
	active, topmost, shell bool
}

// Find the Windows desktop surface, not the absolute end of the z order.
// Returning ok=false is deliberate: callers must never guess HWND_BOTTOM.
func desktopLayerPlacement(order []desktopLayerWindow, widget uintptr, bottom map[uintptr]bool) (after uintptr, belowDesktop, ok bool) {
	belowDesktop = true
	for _, w := range order {
		if !w.active {
			continue
		}
		if w.shell {
			return after, belowDesktop, true
		}
		if w.hwnd == widget {
			belowDesktop = false
			continue
		}
		if !w.topmost && !bottom[w.hwnd] {
			after = w.hwnd
		}
	}
	return 0, false, false
}
