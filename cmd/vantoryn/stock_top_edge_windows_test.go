//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestStockTopEdgeTitleDrop(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous := app
	defer func() { app = previous }()
	for _, tc := range []struct {
		name                        string
		w, h                        int
		top, auto, cancel, wantIcon bool
	}{
		{"detail-top", 720, 550, true, true, false, true},
		{"small-top", 320, 240, true, true, false, false},
		{"detail-left", 720, 550, false, true, false, true},
		{"disabled", 720, 550, true, false, false, false},
		{"capture-cancelled", 720, 550, true, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const id = "stocks"
			hwnd := makeWindow("STATIC", "Stock title drag QA", 240, 200, tc.w, tc.h, 0, WS_POPUP, 0)
			if hwnd == 0 {
				t.Fatal("create test window")
			}
			defer pDestroyWindow.Call(hwnd)
			cfg := state.Defaults()
			s := cfg.Widgets[id]
			s.AutoEdgeCollapse = tc.auto
			cfg.Widgets[id] = s
			a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: cfg}, handles: map[string]uintptr{id: hwnd}, windows: map[uintptr]string{hwnd: id}, edge: map[string]*edgeState{}}
			app = a
			start, wa := getRect(hwnd), workArea(hwnd)
			const ax, ay = 55, 24
			if a.hitTest(hwnd, id, mouseDragParam(start.Left+ax, start.Top+ay)) != HTCAPTION {
				t.Fatal("stock title not draggable")
			}
			windowProc(hwnd, wmTitleLeftDown, HTCAPTION, mouseDragParam(start.Left+ax, start.Top+ay))
			if a.titleDrag.hwnd != hwnd {
				t.Fatal("direct drag not captured")
			}
			defer func() {
				if a.titleDrag.hwnd == hwnd {
					a.endTitleDrag(hwnd, id, true, false)
				}
			}()
			x, y := wa.Left+4, start.Top
			if tc.top {
				x, y = start.Left, wa.Top+4
			}
			a.moveTitleDrag(hwnd, POINT{X: x + ax, Y: y + ay})
			if _, collapsed := a.dockStatus(id); collapsed {
				t.Fatal("collapsed before mouse up")
			}
			if tc.cancel {
				windowProc(hwnd, 0x1f, 0, 0)
			} else {
				windowProc(hwnd, WM_LBUTTONUP, 0, mouseDragParam(ax, ay))
			}
			r := getRect(hwnd)
			side, collapsed := a.dockStatus(id)
			saved, _ := a.store.Widget(id)
			if !tc.wantIcon {
				wantY := y
				if tc.name == "small-top" {
					wantY = wa.Top // Align the small stock window, not its 38 px icon.
				}
				if collapsed || saved.EdgeDock != "" || r.Left != x || r.Top != wantY || int(r.Right-r.Left) != tc.w || int(r.Bottom-r.Top) != tc.h {
					t.Fatalf("panel should stay at drop: %+v dock=%q saved=%q", r, side, saved.EdgeDock)
				}
				return
			}
			wantSide := "left"
			atEdge := r.Left == wa.Left
			if tc.top {
				wantSide = "top"
				atEdge = r.Top == wa.Top
			}
			if !collapsed || side != wantSide || !atEdge || r.Right-r.Left != edgeTabW || r.Bottom-r.Top != edgeTabH || saved.EdgeDock != wantSide {
				t.Fatalf("expected top icon: %+v dock=%q saved=%q", r, side, saved.EdgeDock)
			}
			a.clickWidget(hwnd, id, 19, 19, false)
			r = getRect(hwnd)
			if _, c := a.dockStatus(id); c || int(r.Right-r.Left) != tc.w || int(r.Bottom-r.Top) != tc.h {
				t.Fatalf("click didn't restore detailed dimensions: %+v", r)
			}
		})
	}
}
