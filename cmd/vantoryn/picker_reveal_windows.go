//go:build windows

package main

var (
	pPickerRedrawWindow = user32.NewProc("RedrawWindow")
	pPickerIsIconic     = user32.NewProc("IsIconic")
)

const (
	pickerRedrawInvalidate = 0x0001
	pickerRedrawNoErase    = 0x0020
	pickerRedrawChildren   = 0x0080
	pickerRedrawUpdateNow  = 0x0100
)

// The main selector is opaque; wallpaper alpha is applied to its artwork
// by the painter. Don't put the window itself on a legacy layered surface.
func makePickerWindow(class, title string, x, y, w, h int) uintptr {
	return makeWindow(class, title, x, y, w, h, 0, WS_POPUP|WS_THICKFRAME|WS_SYSMENU, 0)
}

// Paint once when showing the selector; never switch its surface to or from
// a layered alpha window. That could leave a slow-moving compositor layer.
func (a *Application) revealPicker(front bool) {
	hwnd := a.hwnd
	if hwnd == 0 || a.exiting {
		return
	}
	iconic, _, _ := pPickerIsIconic.Call(hwnd)
	if iconic != 0 {
		pShowWindow.Call(hwnd, SW_RESTORE)
	}
	if front {
		pSetWindowPos.Call(hwnd, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_SHOWWINDOW|SWP_NOACTIVATE)
	} else {
		pShowWindow.Call(hwnd, SW_SHOW)
	}
	pickerPaintComplete(hwnd)
	pSetForegroundWindow.Call(hwnd)
}

func pickerPaintComplete(hwnd uintptr) {
	if ok, _, _ := pPickerRedrawWindow.Call(hwnd, 0, 0, pickerRedrawInvalidate|pickerRedrawNoErase|pickerRedrawChildren|pickerRedrawUpdateNow); ok == 0 {
		invalidate(hwnd)
		pUpdateWindow.Call(hwnd)
	}
}

// Cold start is only the full picker. A saved edge position does not mean
// the control center is open. Launch restores it as an independent widget.
func (a *Application) revealStartupPicker() {
	if a.hwnd != 0 && !a.exiting {
		a.syncSelectorControls(a.hwnd, "_picker")
	}
	a.revealPicker(true)
}
