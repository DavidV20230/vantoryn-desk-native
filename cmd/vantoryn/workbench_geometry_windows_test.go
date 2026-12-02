//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestWorkbenchTopDragAndResize(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous := app
	defer func() { app = previous }()
	const id = "workbench"
	hwnd := makeWindow("STATIC", "Workbench geometry QA", 240, 220, 402, 420, 0, WS_POPUP, 0)
	if hwnd == 0 {
		t.Fatal("could not create native test window")
	}
	defer pDestroyWindow.Call(hwnd)
	cfg := state.Defaults()
	widget := cfg.Widgets[id]
	widget.AutoEdgeCollapse = true
	cfg.Widgets[id] = widget
	a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: cfg}, handles: map[string]uintptr{id: hwnd}, windows: map[uintptr]string{hwnd: id}, edge: map[string]*edgeState{}}
	app = a
	start, wa := getRect(hwnd), workArea(hwnd)
	const dx, dy = 55, 24
	if a.hitTest(hwnd, id, mouseDragParam(start.Left+dx, start.Top+dy)) != HTCAPTION {
		t.Fatal("Workbench title did not accept drag")
	}
	// Drive the real window geometry on a hidden fixture without acquiring
	// mouse capture, moving the user's cursor, or foregrounding a window.
	drag := func(endY int32, dropped bool, steps ...int32) {
		current := getRect(hwnd)
		a.titleDrag = titleDragState{hwnd: hwnd, dx: dx, dy: dy, start: current, left: current.Left, top: current.Top}
		a.sizingWindow = hwnd
		for _, step := range append(steps, endY) {
			a.moveTitleDrag(hwnd, POINT{X: current.Left + dx, Y: step})
			actual := getRect(hwnd)
			if expectedTop := max(step-dy, wa.Top); actual.Top != expectedTop || actual.Bottom-actual.Top != current.Bottom-current.Top {
				t.Fatalf("drag must track the pointer (clamped) without changing size before release: %+v want top=%d", actual, expectedTop)
			}
		}
		a.endTitleDrag(hwnd, id, false, dropped)
	}
	drag(wa.Top+2, true, start.Top+dy-10, wa.Top+dy+10, wa.Top+dy+3, wa.Top+dy)
	r := getRect(hwnd)
	saved, _ := a.store.Widget(id)
	if side, collapsed := a.dockStatus(id); side != "top" || !collapsed || r.Top != wa.Top || r.Right-r.Left != edgeTabW || r.Bottom-r.Top != edgeTabH || saved.EdgeDock != "top" {
		t.Fatalf("edge drop must show the 38px top badge: %+v saved=%+v side=%q collapsed=%v", r, saved, side, collapsed)
	}
	if saved.Width != 402 || saved.Height != 420 || saved.Compact || saved.LayerMode != widget.LayerMode || saved.Visible != widget.Visible {
		t.Fatalf("docking altered the saved full-size panel or profile: %+v", saved)
	}
	a.clickWidget(hwnd, id, edgeTabW/2, edgeTabH/2, false)
	r = getRect(hwnd)
	if side, collapsed := a.dockStatus(id); side != "top" || collapsed || r.Top != wa.Top || r.Right-r.Left != 402 || r.Bottom-r.Top != 420 {
		t.Fatalf("click must restore the original Workbench at the top: %+v side=%q collapsed=%v", r, side, collapsed)
	}
	for i := 0; i < 3; i++ {
		// After expanding the top badge the window starts flush. The last
		// mouse point stops at the physical top; the rectangle cannot go
		// higher, but the release must still collapse it naturally.
		drag(wa.Top, true, wa.Top+dy-1, wa.Top+dy-2, wa.Top+1)
		r = getRect(hwnd)
		if side, collapsed := a.dockStatus(id); side != "top" || !collapsed || r.Top != wa.Top || r.Right-r.Left != edgeTabW || r.Bottom-r.Top != edgeTabH {
			t.Fatalf("flush-to-edge repeat %d did not collapse: %+v side=%q collapsed=%v", i, r, side, collapsed)
		}
		a.clickWidget(hwnd, id, edgeTabW/2, edgeTabH/2, false)
	}
	drag(wa.Top+dy, true)
	if _, collapsed := a.dockStatus(id); collapsed {
		t.Fatal("stationary title must not collapse")
	}
	drag(wa.Top+100+dy, true, wa.Top+dy-3, wa.Top+dy+2)
	r = getRect(hwnd)
	saved, _ = a.store.Widget(id)
	if side, collapsed := a.dockStatus(id); side != "" || collapsed || r.Top != wa.Top+100 || saved.EdgeDock != "" {
		t.Fatalf("an ordinary drop away from the edge must undock: %+v dock=%q side=%q", r, saved.EdgeDock, side)
	}
	drag(wa.Top+2, false)
	if side, collapsed := a.dockStatus(id); side != "" || collapsed {
		t.Fatalf("cancelled drag must not dock: side=%q collapsed=%v", side, collapsed)
	}
	r = getRect(hwnd)
	limits := MINMAXINFO{}
	windowProc(hwnd, WM_GETMINMAXINFO, 0, uintptr(unsafe.Pointer(&limits)))
	if limits.MinTrackSize.X != 340 || limits.MinTrackSize.Y != 210 {
		t.Fatalf("wrong resize limits: %+v", limits.MinTrackSize)
	}
	proposal := r
	proposal.Top = wa.Top - 32
	windowProc(hwnd, 0x0214, 3, uintptr(unsafe.Pointer(&proposal)))
	if proposal.Top != wa.Top || proposal.Bottom != r.Bottom {
		t.Fatalf("top edge resize should preserve the visible title: %+v", proposal)
	}
	if got := a.widgetDocumentHeight(id, 340, 210); got != 326 {
		t.Fatalf("short panels must preserve the full scrollable content, got %d", got)
	}
}
