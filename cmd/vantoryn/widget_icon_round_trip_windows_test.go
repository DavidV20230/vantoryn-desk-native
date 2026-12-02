//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestWidgetsWithoutSmallPanelCollapseAndReopen(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous := app
	defer func() { app = previous }()
	for _, tc := range []struct {
		id      string
		w, h    int
		edge    string
		compact bool
	}{
		{"dock", 238, 156, "top", false},
		{"system", 446, 370, "right", false},
		{"report", 480, 410, "left", false},
		{"note", 188, 106, "", true},
	} {
		t.Run(tc.id, func(t *testing.T) {
			// t.Run uses a new goroutine; the HWND must stay on its owner thread.
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			h := makeWindow("STATIC", "Icon round trip QA", 260, 200, tc.w, tc.h, 0, WS_POPUP, 0)
			if h == 0 {
				t.Fatal("native test window not created")
			}
			defer pDestroyWindow.Call(h)
			cfg := state.Defaults()
			v := cfg.Widgets[tc.id]
			v.AutoEdgeCollapse = true
			v.Compact = tc.compact
			cfg.Widgets[tc.id] = v
			a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: cfg}, handles: map[string]uintptr{tc.id: h}, windows: map[uintptr]string{h: tc.id}, edge: map[string]*edgeState{}}
			app = a
			click := func(x, y int32) { windowProc(h, WM_LBUTTONUP, 0, mouseDragParam(x, y)) }
			verify := func(w, hg int) {
				t.Helper()
				r := getRect(h)
				if int(r.Right-r.Left) != w || int(r.Bottom-r.Top) != hg {
					t.Fatalf("native size %+v, expected %dx%d", r, w, hg)
				}
			}
			// The same title button that the visible header uses.
			hw := tc.w
			if a.widgetDocumentHeight(tc.id, hw, tc.h) > tc.h && a.widgetDocumentHeight(tc.id, max(80, hw-widgetScrollbarGutter), tc.h) > tc.h {
				hw = max(80, hw-widgetScrollbarGutter)
			}
			pressIcon := func() { click(int32(hw-69), 28) }
			for i := 0; i < 2; i++ {
				pressIcon()
				verify(edgeTabW, edgeTabH)
				click(19, 19)
				verify(tc.w, tc.h)
			}
			if tc.edge == "" {
				return
			}
			// Reposition away from the first dock; then drag the actual native title
			// toward the requested edge without synthesizing global mouse movement.
			a.undockWidget(tc.id)
			r := getRect(h)
			wa := workArea(h)
			x, y := r.Left, r.Top
			switch tc.edge {
			case "top":
				y = wa.Top + 4
			case "left":
				x = wa.Left + 4
			case "right":
				x = wa.Right - int32(tc.w) - 4
			}
			const ax, ay = 55, 24
			windowProc(h, wmTitleLeftDown, HTCAPTION, mouseDragParam(r.Left+ax, r.Top+ay))
			if a.titleDrag.hwnd != h {
				t.Fatal("native title drag not started")
			}
			a.moveTitleDrag(h, POINT{X: x + ax, Y: y + ay})
			click(ax, ay)
			verify(edgeTabW, edgeTabH)
			if side, c := a.dockStatus(tc.id); !c || side != tc.edge {
				t.Fatalf("edge=%q collapsed=%t, want %q", side, c, tc.edge)
			}
			click(19, 19)
			verify(tc.w, tc.h)
		})
	}
}
