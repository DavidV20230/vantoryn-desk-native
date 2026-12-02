//go:build windows

package main

func toolAccent(d toolDesign) uintptr {
	base := dRGB(byte(d.brand>>16), byte(d.brand>>8), byte(d.brand))
	return mixComic(base, comicMint, 40)
}

func drawToolHeader(p *Canvas, d toolDesign) {
	w := p.W
	if d.mark == toolNone || w < 100 {
		comicBand(p, w, 52, false, comicTrim)
		return
	}
	accent := toolAccent(d)
	face := mixComic(comicBase, accent, 24)
	layer := mixComic(comicBase, accent, 47)
	x1 := max(60, w-220)
	// The rest of the window keeps its original geometry and readable data.
	materialPlate(p, pickerRect{2, 2, w - 4, 49}, face)
	switch d.mark {
	case toolNote, toolNews, toolReport:
		p.fill(48, 6, 2, 40, layer)
	case toolGaming, toolController, toolSystem:
		p.line(49, 47, w-17, 47, layer, 2)
	case toolClock, toolFocus, toolDnd:
		p.line(51, 46, w-25, 46, layer, 1)
	case toolCrypto, toolStocks, toolMarket:
		p.fill(51, 44, w-83, 4, layer)
	}
	if w >= 229 {
		drawToolPattern(p, d.mark, pickerRect{x1, 9, min(86, w-x1-102), 29}, layer, false)
	}
	p.line(11, 51, w-11, 51, mixComic(accent, comicBase, 72), 1)
	if w >= 148 {
		widgetMaterialEdge(p, pickerRect{max(90, w-106), 44, min(88, w-103), 6}, accent)
		drawToolPattern(p, d.mark, pickerRect{51, 47, min(43, max(18, w/6)), 5}, accent, true)
	}
}
func drawToolBadge(p *Canvas, d toolDesign, r pickerRect) {
	a := toolAccent(d)
	x, y, w, h := r.X, r.Y, r.W, r.H
	ink := mixComic(comicBase, a, 57)
	defer badgeMaterial(p, r, a)
	switch d.mark {
	case toolClock, toolFocus, toolDnd, toolCrypto:
		p.circle(x+w/2, y+h/2, 19, a)
		p.circle(x+w/2, y+h/2, 17, ink)
	case toolNote, toolNews, toolTodo, toolCalendar, toolReport:
		p.fill(x+2, y+2, w-5, h-4, a)
		p.fill(x+4, y+4, w-9, h-8, ink)
		if d.mark == toolCalendar {
			p.fill(x+5, y+7, w-11, 4, a)
		}
		if d.mark == toolNote {
			for i := 0; i < 3; i++ {
				p.fill(x, y+9+i*10, 6, 2, a)
			}
		}
	case toolDock, toolWeather, toolWeb:
		p.rounded(x, y, w-3, h-2, 10, a)
		p.rounded(x+2, y+2, w-7, h-6, 8, ink)
	default:
		p.comicCut(x, y, w-2, h-2, 9, a)
		p.comicCut(x+2, y+2, w-6, h-6, 7, ink)
	}
}

func drawToolPattern(p *Canvas, m toolMark, r pickerRect, c uintptr, small bool) {
	if r.W < 13 || r.H < 1 {
		return
	}
	x, y, w, h := r.X, r.Y, r.W, r.H
	// Coordinates are defined in a tiny normalized engraving grid.
	q := func(px, py int) (int, int) { return x + px*(w-1)/30, y + py*(h-1)/8 }
	line := func(a, b, d, e int) { ax, ay := q(a, b); bx, by := q(d, e); p.line(ax, ay, bx, by, c, 1) }
	dot := func(a, b int) { ax, ay := q(a, b); p.fill(ax, ay, 2, 2, c) }
	switch m {
	case toolDock:
		for j := 0; j < 2; j++ {
			for i := 0; i < 4; i++ {
				dot(2+i*7, 1+j*5)
			}
		}
	case toolClock:
		for i := 0; i < 8; i++ {
			line(i*4, 8-i%2*4, i*4, 8)
		}
	case toolCrypto:
		for i := 0; i < 3; i++ {
			x0 := 1 + i*10
			line(x0, 3, x0+4, 0)
			line(x0+4, 0, x0+8, 3)
			line(x0+8, 3, x0+4, 8)
			line(x0+4, 8, x0, 3)
		}
	case toolWeather:
		line(0, 6, 8, 6)
		line(8, 6, 11, 3)
		line(11, 3, 17, 3)
		line(17, 3, 20, 1)
		line(20, 1, 26, 1)
		line(26, 1, 30, 4)
	case toolNews:
		line(0, 1, 30, 1)
		line(0, 4, 12, 4)
		line(15, 4, 30, 4)
		line(0, 7, 21, 7)
	case toolSystem:
		line(0, 1, 5, 1)
		line(5, 1, 10, 7)
		line(10, 7, 19, 7)
		line(19, 7, 24, 3)
		line(24, 3, 30, 3)
		dot(29, 2)
	case toolGaming:
		for i := 0; i < 4; i++ {
			line(i*7, 8, i*7+5, 0)
			line(i*7+1, 8, i*7+6, 0)
		}
	case toolController:
		line(0, 4, 8, 4)
		line(4, 0, 4, 8)
		dot(18, 4)
		dot(23, 1)
		dot(27, 4)
		dot(23, 7)
	case toolCleaner:
		for i := 0; i < 4; i++ {
			line(2+i*7, 0, i*7, 8)
			line(2+i*7, 0, 5+i*7, 7)
		}
	case toolWorkbench:
		for i := 0; i < 5; i++ {
			dx := 2 + i*6
			line(dx, 8, dx, 1+i)
			dot(dx+2, 7-i)
		}
	case toolTodo:
		for i := 0; i < 3; i++ {
			dx := i * 10
			line(dx, 4, dx+3, 7)
			line(dx+3, 7, dx+8, 1)
		}
	case toolNote:
		for i := 0; i < 3; i++ {
			line(0, i*3+1, 30, i*3+1)
			dot(3+i*5, 0)
		}
	case toolFocus:
		line(1, 0, 14, 8)
		line(14, 8, 27, 0)
		line(1, 8, 14, 0)
		line(14, 0, 27, 8)
	case toolCalendar:
		for j := 0; j < 3; j++ {
			line(0, j*4, 30, j*4)
		}
		for i := 0; i < 6; i++ {
			line(i*6, 0, i*6, 8)
		}
	case toolDnd:
		line(1, 2, 6, 7)
		line(6, 7, 14, 8)
		line(14, 8, 21, 6)
		dot(25, 1)
		dot(28, 5)
	case toolStocks:
		for i := 0; i < 6; i++ {
			lo := (i * i) % 5
			line(i*5+1, 0, i*5+1, 8)
			line(i*5, lo, i*5+2, min(8, lo+2))
		}
	case toolMarket:
		for i := 0; i < 8; i++ {
			line(i*4, 8-((i*5)%8), i*4, 8)
		}
	case toolReport:
		line(0, 0, 30, 0)
		line(0, 8, 30, 8)
		line(3, 4, 13, 4)
		line(16, 4, 25, 4)
		dot(28, 3)
	case toolWeb:
		line(0, 1, 30, 1)
		line(0, 7, 30, 7)
		dot(2, 4)
		dot(6, 4)
		dot(10, 4)
	}
}

func drawToolCardTrim(p *Canvas, x, y, w, h int) {
	if p.tool.mark == toolNone || w < 68 || h < 24 {
		return
	}
	c := mixComic(card, toolAccent(p.tool), 100)
	// Only use the outside margin of body cards; native editors and graph
	// scales keep their full readable surface.
	drawToolPattern(p, p.tool.mark, pickerRect{x + 8, y + 2, min(36, w/3), 4}, c, true)
	if w >= 130 && h >= 35 {
		widgetMaterialEdge(p, pickerRect{x + w - min(49, w/3) - 8, y + h - 5, min(49, w/3), 4}, c)
	}
}

// A short signature motion in the top lane. The lower lane continues to
// use the global theme, and every shared action still has its own press cue.
func toolIdleMotif(m toolMark, w, h int, u, t float64, bit func(int, int, int, int)) bool {
	if w < 12 || h < 2 {
		return false
	}
	x := int(u * float64(w-8))
	roll := int(t * float64(w))
	switch m {
	case toolDock:
		for i := 0; i < 4; i++ {
			if i <= int(u*4) {
				bit(2+i*4, 0, 2, h)
			}
		}
	case toolClock:
		bit(x, 0, 1, h)
		bit(x+3, h-1, 5, 1)
	case toolCrypto:
		bit(x, 0, 3, 2)
		bit(x+2, min(2, h-1), 3, 1)
		bit(x+4, 0, 3, 2)
	case toolWeather:
		bit(roll-2, 0, 7, 1)
		bit(roll+2, h-1, 8, 1)
	case toolNews:
		bit(x, 0, 5, 1)
		bit(x+7, h-1, 10, 1)
	case toolSystem:
		bit(x, 0, 2, h)
		bit(x+2, 0, 5, 1)
		bit(w-2-x, h-1, 3, 1)
	case toolGaming:
		for i := 0; i < 3; i++ {
			bit(roll+i*3, min(h-1, i), 2, 1)
		}
	case toolController:
		bit(x+1, 1, 3, 1)
		bit(x+2, 0, 1, h)
		bit(w-x-4, h-1, 2, 1)
	case toolCleaner:
		bit(w-x-4, 0, 2, h)
		bit(w-x-5, h-1, 5, 1)
	case toolWorkbench:
		for j := 0; j < 4; j++ {
			d := 1 + (int(t*8)+j*3)%h
			bit(w/2-9+j*5, h-d, 3, d)
		}
	case toolTodo:
		for i := 0; i < 3; i++ {
			if i <= int(u*3) {
				bit(i*6+2, h-1, 3, 1)
				bit(i*6+4, 0, 2, 1)
			}
		}
	case toolNote:
		for i := 0; i < 3; i++ {
			bit(roll+i*5, min(i, h-1), 3, 1)
		}
	case toolFocus:
		n := max(2, int(u*float64(w/3)))
		bit((w-n)/2, h-1, n, 1)
		bit(w/2, 0, 2, 1)
	case toolCalendar:
		for i := 0; i < 5; i++ {
			bit(2+i*4, 0, 2, 1)
		}
		bit(min(w-3, 2+int(t*5)*4), h-1, 3, 1)
	case toolDnd:
		bit(x+2, 0, 2, 1)
		bit(x, h-1, 2, 1)
	case toolStocks:
		for i := 0; i < 3; i++ {
			hh := 1 + (int(t*6)+i)%h
			bit(x+i*4, h-hh, 2, hh)
		}
	case toolMarket:
		for i := 0; i < 4; i++ {
			d := max(1, min(h, i+1))
			bit(w-x-i*4-4, h-d, 2, d)
		}
	case toolReport:
		bit(x, 0, 9, 1)
		bit(x+2, h-1, 4, 1)
	case toolWeb:
		bit(roll, 0, 8, 1)
		bit(roll+3, h-1, 7, 1)
	default:
		return false
	}
	return true
}
