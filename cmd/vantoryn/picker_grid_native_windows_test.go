//go:build windows

package main

import (
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestPickerGridToggleNativeMouseAndKeyboardPreserveTools(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous, theme, lang := app, studioStyle, uiLanguage()
	defer func() { app = previous; installStudioPalette(theme); uiSetLanguage(lang) }()
	cfg := state.Defaults()
	cfg.StudioStill = true
	installStudioPalette(cfg.ComicTheme)
	uiSetLanguage("zh-TW")
	a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: cfg}, windows: map[uintptr]string{}, handles: map[string]uintptr{}, edge: map[string]*edgeState{}}
	app = a
	const class = "VantorynSelectorDragQA81"
	titlePaintClassOnce.Do(func() { titlePaintClassErr = winClass(class, titleDragTestCallback()) })
	if titlePaintClassErr != nil {
		t.Fatal(titlePaintClassErr)
	}
	parent := makePickerWindow(class, "Vantoryn grid toggle QA", -8500, -8500, 900, 510)
	if parent == 0 {
		t.Fatal("picker HWND")
	}
	defer pDestroyWindow.Call(parent)
	tool := makeWindow("STATIC", "Independent open widget", -8500, -8500, 160, 80, 0, WS_POPUP, 0)
	if tool == 0 {
		t.Fatal("widget HWND")
	}
	defer pDestroyWindow.Call(tool)
	a.hwnd, a.windows[parent], a.handles["stocks"] = parent, "_picker", tool
	pShowWindow.Call(parent, 4)
	pShowWindow.Call(tool, 4)
	a.syncSelectorControls(parent, "_picker")
	controls := a.selectorNative.controls[parent]
	toggle := controls["grid-toggle-0"]
	ids := state.PickerOrder(cfg)
	row := controls["widget-"+ids[0]]
	if toggle == nil || row == nil || toggle.spec.name != "隱藏小工具" {
		t.Fatal("missing starting selector controls")
	}
	r := toggle.spec.rect
	pos := func(r pickerRect) uintptr { return uintptr(uint16(r.X+r.W/2)) | uintptr(uint16(r.Y+r.H/2))<<16 }
	former := pos(row.spec.rect)
	prevScroll := a.pickerScroll
	selected := a.store.Snapshot().Widgets
	pSendMessage.Call(parent, WM_LBUTTONUP, 0, pos(r))
	if !a.pickerGridHidden || a.exiting || toggle.spec.name != "顯示小工具" {
		t.Fatal("mouse click did not hide just the list")
	}
	if visible, _, _ := isWindowVisible.Call(row.hwnd); visible != 0 || controls["widget-"+ids[0]].hwnd != row.hwnd {
		t.Fatal("native checklist input was visible or destroyed")
	}
	if visible, _, _ := isWindowVisible.Call(tool); visible == 0 || a.handles["stocks"] != tool {
		t.Fatal("background widget closed")
	}
	pSendMessage.Call(parent, WM_LBUTTONUP, 0, former)
	if !reflect.DeepEqual(a.store.Snapshot().Widgets, selected) {
		t.Fatal("invisible card changed a selection")
	}
	if a.pickerScroll != prevScroll {
		t.Fatal("hide reset the scroll position")
	}
	a.pickerKeyboardActive, a.pickerKeyboardIndex = true, toggle.spec.focus
	pSendMessage.Call(parent, WM_KEYDOWN, vkEnter, 0)
	if a.pickerGridHidden || toggle.spec.name != "隱藏小工具" || a.pickerKeyboardIndex != toggle.spec.focus || !reflect.DeepEqual(a.store.Snapshot().Widgets, selected) {
		t.Fatal("keyboard restore lost selection or focus")
	}
	if visible, _, _ := isWindowVisible.Call(row.hwnd); visible == 0 || controls["widget-"+ids[0]].hwnd != row.hwnd {
		t.Fatal("list did not restore original input handle")
	}
}
