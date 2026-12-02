package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"testing"
)

func TestOwnerPickerFitsCommonScreenWithoutMandatoryScroll(t *testing.T) {
	count := len(state.PickerOrder(state.Defaults()))
	for _, q := range []struct {
		w, h    int
		percent float64
	}{{720, 400, 75}, {900, 510, 100}, {1012, 564, 125}, {1280, 720, 125}} {
		g := pickerLayout(q.w, q.h, q.percent, count)
		t.Logf("%v items, %dx%d @%.0f%% -> %d cols, cards %dx%d, center %dx%d, tool scroll=%d, settings scroll=%d", count, q.w, q.h, q.percent, g.Cols, g.CardW, g.CardH, g.CenterW, g.GridBottom-g.GridTop, g.MaxScroll, g.LeftMaxScroll)
		if (q.w >= 1280 && g.MaxScroll > 0) || g.LeftMaxScroll > 0 {
			t.Errorf("unexpected scroll on normal screen %dx%d @ %.0f%%", q.w, q.h, q.percent)
		}
		for i := 0; i < count; i++ {
			_, top, _, cardH := g.at(i, 0)
			offset := clamp(top+cardH-g.GridBottom, 0, g.MaxScroll)
			x, y, w, h := g.at(i, offset)
			if x < g.CenterX || x+w > g.CenterX+g.CenterW-5 || y < g.GridTop || y+h > g.GridBottom {
				t.Fatalf("card %d clipped: %d,%d %dx%d %+v", i, x, y, w, h, g)
			}
			if got := g.indexAt(x+w/2, y+h/2, offset, count); got != i {
				t.Fatalf("card hit mismatch %d got %d", i, got)
			}
		}
		for i := 0; i < 4; i++ {
			r := g.modeRect(i, 0)
			if r.Y < g.LeftContentTop || r.Y+r.H > g.LeftContentBottom {
				t.Errorf("mode %d offscreen", i)
			}
			r = g.presetRect(i, 0)
			if r.Y < g.LeftContentTop || r.Y+r.H > g.LeftContentBottom {
				t.Errorf("preset %d offscreen", i)
			}
		}
		if g.resetRect(0).Y+g.resetRect(0).H > g.LeftContentBottom {
			t.Errorf("reset hidden")
		}
	}
}
