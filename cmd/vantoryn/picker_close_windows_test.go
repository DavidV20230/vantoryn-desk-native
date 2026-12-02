//go:build windows && amd64

package main

import (
	"runtime"
	"testing"
)

func TestPickerClosePreservesControlCenterAndTools(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var created []uintptr
	defer func() {
		for _, h := range created {
			pDestroyWindow.Call(h)
		}
	}()
	window := func() uintptr {
		h := makeWindow("STATIC", "", -20000, -20000, 120, 100, WS_EX_TOOLWINDOW, WS_POPUP, 0)
		if h == 0 {
			t.Fatal("test window creation failed")
		}
		created = append(created, h)
		return h
	}
	picker, dock, note := window(), window(), window()
	for _, h := range []uintptr{picker, dock, note} {
		pShowWindow.Call(h, 4) // SW_SHOWNOACTIVATE
	}
	prev := app
	defer func() { app = prev }()
	app = &Application{hwnd: picker, handles: map[string]uintptr{"dock": dock, "note": note}, windows: map[uintptr]string{picker: "_picker", dock: "dock", note: "note"}}
	windowProc(picker, WM_CLOSE, 0, 0)
	if showing, _, _ := isWindowVisible.Call(picker); showing != 0 {
		t.Fatal("picker still visible")
	}
	for id, h := range app.handles {
		if visible, _, _ := isWindowVisible.Call(h); visible == 0 {
			t.Errorf("%s was also closed or hidden", id)
		}
	}
	if app.exiting || len(app.handles) != 2 {
		t.Fatal("closing picker entered app shutdown")
	}
}
