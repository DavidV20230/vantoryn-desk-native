package main

import (
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

func TestCryptoResizeKeepsQuoteChartSearchAndWatchlist(t *testing.T) {
	for _, size := range [][2]int{{252, 316}, {252, 562}, {308, 316}, {360, 445}, {421, 562}, {422, 561}, {539, 450}, {540, 450}, {560, 400}} {
		w, h := size[0], size[1]
		paintW := w
		if cryptoDocumentHeight(w, h) > h {
			paintW -= 22
		}
		dh := cryptoDocumentHeight(paintW, h)
		g := cryptoPanelLayout(paintW, dh)
		if cryptoUsesOriginalDetail(w, h) || smallPanel("crypto", w, h) || smallPanelButton("crypto", w, h).W != 0 {
			t.Fatalf("%v manual resize fell into legacy small panel", size)
		}
		for _, r := range []pickerRect{g.edit, g.add, g.title, g.status, g.price, g.change, g.plot, g.legend, g.source, g.stats, g.watch, g.prev, g.next, g.remove} {
			if r.X < 0 || r.Y < 0 || r.W <= 0 || r.H <= 0 || r.X+r.W > paintW || r.Y+r.H > dh {
				t.Fatalf("%v out of bounds %+v in %dx%d", size, r, paintW, dh)
			}
		}
		for _, r := range []pickerRect{g.edit, g.title, g.price, g.change, g.plot, g.controls.refresh} {
			if r.Y+r.H > h {
				t.Fatalf("%v core detail clipped %+v", size, r)
			}
		}
		for _, pair := range [][2]pickerRect{{g.edit, g.add}, {g.title, g.status}, {g.price, g.change}, {g.quote, g.watch}, {g.quote, g.stats}, {g.next, g.remove}} {
			if rectsIntersect(pair[0], pair[1]) {
				t.Fatalf("%v overlapping components %+v", size, pair)
			}
		}
		for i, r := range g.controls.ranges {
			if r.W < 29 || r.Y+r.H > h || rectsIntersect(r, g.controls.refresh) {
				t.Fatalf("%v range control clipped or overlapping %+v", size, r)
			}
			if selected, ok := g.controls.selectRange(r.X+r.W/2, r.Y+r.H/2, "1D"); !ok || selected != market.RangeOrder[i] {
				t.Fatalf("%v incorrect range %d: %q, %v", size, i, selected, ok)
			}
		}
		if g.watch.Y <= g.plot.Y+g.plot.H {
			t.Fatalf("%v narrow layout didn't stack controls", size)
		}
	}
}

func TestCryptoOriginalDetailAtDefaultAndLarger(t *testing.T) {
	for _, size := range [][2]int{{422, 562}, {590, 610}, {800, 600}, {1300, 820}} {
		w, h := size[0], size[1]
		if !cryptoUsesOriginalDetail(w, h) || cryptoDocumentHeight(w, h) != h || smallPanel("crypto", w, h) {
			t.Fatalf("%v failed to retain original detail", size)
		}
		if got := cryptoEditorLayout(w, h); got != (pickerRect{25, 80, w - 126, 27}) {
			t.Fatalf("%v original search editor moved: %+v", size, got)
		}
		if got := smallPanelButton("crypto", w, h); got != (pickerRect{w - 181, 14, 55, 27}) {
			t.Fatalf("%v original title control moved: %+v", size, got)
		}
		if got := marketFooter(true, w, h); got.cycle || got.ranges[0] != (pickerRect{18, h - 80, got.ranges[0].W, 32}) || got.refresh.X+got.refresh.W != w-18 {
			t.Fatalf("%v original footer moved: %+v", size, got)
		}
	}
}
