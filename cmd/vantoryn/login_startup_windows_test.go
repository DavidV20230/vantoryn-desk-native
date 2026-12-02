//go:build windows

package main

import (
	"errors"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"path/filepath"
	"runtime"
	"testing"
)

type fakeLoginStartup struct {
	value  string
	writes int
	err    error
}

func (f *fakeLoginStartup) Read() (string, error) { return f.value, nil }
func (f *fakeLoginStartup) Write(s string) error {
	if f.err != nil {
		return f.err
	}
	f.writes++
	f.value = s
	return nil
}
func TestLoginStartupIsOptInAndExact(t *testing.T) {
	f := &fakeLoginStartup{}
	s := loginStartupState{backend: f, executable: `C:\Users\Test\Desktop\工具 空格\VantorynDesk.exe`}
	if s.active() || f.writes != 0 {
		t.Fatal("fresh settings opted in")
	}
	if err := s.toggle(); err != nil || !s.active() || f.value != `"C:\Users\Test\Desktop\工具 空格\VantorynDesk.exe"` {
		t.Fatalf("enable state=%+v target=%q err=%v", s, f.value, err)
	}
	if err := s.toggle(); err != nil || s.active() || f.value != "" {
		t.Fatalf("disable state=%+v target=%q err=%v", s, f.value, err)
	}
	f.err = errors.New("denied")
	if err := s.toggle(); err == nil || s.active() || f.writes != 2 {
		t.Fatal("failed writes appeared enabled")
	}
}
func TestLoginStartupNativeCheck(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	prev := app
	defer func() { app = prev }()
	cfg := state.Defaults()
	f := &fakeLoginStartup{}
	a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "cfg.json"), Config: cfg}, windows: map[uintptr]string{}, handles: map[string]uintptr{}, edge: map[string]*edgeState{}}
	a.loginStartup = loginStartupState{backend: f, executable: `C:\Temp With Spaces\VantorynDesk.exe`}
	app = a
	const class = "VantorynSelectorDragQA81"
	titlePaintClassOnce.Do(func() { titlePaintClassErr = winClass(class, titleDragTestCallback()) })
	if titlePaintClassErr != nil {
		t.Fatal(titlePaintClassErr)
	}
	parent := makePickerWindow(class, "Startup toggle QA", -8500, -8500, 900, 510)
	if parent == 0 {
		t.Fatal("make picker")
	}
	defer pDestroyWindow.Call(parent)
	a.hwnd, a.windows[parent] = parent, "_picker"
	a.syncSelectorControls(parent, "_picker")
	h := a.selectorNative.controls[parent]["startup-0"]
	if h == nil || h.spec.checked || f.writes != 0 {
		t.Fatal("missing or enabled checkbox")
	}
	if !a.activateSelectorControl(parent, h.hwnd) || !h.spec.checked || f.writes != 1 {
		t.Fatal("native keyboard/automation failed to enable")
	}
	r := h.spec.rect
	pSendMessage.Call(parent, WM_LBUTTONUP, 0, mouseDragParam(int32(r.X+r.W/2), int32(r.Y+r.H/2)))
	a.syncSelectorControls(parent, "_picker")
	if h.spec.checked || f.value != "" || f.writes != 2 {
		t.Fatal("native click failed to turn off")
	}
}
