package main

import (
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

func TestActualStockResizeKeepsQuoteChartAndWatchlist(t *testing.T) {
	tests := []struct {
		w, h  int
		split bool
	}{
		{1280, 740, true}, {830, 670, true}, {660, 516, true}, {598, 484, true},
		{555, 516, false}, {460, 588, false}, {332, 218, false}, {300, 218, false}, {252, 186, false},
	}
	inside := func(outer, inner pickerRect) bool {
		return inner.W > 0 && inner.H > 0 && outer.contains(inner.X, inner.Y) && outer.contains(inner.X+inner.W-1, inner.Y+inner.H-1)
	}
	overlaps := func(a, b pickerRect) bool { return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H }
	for _, c := range tests {
		w, h := stockBodySize(c.w, c.h, 22)
		g := stockDetailLayout(w, h)
		root := pickerRect{0, 0, w, h}
		if smallPanel("stocks", c.w, c.h) || g.split != c.split || !inside(root, g.left) || !inside(root, g.right) || overlaps(g.left, g.right) {
			t.Fatalf("%dx%d lost chart or details: %+v", c.w, c.h, g)
		}
		if c.split && (g.left.Y != g.right.Y || g.left.X+g.left.W >= g.right.X) {
			t.Fatalf("chart isn't to the left at %dx%d", c.w, c.h)
		}
		if !c.split && (g.left.X != g.right.X || g.left.Y+g.left.H >= g.right.Y) {
			t.Fatalf("narrow details didn't stack at %dx%d", c.w, c.h)
		}
		if !inside(g.left, g.plot) || g.plot.H < 110 || !inside(g.left, g.quotes.price) || !inside(g.right, g.summary) || !inside(g.right, g.list) || g.visibleRows() < 1 {
			t.Fatalf("%dx%d chart, price, summary or row clipped: %+v", c.w, c.h, g)
		}
		tools := stockTools(w)
		header := pickerRect{0, 57, w, stockScrollTop - 57}
		for _, r := range []pickerRect{tools.stocks, tools.indices, tools.edit, tools.add} {
			if !inside(header, r) {
				t.Fatalf("%dx%d fixed control clipped: %+v", c.w, c.h, r)
			}
		}
		if overlaps(tools.edit, tools.add) || overlaps(tools.stocks, tools.indices) || stockTabAt(w, tools.indices.X+4, tools.indices.Y+4) != "indices" {
			t.Fatalf("%dx%d fixed controls overlap or don't hit", c.w, c.h)
		}
		for i, r := range g.controls.ranges {
			value, ok := g.controls.selectRange(r.X+r.W/2, r.Y+3, "")
			if !inside(g.left, r) || overlaps(r, g.controls.refresh) || overlaps(r, g.plot) || !ok || value != market.RangeOrder[i] {
				t.Fatalf("%dx%d range is not reachable: %+v", c.w, c.h, r)
			}
		}
		if len(g.controls.ranges) != len(market.RangeOrder) {
			t.Fatal("one or more ranges hidden")
		}
		for i := 0; i < g.visibleRows(); i++ {
			r := g.row(i)
			if g.rowAt(r.X, r.Y) != i || g.rowAt(r.X, r.Y+r.H) != -1 {
				t.Fatalf("%dx%d row hit differs from painted bounds", c.w, c.h)
			}
		}
		bottom := g.remove.Y + g.remove.H - scrollLimit(h, c.h)
		if bottom > c.h {
			t.Fatalf("%dx%d remove action cannot scroll into view", c.w, c.h)
		}
	}
}
