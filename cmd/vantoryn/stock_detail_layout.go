package main

import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"

const stockScrollTop = 119
const stockSplitMin = 560

type stockToolbar struct{ stocks, indices, search, edit, add pickerRect }

func stockTools(w int) stockToolbar {
	g := stockToolbar{stocks: pickerRect{12, 59, 65, 27}, indices: pickerRect{81, 59, 87, 27}}
	x, y := 12, 90
	if w >= 440 {
		x, y = max(180, w-288), 68
		g.stocks.Y, g.indices.Y = y, y
	}
	g.search = pickerRect{x, y, w - x - 12, 27}
	g.add = pickerRect{w - 76, y, 64, 27}
	g.edit = pickerRect{x + 5, y + 2, g.add.X - x - 11, 23}
	return g
}

func stockPanelDocumentHeight(w, h int) int {
	if w >= stockSplitMin {
		return max(490, h)
	}
	return max(700, h)
}
func stockBodySize(w, h, gutter int) (int, int) {
	if stockPanelDocumentHeight(w, h) > h {
		w = max(80, w-gutter)
	}
	return w, stockPanelDocumentHeight(w, h)
}

type stockBodyGeometry struct {
	left, right, plot, summary, watchTitle, list, prev, next, page, remove, legend, source pickerRect
	quotes                                                                                 stockHeading
	controls                                                                               marketControls
	rowH                                                                                   int
	split                                                                                  bool
}

func stockDetailLayout(w, h int) stockBodyGeometry {
	h = stockPanelDocumentHeight(w, h)
	const top, gap, inset = 124, 10, 12
	inner := w - 2*inset
	g := stockBodyGeometry{split: w >= stockSplitMin, rowH: 33}
	if g.split {
		rw := clamp(w*31/100, 175, 335)
		g.left = pickerRect{inset, top, inner - rw - gap, h - top - inset}
		g.right = pickerRect{inset + g.left.W + gap, top, rw, g.left.H}
	} else {
		g.rowH = 25
		lh := clamp(330+(h-700)/2, 330, 455)
		g.left = pickerRect{inset, top, inner, lh}
		g.right = pickerRect{inset, top + lh + gap, inner, h - top - lh - gap - inset}
	}
	l := g.left
	x, y, lw := l.X+9, l.Y+6, l.W-18
	if !g.split {
		lw = l.W - 16
	}
	labelW := lw * 57 / 100
	g.quotes = stockHeading{
		title: pickerRect{x, y, lw, 25}, symbol: pickerRect{x, y + 25, labelW, 17},
		status: pickerRect{x + labelW + 3, y + 25, lw - labelW - 3, 17},
		price:  pickerRect{x, y + 42, labelW, 32}, change: pickerRect{x + labelW + 3, y + 42, lw - labelW - 3, 30},
		source: pickerRect{x, y + 74, lw, 17},
	}
	bottom := l.Y + l.H
	g.source = pickerRect{x, bottom - 20, lw, 16}
	rows, cols := 29, 6
	if lw < 324 {
		rows, cols = 54, 3
	}
	cy := g.source.Y - rows - 3
	rx := x + lw - 69
	g.controls.refresh = pickerRect{rx, cy + (rows-26)/2, 69, 26}
	bw := min(58, (rx-x-cols*4)/cols)
	for i := range market.RangeOrder {
		g.controls.ranges = append(g.controls.ranges, pickerRect{x + (i%cols)*(bw+4), cy + (i/cols)*27, bw, 25})
	}
	g.legend = pickerRect{x, cy - 17, lw, 15}
	g.plot = pickerRect{x, y + 94, lw, g.legend.Y - y - 97}
	r := g.right
	sx, sw, sy, sb := r.X+8, r.W-16, r.Y, r.Y+r.H
	g.summary = pickerRect{sx, sy + 6, sw, 64}
	g.watchTitle = pickerRect{sx, sy + 73, sw, 21}
	g.remove = pickerRect{sx, sb - 30, sw, 24}
	g.prev = pickerRect{sx, sb - 57, 41, 24}
	g.next = pickerRect{sx + sw - 41, g.prev.Y, 41, 24}
	g.page = pickerRect{sx + 45, g.prev.Y, sw - 90, 24}
	ly := g.watchTitle.Y + g.watchTitle.H + 2
	g.list = pickerRect{sx, ly, sw, max(0, (g.prev.Y-ly-3)/g.rowH) * g.rowH}
	return g
}
func (g stockBodyGeometry) visibleRows() int { return g.list.H / g.rowH }
func (g stockBodyGeometry) row(i int) pickerRect {
	return pickerRect{g.list.X, g.list.Y + i*g.rowH, g.list.W, g.rowH - 2}
}
func (g stockBodyGeometry) rowAt(x, y int) int {
	if !g.list.contains(x, y) {
		return -1
	}
	i := (y - g.list.Y) / g.rowH
	if g.row(i).contains(x, y) {
		return i
	}
	return -1
}
func stockPages(n, limit int) int { limit = max(1, limit); return max(1, (n+limit-1)/limit) }

func stockUseDetailSize(w, h int) bool { return w < stockSplitMin || h < 490 }
