//go:build windows

package main

const gameOverlayNoActivate = 0x08000000 // WS_EX_NOACTIVATE

// Showing an already-open overlay must not either activate it or reorder it
// over a fullscreen foreground app. Let Windows keep its desktop Z order.
func showWidgetWithoutGameActivation(hwnd uintptr, id string, regularMode uintptr) {
	if id != "gaming" {
		pShowWindow.Call(hwnd, regularMode)
		return
	}
	pShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE: show and restore without stealing focus
}
