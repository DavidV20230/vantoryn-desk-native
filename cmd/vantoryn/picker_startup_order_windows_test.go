//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestColdStartDoesNotOpenSavedControlCenterBeforeLaunch(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	thread, _, _ := kernel32.NewProc("GetCurrentThreadId").Call()
	previous, _, _ := user32.NewProc("GetThreadDesktop").Call(thread)
	desktopName := str(fmt.Sprintf("VantorynStartQA%d", time.Now().UnixNano()))
	desktop, _, err := user32.NewProc("CreateDesktopW").Call(uintptr(unsafe.Pointer(desktopName)), 0, 0, 0, 0x01ff, 0)
	if desktop == 0 {
		t.Fatalf("cannot create private QA desktop: %v", err)
	}
	defer user32.NewProc("CloseDesktop").Call(desktop)
	changeDesktop := user32.NewProc("SetThreadDesktop")
	if ok, _, err := changeDesktop.Call(desktop); ok == 0 {
		t.Fatalf("cannot enter private QA desktop: %v", err)
	}
	defer changeDesktop.Call(previous)
	previousApp, theme, lang := app, studioStyle, uiLanguage()
	defer func() { app = previousApp; installStudioPalette(theme); uiSetLanguage(lang) }()
	cfg := state.Defaults()
	cfg.WelcomeGuidePending = false
	cfg.StudioStill = true
	for id, w := range cfg.Widgets {
		w.Visible = false
		cfg.Widgets[id] = w
	}
	// This is what the previous exit leaves if the dock had been at the edge.
	d := cfg.Widgets["dock"]
	d.X, d.Y, d.EdgeDock, d.EdgeX, d.EdgeY = 30, 80, "left", 30, 80
	cfg.Widgets["dock"] = d
	installStudioPalette(cfg.ComicTheme)
	uiSetLanguage(cfg.Language)
	a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: cfg}, windows: map[uintptr]string{}, handles: map[string]uintptr{}, edge: map[string]*edgeState{}, scrollOffsets: map[string]int{}}
	app = a
	oldClass := nameClass
	nameClass = "VantorynStartupControlCenterQA"
	defer func() { nameClass = oldClass }()
	if err := winClass(nameClass, syscall.NewCallback(windowProc)); err != nil {
		t.Fatal(err)
	}
	h := makePickerWindow(nameClass, "Vantoryn Desk", 80, 80, 900, 510)
	if h == 0 {
		t.Fatal("could not create native picker")
	}
	a.hwnd, a.windows[h] = h, "_picker"
	defer func() {
		a.exiting = true
		for _, w := range a.handles {
			pDestroyWindow.Call(w)
		}
		pDestroyWindow.Call(h)
		user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(str(nameClass))), getModuleHandleForStartupQA())
	}()
	a.revealStartupPicker()
	if visible, _, _ := isWindowVisible.Call(h); visible == 0 {
		t.Fatal("picker not visible on startup")
	}
	if wh := a.handles["dock"]; wh != 0 {
		r := getRect(wh)
		visible, _, _ := isWindowVisible.Call(wh)
		t.Fatalf("cold start created control center before launch: %dx%d, visible=%t", r.Right-r.Left, r.Bottom-r.Top, visible != 0)
	}
	controls := a.selectorNative.controls[h]
	control := controls["widget-dock"]
	if control == nil || windowText(control.hwnd) != "控制中心" || control.spec.role != selectorCheck {
		t.Fatal("startup control-center accessibility checkbox missing")
	}
	checked, _, _ := pSendMessage.Call(control.hwnd, 0xf0, 0, 0) // BM_GETCHECK
	if checked != 1 {
		t.Fatal("startup control-center accessibility checkbox is not checked")
	}
	getWindowRegion := user32.NewProc("GetWindowRgn")
	region, _, _ := pCreateRectRgn.Call(0, 0, 0, 0)
	defer pDeleteObject.Call(region)
	for key, child := range controls {
		kind, _, _ := getWindowRegion.Call(child.hwnd, region)
		if child.spec.role == selectorPercent {
			if kind == 1 {
				t.Fatalf("editable percent field %s must remain drawable", key)
			}
			continue
		}
		if kind != 1 {
			t.Fatalf("native control %s (%s) can still draw over the startup canvas: GetWindowRgn=%d", key, child.spec.name, kind)
		}
	}
	if len(a.handles) != 0 {
		t.Fatalf("cold start opened extra tools: %v", a.handles)
	}
	a.launchSelected()
	wh := a.handles["dock"]
	if visible, _, _ := isWindowVisible.Call(wh); wh == 0 || visible == 0 {
		t.Fatal("Launch did not open the control center")
	}
	if visible, _, _ := isWindowVisible.Call(h); visible != 0 {
		t.Fatal("picker did not hide on Launch")
	}
	a.showPickerFront()
	if a.handles["dock"] != wh {
		t.Fatal("reopening picker disturbed the running control center")
	}
}
func getModuleHandleForStartupQA() uintptr { h, _, _ := pGetModuleHandle.Call(0); return h }
