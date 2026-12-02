package main

import "testing"

func TestPickerShutdownControlStaysInFooter(t *testing.T) {
	for _, size := range []struct{ w, h, zoom int }{{660, 400, 75}, {900, 510, 100}, {1350, 765, 150}} {
		g := pickerLayout(size.w, size.h, float64(size.zoom), 16)
		r := g.shutdownRect()
		if r.W < 70 || r.X < g.CenterX || r.X+r.W > g.CenterX+g.CenterW || r.Y != g.FooterY || rectsIntersect(r, g.selectRect()) || rectsIntersect(r, g.clearRect()) {
			t.Fatalf("shutdown footer overlaps at %+v: %+v", size, r)
		}
	}
}

func TestPickerPresetZoomAndAnimation(t *testing.T) {
	for _, tc := range []struct{ input, want int }{{70, 100}, {99, 100}, {120, 125}, {134, 125}, {168, 150}, {194, 200}, {200, 200}} {
		if got := nearestPickerZoom(tc.input); got != tc.want {
			t.Errorf("zoom %d -> %d, want %d", tc.input, got, tc.want)
		}
	}
	if easeOutCubic(0) != 0 || easeOutCubic(1) != 1 || easeOutCubic(.5) <= .5 {
		t.Fatal("zoom easing must advance smoothly and finish at the target")
	}
}

func TestPickerSingleScrollableListAndHitTesting(t *testing.T) {
	for _, tc := range []struct {
		w, h int
		pct  float64
	}{{800, 590, 75}, {1080, 630, 100}, {1350, 790, 125}, {1600, 880, 150}} {
		g := pickerLayout(tc.w, tc.h, tc.pct, 50)
		if g.Cols < 2 || g.Cols > 4 || g.MaxScroll <= 0 {
			t.Fatalf("%+v: all 50 widgets must be reachable by scrolling, not paging", tc)
		}
		for _, i := range []int{0, 9, 22, 49} {
			x, y, cw, ch := g.at(i, 0)
			offset := max(0, min(g.MaxScroll, y-g.GridTop+ch/2))
			x, y, cw, ch = g.at(i, offset)
			if y+ch/2 < g.GridTop || y+ch/2 >= g.GridBottom {
				continue // offscreen cells only respond after wheel scrolling
			}
			if got := g.indexAt(x+cw/2, y+ch/2, offset, 50); got != i {
				t.Fatalf("%+v index %d -> %d (offset %d)", tc, i, got, offset)
			}
		}
		if g.indexAt(g.CenterX, g.GridBottom+1, 0, 50) != -1 {
			t.Fatal("footer click must not toggle a widget")
		}
		if g.scroll(0, 999999) != g.MaxScroll || g.scroll(g.MaxScroll, -999999) != 0 {
			t.Fatal("wheel offset must clamp to the complete card list")
		}
	}
}

func TestPickerElementsActuallyGrowAtZoom(t *testing.T) {
	a := pickerLayout(1080, 630, 100, 24)
	b := pickerLayout(1620, 945, 150, 24)
	if b.CardH <= a.CardH || b.CardW <= a.CardW || b.LeftW <= a.LeftW || b.Zoom <= a.Zoom {
		t.Fatalf("zoom must enlarge content, not only window: 100%%=%+v 150%%=%+v", a, b)
	}
}

func TestControlCenterNoPaginationAtAnyZoom(t *testing.T) {
	for _, tc := range []struct {
		w, h int
		zoom float64
	}{{800, 590, 75}, {1080, 630, 100}, {1350, 788, 125}, {1620, 945, 150}} {
		// 120 tools exceed the viewport even after responsive reflow; 42
		// may legitimately fit in a tall picker without unnecessary scrolling.
		g := pickerLayout(tc.w, tc.h, tc.zoom, 120)
		if g.MaxScroll <= 0 {
			t.Fatalf("long tool list must scroll at %v", tc)
		}
		last := 119
		x, y, cw, ch := g.at(last, g.MaxScroll)
		if x < g.CenterX || x+cw > g.CenterX+g.CenterW || y+ch <= g.GridTop || y >= g.GridBottom {
			t.Fatalf("last card not reachable at %v: %+v", tc, g)
		}
		if got := g.indexAt(x+cw/2, max(g.GridTop, y)+1, g.MaxScroll, 120); got != last {
			t.Fatalf("last card hit mismatch: got %d want %d", got, last)
		}
	}
}

// An ordinary desktop must retain the reference screenshot's four-column
// selector, while the fifth row remains scrollable rather than paginated.
func TestOriginalInspiredSelectorGeometry(t *testing.T) {
	for _, tc := range []struct {
		w, h  int
		scale float64
	}{
		{960, 530, 100}, {1200, 662, 125}, {1440, 795, 150},
	} {
		g := pickerLayout(tc.w, tc.h, tc.scale, 18)
		if g.Cols != 4 {
			t.Fatalf("reference grid should remain four columns at %+v: got %d", tc, g.Cols)
		}
		if g.CenterX <= g.LeftX+g.LeftW || g.CenterX+g.CenterW >= g.RightX {
			t.Fatalf("overlapping panels: %+v", g)
		}
		if g.CardH <= 0 || g.CardW <= 0 {
			t.Fatalf("invalid cards: %+v", g)
		}
		for i := 0; i < 18; i++ {
			x, y, w, h := g.at(i, 0)
			if x < g.CenterX || x+w > g.CenterX+g.CenterW || h < 40 || y < g.GridTop {
				t.Fatalf("bad card %d: %+v", i, g)
			}
		}
		if g.ContentHeight > g.GridBottom-g.GridTop && g.MaxScroll <= 0 {
			t.Fatalf("overflowing fifth row must be scrollable at %+v", tc)
		}
	}
}
