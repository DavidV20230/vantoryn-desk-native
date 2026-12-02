package main

import "testing"

func TestOwnerZoomPresetsAlwaysApplyInsidePanel(t *testing.T) {
	for _, tc := range []struct {
		width, height int
		percent       float64
	}{
		{800, 590, 75}, {800, 590, 125}, {800, 590, 150}, {1024, 590, 150}, {1620, 945, 150},
	} {
		g := pickerLayout(tc.width, tc.height, tc.percent, 32)
		if g.Zoom != pickerFittedZoom(tc.width, tc.height, tc.percent) || g.Zoom > tc.percent/100 {
			t.Fatalf("effective zoom must fit both client area and target: %+v %+v", tc, g)
		}
		if g.LeftContentBottom <= g.LeftContentTop {
			t.Fatalf("left viewport invalid %+v", g)
		}
		if g.CardW <= 0 || g.CenterW <= 0 || g.CardH < 40 {
			t.Fatalf("clipped card %+v", g)
		}
		if g.Cols < 1 || g.Cols > 4 {
			t.Fatalf("columns invalid %+v", g)
		}
		if g.OpacityX < g.CenterX || g.OpacityX+g.OpacityW > g.CenterX+g.CenterW {
			t.Fatalf("opacity outside center %+v", g)
		}
		if g.CenterW < int(435*g.Zoom) && g.OpacityY >= g.FooterY {
			t.Fatalf("narrow panel opacity should use separate row: %+v", g)
		}
		// Even very small windows can scroll to the final tool and setting.
		x, y, w, h := g.at(31, g.MaxScroll)
		if g.indexAt(x+w/2, max(g.GridTop, y)+min(h/2, max(1, g.GridBottom-max(g.GridTop, y)-1)), g.MaxScroll, 32) != 31 {
			t.Fatalf("last widget inaccessible %+v", g)
		}
		if g.clampLeftScroll(999999) != g.LeftMaxScroll {
			t.Fatalf("settings document not scrollable %+v", g)
		}
	}
}
