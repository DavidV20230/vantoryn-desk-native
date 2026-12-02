//go:build windows

package main

import (
	"runtime"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func mouseDragParam(x, y int32) uintptr {
	return uintptr(uint16(x)) | uintptr(uint16(y))<<16
}

func TestDirectTitleDragNativeWindowStopsAtDrop(t *testing.T) {
	old := app
	defer func() { app = old }()
	for _, id := range []string{"_picker", "clock", "gaming"} {
		t.Run(id, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			// Hidden real HWND; no pointer warping or customer configuration.
			h := makeWindow("STATIC", "Title motion QA", 300, 260, 680, 410, 0, WS_POPUP, 0)
			if h == 0 {
				t.Fatal("could not create Win32 test window")
			}
			defer pDestroyWindow.Call(h)
			c := state.Defaults()
			if id == "clock" {
				v := c.Widgets[id]
				v.EdgeDock = "left"
				c.Widgets[id] = v
			}
			a := &Application{store: &state.Store{Config: c}, windows: map[uintptr]string{h: id}, handles: map[string]uintptr{id: h}, edge: map[string]*edgeState{}}
			if id == "clock" {
				a.edge[id] = &edgeState{side: "left", expanded: true, normalX: 300, normalY: 260, normalW: 680, normalH: 410}
			}
			app = a
			start := getRect(h)
			setRounded(h, 680, 410)
			rgn, _, _ := pCreateRectRgn.Call(0, 0, 0, 0)
			defer pDeleteObject.Call(rgn)
			getRgn := user32.NewProc("GetWindowRgn")
			const anchorX, anchorY = 55, 24
			if got := a.hitTest(h, id, mouseDragParam(start.Left+anchorX, start.Top+anchorY)); got != HTCAPTION {
				t.Fatalf("title hit=%d, wanted HTCAPTION", got)
			}
			windowProc(h, wmTitleLeftDown, HTCAPTION, mouseDragParam(start.Left+anchorX, start.Top+anchorY))
			if a.titleDrag.hwnd != h || a.sizingWindow != h {
				t.Fatal("title did not capture direct drag")
			}
			if got, _, _ := getRgn.Call(h, rgn); got == 0 {
				t.Fatal("rounded window region was removed during the drag")
			}
			check := func(x, y int32) {
				t.Helper()
				r := getRect(h)
				if r.Left != x || r.Top != y || r.Right-r.Left != start.Right-start.Left || r.Bottom-r.Top != start.Bottom-start.Top {
					t.Fatalf("Win32 window is %+v, expected origin (%d,%d) with original size", r, x, y)
				}
			}
			for _, x := range []int32{331, 504, 439, 242, 312} {
				a.moveTitleDrag(h, POINT{X: x + anchorX, Y: start.Top + anchorY})
				check(x, start.Top)
			}
			wa := workArea(h)
			dropX := wa.Left + 35 // inside the free-placement area, outside the collapse threshold
			last := getRect(h)
			windowProc(h, WM_LBUTTONUP, 0, mouseDragParam(dropX+anchorX-last.Left, anchorY))
			if a.titleDrag.hwnd != 0 || a.sizingWindow != 0 {
				t.Fatal("drag state not released")
			}
			check(dropX, start.Top)
			a.moveTitleDrag(h, POINT{X: 593, Y: 444}) // late motion does not glide after mouse-up
			check(dropX, start.Top)
			if id != "_picker" {
				v, _ := a.store.Widget(id)
				if v.X != int(dropX) || v.Y != int(start.Top) || v.EdgeDock != "" {
					t.Fatalf("persisted widget instead of requested drop: %+v", v)
				}
				if id == "gaming" && !v.GamePositionManual {
					t.Fatal("gaming overlay could snap back under auto-follow")
				}
			}
		})
	}
}

func TestGamingCompactTitleDropNativelyAlignsWithoutCollapsing(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old := app
	defer func() { app = old }()

	for _, tc := range []struct {
		name                    string
		auto, cancel, wantAlign bool
	}{
		{"enabled", true, false, true},
		{"disabled", false, false, false},
		{"cancelled", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const id = "gaming"
			const width, height = 350, state.GamingStripHeight
			hwnd := makeWindow("STATIC", "Compact gaming snap QA", 240, 220, width, height, WS_EX_TOOLWINDOW, WS_POPUP, 0)
			if hwnd == 0 {
				t.Fatal("create test window")
			}
			defer pDestroyWindow.Call(hwnd)

			cfg := state.Defaults()
			game := cfg.Widgets[id]
			game.Compact, game.AutoEdgeCollapse = true, tc.auto
			game.LayerMode = "follow"
			cfg.Widgets[id] = game
			a := &Application{store: &state.Store{Config: cfg}, handles: map[string]uintptr{id: hwnd}, windows: map[uintptr]string{hwnd: id}, edge: map[string]*edgeState{}}
			app = a
			start, area := getRect(hwnd), workArea(hwnd)
			const ax, ay = 55, 24
			if got := a.hitTest(hwnd, id, mouseDragParam(start.Left+ax, start.Top+ay)); got != HTCAPTION {
				t.Fatalf("compact gaming title not draggable: %d", got)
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
			dropX, dropY := start.Left+30, area.Top+5
			a.moveTitleDrag(hwnd, POINT{X: dropX + ax, Y: dropY + ay})
			if got := getRect(hwnd); got.Left != dropX || got.Top != dropY {
				t.Fatalf("window should move freely until drop: %+v", got)
			}
			if tc.cancel {
				windowProc(hwnd, 0x1f, 0, 0)
			} else {
				windowProc(hwnd, WM_LBUTTONUP, 0, mouseDragParam(ax, ay))
			}
			if tc.wantAlign {
				dropY = area.Top
			}
			r := getRect(hwnd)
			if r.Left != dropX || r.Top != dropY || r.Right-r.Left != width || r.Bottom-r.Top != height {
				t.Fatalf("compact strip did not retain dimensions/align correctly: %+v, want (%d,%d) %dx%d", r, dropX, dropY, width, height)
			}
			saved, _ := a.store.Widget(id)
			if side, collapsed := a.dockStatus(id); side != "" || collapsed || saved.EdgeDock != "" || !saved.Compact || saved.LayerMode != "follow" || !saved.GamePositionManual || saved.Y != int(dropY) {
				t.Fatalf("snap changed strip/profile instead of just position: dock=%q collapsed=%v saved=%+v", side, collapsed, saved)
			}
		})
	}
}
