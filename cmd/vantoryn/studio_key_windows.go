//go:build windows

package main

// Silhouettes and symbols belong to an action, not to its label color.
func keyShell(p *Canvas, theme string, k keyKind, r pickerRect, c uintptr) {
	x, y, w, h := r.X, r.Y, r.W, r.H
	if w < 3 || h < 3 {
		return
	}
	d := min(max(2, h/5), w/4)
	if theme == "neon" || theme == "mecha" {
		d = min(d+2, w/4)
	}
	if theme == "pixel" {
		d = max(2, min(d/2, w/4))
	}
	if theme == "linen" {
		d = min(d, 4)
	}
	poly := func(q ...int) {
		var points [16]POINT
		for i := 0; i < len(q)/2; i++ {
			points[i] = POINT{int32(x + q[i*2]), int32(y + q[i*2+1])}
		}
		p.comicPoly(points[:len(q)/2], c)
	}
	right, bot := w-1, h-1
	switch k {
	case keySelect, keySave:
		// Stack of cards, top tab and a folded bottom corner.
		poly(0, d, right/3, d, right/3+d, 0, right-d, 0, right, d, right, bot-d, right-d, bot, 0, bot)
	case keyClear, keyMinimize, keyBroom, keyFontDown:
		// Eraser: reverse the diagonal and remove the left corner.
		poly(d, 0, right, 0, right, bot-d, right-d, bot, 0, bot, 0, d)
	case keyLaunch, keyPlay:
		// Forward arrow. Secondary effects remain within its outline.
		poly(0, 0, right-d-1, 0, right, bot/2, right-d-1, bot, 0, bot, 1, bot/2)
	case keyTheme:
		// Swatch tag with the angled top-left and squared label end.
		poly(d, 0, right, 0, right, bot, 0, bot, 0, d)
	case keyMimi, keyMimiHide:
		if theme == "pixel" || theme == "print" {
			poly(d, 0, right-d, 0, right-d, d, right, d, right, bot-d, right-d, bot-d, right-d, bot, d, bot, d, bot-d, 0, bot-d, 0, d, d, d)
		} else {
			p.rounded(x, y, w, h, h/2, c)
		}
	case keyClose, keyExit, keySettings, keyTarget, keyLayer:
		poly(d, 0, right-d, 0, right, d, right, bot-d, right-d, bot, d, bot, 0, bot-d, 0, d)
	case keyReset:
		// Two offset tabs.
		poly(0, d, d, 0, right-d, 0, right-d, d, right, d, right, bot, 0, bot)
	case key75, key100, key125, key150:
		if k == key75 {
			p.rounded(x+1, y, w-1, h, min(5, h/3), c)
			return
		}
		if k == key100 {
			p.fill(x, y, w, h, c)
			return
		}
		if k == key125 {
			poly(0, 0, right-d, 0, right, d, right, bot, 0, bot)
			return
		}
		poly(0, 0, right-d, 0, right, d, right, bot-d, right-d, bot, 0, bot)
	case keyMarket, keyIndex, keyReport, keyDate, keyFlag:
		poly(0, 0, right, 0, right, bot-d, right-d, bot, 0, bot)
	case keyWork:
		poly(0, d, d, d, d, 0, right/2, 0, right/2+d, d, right, d, right, bot, 0, bot)
	case keyGame:
		poly(d, 0, right-d, 0, right, d, right, bot-d, right-d, bot, d, bot, 0, bot-d, 0, d)
	case keyMinimal, keyPause, keySearch, keySound, keyQuiet:
		p.rounded(x, y, w, h, max(2, min(6, h/3)), c)
	case keyPrev:
		poly(0, bot/2, d, 0, right, 0, right, bot, d, bot)
	case keyNext, keyExpand:
		poly(0, 0, right-d, 0, right, bot/2, right-d, bot, 0, bot)
	case keyAdd, keyFontUp, keyLink:
		p.rounded(x, y, w, h, min(8, h/2), c)
	default:
		studioBox(p, theme, r, c)
	}
}

func studioKeyAccent(k keyKind) uintptr {
	switch k {
	case keySelect, keyLaunch, keyGame, keyPlay, keyAdd:
		return comicMint
	case keyClear, keyMimi, keyMimiHide, keyClose, keyExit, keyPause:
		return comicPink
	case keyTheme, keyMarket, keySave, keyDate, keySound, keyReport:
		return comicGold
	case keyReset, keyMinimal, keyIndex, keyQuiet, keyLayer:
		return comicPaper
	default:
		return comicTrim
	}
}

func drawStudioKeyGlyph(p *Canvas, k keyKind, x, y, z int, c uintptr) {
	if z < 7 {
		return
	}
	coord := func(v int) int { return (v*z + 5) / 10 }
	line := func(a, b, d, e int) { p.line(x+coord(a), y+coord(b), x+coord(d), y+coord(e), c, max(1, z/9)) }
	fill := func(a, b, d, e int) {
		p.fill(x+coord(a), y+coord(b), max(1, coord(d)-coord(a)), max(1, coord(e)-coord(b)), c)
	}
	switch k {
	case keySelect:
		fill(0, 0, 4, 4)
		fill(6, 0, 10, 4)
		fill(0, 6, 4, 10)
		fill(6, 6, 10, 10)
	case keyClear:
		line(0, 6, 5, 1)
		line(5, 1, 10, 5)
		line(10, 5, 7, 9)
		line(7, 9, 3, 9)
		line(3, 9, 0, 6)
		line(3, 4, 7, 7)
	case keyLaunch, keyPlay:
		p.comicPoly([]POINT{{int32(x + coord(2)), int32(y + coord(0))}, {int32(x + coord(9)), int32(y + coord(5))}, {int32(x + coord(2)), int32(y + coord(10))}}, c)
	case keyTheme:
		line(6, 0, 10, 4)
		line(10, 4, 6, 8)
		line(6, 8, 2, 4)
		line(2, 4, 6, 0)
		line(0, 7, 3, 10)
		line(3, 10, 6, 10)
	case keyMimi, keyMimiHide:
		line(0, 8, 0, 1)
		line(0, 1, 3, 4)
		line(3, 4, 7, 4)
		line(7, 4, 10, 1)
		line(10, 1, 10, 8)
		line(10, 8, 8, 10)
		line(8, 10, 2, 10)
		line(2, 10, 0, 8)
		if k == keyMimi {
			fill(2, 6, 4, 8)
			fill(6, 6, 8, 8)
		} else {
			line(2, 7, 4, 7)
			line(6, 7, 8, 7)
		}
	case keyClose:
		line(1, 1, 9, 9)
		line(1, 9, 9, 1)
	case keyExit:
		line(1, 0, 6, 0)
		line(1, 0, 1, 10)
		line(1, 10, 6, 10)
		line(4, 5, 10, 5)
		line(7, 2, 10, 5)
		line(10, 5, 7, 8)
	case keyReset:
		line(1, 4, 1, 1)
		line(1, 4, 4, 4)
		line(1, 4, 5, 1)
		line(5, 1, 9, 3)
		line(9, 3, 9, 8)
		line(9, 8, 5, 10)
		line(5, 10, 2, 8)
	case keyMarket:
		line(0, 10, 0, 1)
		line(0, 10, 10, 10)
		line(2, 8, 5, 4)
		line(5, 4, 7, 6)
		line(7, 6, 10, 1)
	case keyWork:
		line(1, 3, 9, 3)
		line(3, 3, 3, 0)
		line(3, 0, 7, 0)
		line(7, 0, 7, 3)
		line(1, 3, 1, 10)
		line(1, 10, 9, 10)
		line(9, 10, 9, 3)
		line(2, 6, 8, 6)
	case keyGame:
		line(0, 3, 10, 3)
		line(0, 3, 0, 9)
		line(10, 3, 10, 9)
		line(0, 9, 3, 7)
		line(10, 9, 7, 7)
		line(3, 7, 7, 7)
		line(1, 5, 4, 5)
		fill(7, 4, 9, 6)
	case keyMinimal:
		line(1, 7, 9, 7)
		line(3, 4, 7, 4)
		fill(4, 1, 6, 3)
	case keyAdd:
		line(0, 5, 10, 5)
		line(5, 0, 5, 10)
	case keySave:
		line(0, 5, 4, 9)
		line(4, 9, 10, 1)
	case keyPause:
		fill(2, 1, 4, 9)
		fill(6, 1, 8, 9)
	case keyExpand:
		line(1, 1, 4, 1)
		line(1, 1, 1, 4)
		line(9, 9, 9, 6)
		line(9, 9, 6, 9)
		line(1, 1, 4, 4)
		line(9, 9, 6, 6)
	case keySearch:
		line(1, 1, 6, 1)
		line(1, 1, 1, 6)
		line(1, 6, 6, 6)
		line(6, 6, 6, 1)
		line(6, 6, 10, 10)
	case keyPrev:
		line(7, 0, 2, 5)
		line(2, 5, 7, 10)
	case keyNext:
		line(3, 0, 8, 5)
		line(8, 5, 3, 10)
	case keyMinimize:
		line(1, 7, 9, 7)
	case keyDate:
		line(1, 2, 9, 2)
		line(1, 2, 1, 10)
		line(1, 10, 9, 10)
		line(9, 10, 9, 2)
		line(1, 5, 9, 5)
		line(3, 0, 3, 3)
		line(7, 0, 7, 3)
	case keyIndex:
		fill(1, 6, 3, 10)
		fill(4, 4, 6, 10)
		fill(7, 1, 9, 10)
	case keyFontDown, keyFontUp:
		line(0, 9, 3, 1)
		line(3, 1, 6, 9)
		line(1, 6, 5, 6)
		line(7, 6, 10, 6)
		if k == keyFontUp {
			line(8, 4, 8, 8)
		}
	case keySound:
		line(0, 4, 3, 4)
		line(0, 4, 0, 7)
		line(0, 7, 3, 7)
		line(3, 4, 6, 1)
		line(3, 7, 6, 10)
		line(6, 1, 6, 10)
		line(8, 3, 10, 5)
		line(10, 5, 8, 8)
	case keyReport:
		line(1, 0, 8, 0)
		line(1, 0, 1, 10)
		line(1, 10, 8, 10)
		line(8, 0, 8, 10)
		line(3, 3, 6, 3)
		line(3, 6, 6, 6)
	case keyTarget:
		line(1, 3, 1, 1)
		line(1, 1, 3, 1)
		line(7, 1, 9, 1)
		line(9, 1, 9, 3)
		line(1, 7, 1, 9)
		line(1, 9, 3, 9)
		line(7, 9, 9, 9)
		line(9, 9, 9, 7)
		fill(4, 4, 6, 6)
	case keyBroom:
		line(9, 0, 4, 5)
		line(2, 4, 7, 7)
		line(2, 4, 0, 8)
		line(0, 8, 4, 10)
		line(4, 10, 7, 7)
		line(3, 6, 2, 8)
	case keyQuiet:
		line(5, 0, 1, 3)
		line(1, 3, 1, 7)
		line(1, 7, 5, 10)
		line(5, 10, 9, 8)
		line(5, 0, 4, 4)
		line(4, 4, 6, 7)
		line(6, 7, 9, 8)
	case keyFlag:
		line(1, 0, 1, 10)
		line(1, 1, 9, 1)
		line(9, 1, 7, 4)
		line(7, 4, 9, 6)
		line(9, 6, 1, 6)
	case keyLink:
		line(0, 6, 4, 2)
		line(4, 2, 6, 4)
		line(6, 4, 2, 8)
		line(4, 6, 8, 2)
		line(8, 2, 10, 4)
		line(10, 4, 6, 8)
	case keyLayer:
		line(0, 3, 5, 0)
		line(5, 0, 10, 3)
		line(10, 3, 5, 6)
		line(5, 6, 0, 3)
		line(0, 6, 5, 9)
		line(5, 9, 10, 6)
	case keySettings:
		line(0, 2, 10, 2)
		line(0, 5, 10, 5)
		line(0, 8, 10, 8)
		fill(2, 1, 4, 4)
		fill(6, 4, 8, 7)
	}
}

// Marks placed inside the stable margins. The 75/100/125/150 family shows
// genuinely different engraved steps instead of relying on its number alone.
func drawKeyDetail(p *Canvas, k keyKind, cap pickerRect, accent uintptr) {
	if cap.W < 19 || cap.H < 12 {
		return
	}
	x, y, w, h := cap.X, cap.Y, cap.W, cap.H
	if n := k.scale(); n > 0 {
		for i := 0; i < n; i++ {
			p.fill(x+5+i*4, y+h-3, 3, 1+i/2, accent)
		}
		return
	}
	switch k {
	case keySelect:
		p.line(x+5, y+h-3, x+min(16, w/3), y+h-3, accent, 1)
	case keyClear:
		for i := 0; i < 3; i++ {
			p.line(x+w-7-i*4, y+2, x+w-5-i*4, y+4, accent, 1)
		}
	case keyLaunch, keyPlay:
		if w > 45 {
			for i := 0; i < 2; i++ {
				a := x + w - 15 + i*4
				p.line(a, y+h/2-3, a+3, y+h/2, accent, 1)
				p.line(a+3, y+h/2, a, y+h/2+3, accent, 1)
			}
		}
	case keyTheme:
		for i, c := range [...]uintptr{comicPink, comicMint, comicGold} {
			p.fill(x+8+i*6, y+h-4, 5, 2, c)
		}
	case keyExit:
		for i := 0; i < 4; i++ {
			a := x + w - 8 - i*4
			p.line(a-2, y+h-3, a, y+h-5, accent, 1)
		}
	case keyReset:
		p.line(x+5, y+h-3, x+10, y+h-3, accent, 1)
		p.line(x+12, y+h-3, x+18, y+h-3, accent, 1)
	case keyMimi, keyMimiHide:
		p.circle(x+w-10, y+h/2, max(1, min(2, h/8)), accent)
	}
}

// An action-specific upper track, layered over the theme's lower track.
// Distinct silhouettes and motion remain recognizable without relying on hue.
func keyActionTrack(k keyKind, w, h int, u, t float64, pixel func(int, int, int, int)) bool {
	if w < 9 || h < 2 {
		return false
	}
	pos := int(u * float64(max(1, w-6)))
	roll := int(t * float64(w))
	switch k {
	case keySelect:
		x := max(0, (w-15)/2)
		for i := 0; i < 4; i++ {
			if i <= int(u*4) {
				pixel(x+4*i, 0, 3, min(3, h))
			}
		}
	case keyClear:
		x := w - 4 - pos
		for i := 0; i < 3; i++ {
			pixel(x+i*2, min(h-1, i), 3, 1)
		}
	case keyLaunch, keyPlay:
		for i := 0; i < 3; i++ {
			x := (roll + i*6) % w
			pixel(x, 0, 2, 1)
			pixel(x+1, 1, 2, 1)
			pixel(x, h-1, 2, 1)
		}
	case keyTheme:
		for i := 0; i < 3; i++ {
			x := (roll + i*w/3) % w
			pixel(x, 0, 3, h)
			pixel(x+3, h-1, 2, 1)
		}
	case keyMimi, keyMimiHide:
		p := 0
		if t > .72 {
			p = 1
		}
		x := max(0, w/2-6)
		for _, j := range []int{0, 8} {
			pixel(x+j, p, 3, max(1, h-p-1))
		}
	case keyReset:
		x := int(t * float64(w/3))
		pixel(x, h-1, 5, 1)
		pixel(x+6, h-1, 2, 1)
		pixel(x+8, 0, 2, 1)
	case keyClose, keyExit:
		x := min(w-4, 1+int(u*4))
		pixel(x, 0, 2, 1)
		pixel(x+1, 1, 2, 1)
		pixel(x+2, h-1, 2, 1)
	case keyMarket:
		for i := 0; i < 3; i++ {
			x := w - 12 + 4*i
			d := 1 + int(u*float64(h-1))
			pixel(x, h-d, 2, d)
		}
	case keyWork:
		x := w - 7 - pos
		pixel(x, 0, 6, 1)
		pixel(x+3, h-1, 5, 1)
	case keyGame:
		x := max(0, w/2-7)
		pixel(x, 1, 3, 1)
		pixel(x+1, 0, 1, h)
		pixel(x+8+int(u*3), 1, 2, 2)
	case keyMinimal:
		n := max(2, int(u*float64(w/4)))
		pixel((w-n)/2, h-1, n, 1)
	default:
		if n := k.scale(); n > 0 {
			for i := 0; i < n; i++ {
				if i <= int(u*float64(n)) {
					pixel(2+i*4, h-1-min(i, h-1), 3, 1+min(i, h-1))
				}
			}
			return true
		}
		return false
	}
	return true
}
