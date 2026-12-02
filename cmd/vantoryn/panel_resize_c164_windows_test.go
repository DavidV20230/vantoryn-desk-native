//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestC164PanelSwitchQueuesPaintAndPersistsWithoutBlocking(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous := app
	defer func() { app = previous }()
	paints := 0
	const class = "VantorynPanelSwitchC164"
	callback := syscall.NewCallback(func(hwnd, msg, wp, lp uintptr) uintptr {
		if msg == WM_PAINT {
			paints++
		}
		return windowProc(hwnd, msg, wp, lp)
	})
	if err := winClass(class, callback); err != nil {
		t.Fatal(err)
	}
	c := state.Defaults()
	storePath := filepath.Join(t.TempDir(), "config.json")
	a := &Application{store: &state.Store{Path: storePath, Config: c}, handles: map[string]uintptr{}, windows: map[uintptr]string{}, edge: map[string]*edgeState{}, scrollOffsets: map[string]int{}}
	app = a
	id := "clock"
	compactSize := state.WidgetDefaultSize[id]
	details := state.WidgetDetailSize[id]
	wa := workArea(0)
	// WS_EX_NOACTIVATE plus SW_SHOWNOACTIVATE: test the actual render and
	// hit targets without changing the foreground or global cursor.
	hwnd := makeWindow(class, "Vantoryn panel switching QA", int(wa.Right)-compactSize[0]-20, int(wa.Bottom)-compactSize[1]-20, compactSize[0], compactSize[1], 0x08000000, WS_POPUP, 0)
	if hwnd == 0 {
		t.Fatal("no native window")
	}
	defer func() { delete(a.handles, id); delete(a.windows, hwnd); pDestroyWindow.Call(hwnd) }()
	a.handles[id], a.windows[hwnd] = hwnd, id
	pShowWindow.Call(hwnd, 4)
	pUpdateWindow.Call(hwnd)
	if paints == 0 {
		t.Fatal("test did not paint initial compact")
	}
	type result struct {
		name       string
		syncPaints int
		elapsed    time.Duration
	}
	switches := make([]result, 0, 4)
	switchView := func(name string, x, y, wantW, wantH int) {
		t.Helper()
		before := paints
		started := time.Now()
		pSendMessage.Call(hwnd, WM_LBUTTONUP, 0, mouseDragParam(int32(x), int32(y)))
		syncPaints := paints - before
		switches = append(switches, result{name, syncPaints, time.Since(started)})
		if w, h := getClient(hwnd); w != wantW || h != wantH {
			t.Fatalf("%s = %dx%d, want %dx%d", name, w, h, wantW, wantH)
		}
		pUpdateWindow.Call(hwnd)
		if paints-before == 0 {
			t.Fatalf("%s did not queue final paint", name)
		}
	}
	_, expand := smallActions(compactSize[0], compactSize[1])
	switchView("compact to details", expand.X+expand.W/2, expand.Y+expand.H/2, details[0], details[1])
	detailToggle := smallPanelButton(id, details[0], details[1])
	switchView("details to compact", detailToggle.X+detailToggle.W/2, detailToggle.Y+detailToggle.H/2, compactSize[0], compactSize[1])
	switchView("compact to icon", compactSize[0]-67, 26, edgeTabW, edgeTabH)
	if !a.dirty {
		t.Fatal("completed dock/icon configuration was not scheduled to save")
	}
	if err := a.store.Save(); err != nil {
		t.Fatalf("could not save dock state: %v", err)
	}
	cfg, _ := a.store.Widget(id)
	if cfg.EdgeDock == "" {
		t.Fatal("icon state not retained for persistence")
	}
	switchView("icon to compact", edgeTabW/2, edgeTabH/2, compactSize[0], compactSize[1])
	for _, s := range switches {
		t.Logf("%s: synchronous paints=%d, click=%s", s.name, s.syncPaints, s.elapsed)
		if s.syncPaints != 0 {
			t.Errorf("%s synchronously painted %d times", s.name, s.syncPaints)
		}
	}
}
