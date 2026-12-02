package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

const cryptoScrollTop = 100
const cryptoStackedMinHeight = 520

func cryptoUsesOriginalDetail(w, h int) bool {
	original := state.WidgetDetailSize["crypto"]
	return w >= original[0] && h >= original[1]
}

func cryptoEditorLayout(w, h int) pickerRect {
	if cryptoUsesOriginalDetail(w, h) {
		return pickerRect{25, 80, max(60, w-126), 27}
	}
	return cryptoPanelLayout(w, h).edit
}

type cryptoPanelGeometry struct {
	search, edit, add, quote, title, status, price, change, plot, legend, source pickerRect
	watch, stats, watchTitle, prev, next, page, remove                           pickerRect
	rows                                                                         [2]pickerRect
	suggestions                                                                  [3]pickerRect
	controls                                                                     marketControls
}

func cryptoDocumentHeight(w, h int) int {
	if cryptoUsesOriginalDetail(w, h) {
		return h
	}
	return max(h, cryptoStackedMinHeight)
}

func cryptoPanelLayout(w, h int) cryptoPanelGeometry {
	h = cryptoDocumentHeight(w, h)
	const inset, top, gap = 12, 104, 9
	full := w - 2*inset
	g := cryptoPanelGeometry{
		search: pickerRect{inset, 63, full, 30},
		edit:   pickerRect{inset + 5, 66, full - 90, 24},
		add:    pickerRect{w - inset - 77, 64, 75, 27},
	}
	x, y, iw := inset+9, top+4, full-18
	g.title = pickerRect{x, y, iw * 43 / 100, 20}
	g.status = pickerRect{x + g.title.W + 3, y, iw - g.title.W - 3, 20}
	g.change = cryptoDeltaLayout(x, y+21, iw, 33, iw < 360)
	g.price = pickerRect{x, y + 21, g.change.X - x - 4, 33}
	plotH := 70 + clamp((h-cryptoStackedMinHeight)/3, 0, 122)
	g.plot = pickerRect{x + 2, y + 62, iw - 59, plotH}
	rowY := g.plot.Y + g.plot.H + 17
	rw := 63
	bx := x + iw - rw
	g.controls.refresh = pickerRect{bx, rowY, rw, 22}
	room := bx - x - 5
	cols := len(market.RangeOrder)
	if room < cols*34 {
		cols = 3
	}
	bw := min(51, (room-(cols-1)*3)/cols)
	for i := range market.RangeOrder {
		g.controls.ranges = append(g.controls.ranges, pickerRect{x + (i%cols)*(bw+3), rowY + (i/cols)*24, bw, 22})
	}
	rows := (len(market.RangeOrder) + cols - 1) / cols
	g.legend = pickerRect{x, rowY + rows*24, iw, 15}
	g.source = pickerRect{x, g.legend.Y + 15, iw, 15}
	g.quote = pickerRect{inset, top, full, g.source.Y + 20 - top}
	g.stats = pickerRect{inset, g.quote.Y + g.quote.H + gap, full, 51}
	g.watch = pickerRect{inset, g.stats.Y + g.stats.H + gap, full, 108}
	xx, ww, yy := g.watch.X+7, g.watch.W-14, g.watch.Y+4
	g.watchTitle = pickerRect{xx, yy, ww, 17}
	for i := range g.rows {
		g.rows[i] = pickerRect{xx, yy + 18 + i*27, ww, 25}
	}
	py := yy + 75
	g.prev = pickerRect{xx, py, 27, 23}
	g.page = pickerRect{xx + 29, py, 41, 23}
	g.next = pickerRect{xx + 72, py, 27, 23}
	g.remove = pickerRect{xx + ww - min(88, ww-104), py, min(88, ww-104), 23}
	for i := range g.suggestions {
		g.suggestions[i] = pickerRect{inset + 1, top + i*27, full - 2, 26}
	}
	return g
}
