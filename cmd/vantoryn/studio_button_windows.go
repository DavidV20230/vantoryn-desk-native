//go:build windows

package main

import (
	"math"
	"unsafe"
)

func studioBox(p *Canvas, key string, r pickerRect, c uintptr) {
	if r.W < 2 || r.H < 2 {
		return
	}
	x, y, w, h := r.X, r.Y, r.W, r.H
	switch key {
	case "sakura":
		p.rounded(x, y, w, h, min(9, h/2), c)
	case "print":
		p.fill(x, y, w, h, c)
	case "mecha":
		p.comicCut(x, y, w, h, min(11, h/3+2), c)
	case "neon":
		p.comicCut(x, y, w, h, min(10, h/3), c)
	default:
		studioShape(p, x, y, w, h, 6, c)
	}
}

func drawStudioButton(p *Canvas, r pickerRect, label string, active bool, size int, v studioInput) {
	drawStudioButtonPose(p, r, label, active, size, v, false)
}

func studioButtonStateCap(key string, r pickerRect, v studioInput, fixed bool) pickerRect {
	if fixed {
		return studioCap(key, r, false, false, -1)
	}
	return studioCap(key, r, v.hot, v.down, v.release)
}

func drawStudioButtonPose(p *Canvas, r pickerRect, label string, active bool, size int, v studioInput, fixed bool) {
	drawStudioButtonStyled(p, r, label, active, size, v, fixed, false)
}

func drawStudioButtonStyled(p *Canvas, r pickerRect, label string, active bool, size int, v studioInput, fixed, complete bool) {
	key := studioStyle
	kind := toolKeyKind(p.tool.mark, label)
	accent := studioKeyAccent(kind)
	if p.tool.mark != toolNone {
		accent = mixComic(accent, toolAccent(p.tool), 48)
	}
	face, edge, fg := comicBlue, comicTrim, comicPaper
	if active {
		face, edge, fg = comicGold, comicPaper, comicInk
	}
	if kind == keyExit {
		face, edge, fg = dRGB(84, 34, 61), comicPink, comicPaper
	}
	if !active && kind != keyPlain && kind != keyExit {
		mix := 34
		switch kind {
		case keyClear, keyReset, keyMinimal, keyClose, keyMinimize:
			face = mixComic(comicBase, comicBlue, 80)
		case keyLaunch, keyMimi, keyTheme, keySelect, keyWork, keyMarket, keyGame:
			mix = 55
		}
		face = mixComic(face, accent, mix)
		edge = mixComic(comicTrim, accent, 130)
	}
	if v.hot {
		if active {
			face = mixComic(face, comicPaper, 72)
		} else {
			face = mixComic(face, comicBlueHi, 190)
		}
		edge = accent
	}
	if v.down {
		if active {
			face = mixComic(face, comicInk, 26)
		} else {
			face = mixComic(face, comicInk, 58)
		}
	}
	x, y, w, h := r.X, r.Y, r.W, r.H
	cap := studioButtonStateCap(key, r, v, fixed)
	upper, lower, center := studioButtonRails(cap, kind)
	depth := min(4, max(1, h/7))
	if key == "linen" {
		depth = 1
	}
	shadow := pickerRect{x + min(4, depth), y + depth, w - depth - 1, h - depth - 1}
	keyShell(p, key, kind, shadow, comicInk)
	keyShell(p, key, kind, cap, edge)
	borderWidth := 1
	if key == "manga" || key == "pixel" || key == "mecha" {
		borderWidth = 2
	}
	in := pickerRect{cap.X + borderWidth, cap.Y + borderWidth, cap.W - 2*borderWidth, cap.H - 2*borderWidth}
	keyShell(p, key, kind, in, face)
	if h >= 19 && w >= 29 {
		drawStudioButtonMaterial(p, in, key, face, edge, v.down)
	}
	detail := accent
	if active {
		detail = mixComic(comicInk, accent, 115)
	}
	if kind != keyLaunch && kind != keyPlay && kind != keyMimi && kind != keyMimiHide || cap.W >= 72 {
		drawKeyDetail(p, kind, cap, detail)
	}
	if p.tool.mark != toolNone && kind != keyClose && cap.W >= 48 && cap.H >= 21 {
		drawToolPattern(p, p.tool.mark, pickerRect{cap.X + cap.W - min(26, cap.W/3) - 8, cap.Y + 2, min(26, cap.W/3), 3}, mixComic(face, detail, 113), true)
	}
	if v.hot || v.down || v.release >= 0 {
		drawStudioButtonHit(p, r, upper, lower, kind, label, face, detail, v)
	}
	p.trackStudioButtonLanes(r, upper, lower, label, face, v, active)
	pad := 5
	if cap.W < 56 {
		pad = 3
		if len([]rune(label)) > 1 {
			size = min(size, 11)
		}
	}
	fontSize := max(8, min(size, max(8, center.H)))
	displayLabel := uiText(label)
	if kind.glyphOnly(label) {
		z := min(13, min(cap.W, cap.H)-8)
		if z >= 7 {
			drawStudioKeyGlyph(p, kind, cap.X+(cap.W-z)/2, cap.Y+(cap.H-z)/2, z, fg)
			return
		}
	}
	left, right := cap.X+pad, cap.X+cap.W-pad
	if cap.W >= 72 {
		switch kind {
		case keyLaunch, keyPlay:
			right -= 12
		case keyMimi, keyMimiHide:
			right -= 9
		}
	}
	if kind != keyPlain && kind.scale() == 0 && cap.H >= 17 {
		z := min(13, max(8, cap.H/2-1))
		x := left + 3
		if kind >= keyMarket && kind <= keyMinimal && cap.W >= 59 {
			// Give the four quick modes recognizable icons even in a
			// two-column rail. Narrow layouts prioritize the full label.
			z, x, fontSize = 8, left+1, min(fontSize, 11)
		}
		if nativeLabelFits(p.HDC, displayLabel, pickerRect{W: right - x - z - 4, H: center.H}, fontSize, true) {
			g := accent
			if active {
				g = fg
			}
			drawStudioKeyGlyph(p, kind, x, cap.Y+(cap.H-z)/2, z, g)
			left = x + z + 4
		}
	}
	box := pickerRect{left, center.Y, max(0, right-left), center.H}
	if complete {
		drawPickerCompleteLabel(p, displayLabel, box, fontSize, 8, fg, true, true, DT_CENTER)
		return
	}
	p.fitLabel(displayLabel, box, fontSize, 8, fg, true, DT_CENTER)
}

// This is the cap material, not another large texture under the label.
// The existing action silhouettes are retained, with distinct theme depth.
func drawStudioButtonMaterial(p *Canvas, inner pickerRect, theme string, face, edge uintptr, down bool) {
	x, y, w, h := inner.X+4, inner.Y+1, inner.W-8, inner.H-2
	if w < 13 || h < 5 {
		return
	}
	lip, rim := mixComic(face, comicInk, 104), mixComic(face, edge, 132)
	gloss := mixComic(face, comicPaper, 100)
	b := y + h - 1
	depth := 2
	if down {
		depth = 1
	}
	switch theme {
	case "manga":
		p.rounded(x+w/6, y, w*2/3, 2, 1, gloss)
		p.fill(x+w/5, b, w*3/5, depth, lip)
		p.fill(x+w/4, b-1, 2, 1, rim)
		p.fill(x+w*3/4, b-1, 2, 1, rim)
	case "neon", "arcade":
		n := 7
		if theme == "arcade" {
			n = 5
		}
		for i := 0; i < n; i++ {
			a := x + w*i/n
			p.fill(a, y, max(1, w/n-3), 1, rim)
			p.fill(a, b-depth+1, max(1, w/n-1), depth, lip)
		}
		if theme == "arcade" && w >= 26 {
			p.fill(x, y, 2, 3, rim)
			p.fill(x+w-2, y, 2, 3, rim)
		}
	case "linen":
		q := w / 5
		p.fill(x+q, b, w-2*q, 1, rim)
	case "mochi", "sakura":
		q := w / 6
		p.rounded(x+q, y, w-2*q, 2, 1, gloss)
		p.rounded(x+q, b-depth+1, w-2*q, depth, 1, lip)
	case "prism":
		p.line(x+w/9, y+1, x+w*2/3, y, gloss, 1)
		p.line(x+w/3, b, x+w-1, b-1, rim, 1)
	case "tea":
		p.fill(x+w/4, y, w/2, 1, rim)
		p.fill(x+w/3, b, w/3, 1, lip)
	case "ticket":
		n := min(11, w/5)
		for i := 0; i < n; i++ {
			a := x + w*i/n
			p.fill(a, y, 2, 1, rim)
			p.fill(a, b, 2, 1, lip)
		}
	case "pixel":
		n := w / 8
		p.fill(x, y, w-n, 1, gloss)
		p.fill(x+n, b, w-n, depth, lip)
		p.fill(x, y+1, n, 1, gloss)
		p.fill(x+w-n, b-1, n, 1, rim)
	case "ink":
		p.fill(x, y, w, 1, rim)
		p.fill(x, b-depth+1, w/3, depth, lip)
		p.fill(x+w*2/3, b-depth+1, w/3, depth, lip)
	case "mecha":
		for _, p0 := range [...]int{x, x + w - 12} {
			p.fill(p0, y, 12, 2, rim)
			p.fill(p0, b-depth+1, 12, depth, lip)
		}
	case "print":
		for i := 0; i < min(12, w/4); i++ {
			a := x + 2 + i*(w-4)/min(12, w/4)
			p.fill(a, b-i%2, 2, 1, rim)
		}
	case "tankobon":
		for i := 0; i < 3; i++ {
			p.fill(x, y+i, min(w, w/3+i*3), 1, lip)
		}
	case "pageflip":
		q := w / 5
		p.fill(x, y, w-q, 1, gloss)
		p.fill(x+w-q, y+1, q, 1, rim)
		p.fill(x+w/2, b-depth+1, w/2, depth, lip)
	case "ending":
		q := w / 4
		p.fill(x, y, q, 1, gloss)
		p.fill(x+w-q, y, q, 1, gloss)
		p.fill(x+q, b-depth+1, w-2*q, depth, lip)
	}
}

// Use one brush per rail, independent of how many fragments it contains.
func paintStudioTrack(dc uintptr, r pickerRect, color uintptr, render func(studioTrackSink)) {
	if r.W < 2 || r.H < 1 {
		return
	}
	brush, _, _ := pCreateSolidBrush.Call(color)
	if brush == 0 {
		return
	}
	defer pDeleteObject.Call(brush)
	render(func(x, y, w, h int) {
		q := intersectComicRect(pickerRect{r.X + x, r.Y + y, w, h}, r)
		if q.W > 0 && q.H > 0 {
			rect := studioRECT(q)
			pFillRect.Call(dc, uintptr(unsafe.Pointer(&rect)), brush)
		}
	})
}
func drawStudioButtonHit(p *Canvas, r, upper, lower pickerRect, kind keyKind, label string, face, accent uintptr, v studioInput) {
	phase, opacity := .25+studioEase(v.enter)*.3, 120
	if v.down {
		phase, opacity = .49, 230
	}
	if v.release >= 0 {
		phase = v.release
		opacity = int(235 * (1 - studioEase(v.release)))
	}
	themeInk := mixComic(accent, comicMint, 135)
	if accent != comicInk && luminanceStudioFace(face) > 154 {
		themeInk = mixComic(accent, comicInk, 128)
	} else {
		themeInk = mixComic(themeInk, comicPaper, 84)
	}
	paintStudioTrack(p.HDC, lower, mixComic(face, themeInk, opacity), func(put studioTrackSink) {
		studioThemeTrack(studioStyle, lower.W, lower.H, phase, 1, put)
	})
	paintStudioTrack(p.HDC, upper, mixComic(face, accent, max(1, opacity-22)), func(put studioTrackSink) {
		if kind == keyPlain && v.release < 0 && p.tool.mark != toolNone && toolIdleMotif(p.tool.mark, upper.W, upper.H, studioEase(phase), phase, put) {
			return
		}
		studioActionTrack(kind, upper.W, upper.H, phase, studioButtonSeed(label, r.X, r.Y), put)
	})
}

func luminanceStudioFace(c uintptr) int {
	return (int(c&255)*54 + int(c>>8&255)*183 + int(c>>16&255)*19) / 256
}

// Decorations are drawn behind text. Cards reuse just the edge gestures,
// never the moving cap, so their labels and icons remain still.
func drawStudioCue(p *Canvas, r pickerRect, v studioInput, face uintptr, active bool) {
	if r.W < 28 || r.H < 17 {
		return
	}
	x, y, w, h := r.X, r.Y, r.W, r.H
	l, rr := x+3, x+w-7
	top, bot := y+3, y+h-7
	cx, cy := x+w/2, y+h/2
	t := max(0, v.release)
	k := studioEase(v.enter)
	if v.down {
		k = 1
	}
	on := comicMint
	if active {
		on = mixComic(comicInk, comicMint, 118)
	}
	pulse := mixComic(face, comicPink, int(238*(1-t)))
	glint := mixComic(face, on, int(230*(1-t)))
	if v.release < 0 {
		pulse, glint = comicPink, on
	}
	rng := max(4, w-16)
	sweep := func(yy, at, n int, col uintptr) {
		a, b := max(l, min(rr, at)), max(l, min(rr, at+n))
		if b > a {
			p.fill(a, yy, b-a, 2, col)
		}
	}
	bar := func(yy, length int, col uintptr) {
		if length > 0 {
			p.fill(cx-length/2, yy, length, 2, col)
		}
	}
	out := v.release >= 0
	switch studioStyle {
	case "prism", "tea", "ticket":
		at := k
		q := k
		if out {
			at = t
			q = 1 - t
		}
		if v.down {
			at = .5
			q = 1
		}
		paint := func(bx, by, bw, bh int) {
			z := intersectComicRect(pickerRect{l + bx, bot - 1 + by, bw, bh}, pickerRect{l, bot - 1, rng, 4})
			p.fill(z.X, z.Y, z.W, z.H, glint)
		}
		extraThemeTrim(studioStyle, rng, 4, q, at, paint)
	case "tankobon":
		n := min(10, max(1, int(8*k)))
		if out {
			n = int(10 * (1 - t))
		}
		for i := 0; i < n; i++ {
			xx := l + min(rng-6, i*4)
			p.line(xx, bot, xx+5, bot-4, glint, 1)
		}
	case "manga":
		at := .35 + k*.16
		if out {
			at = t
		}
		radius := min(w/3, max(6, w/5))
		theta := 2 * math.Pi * at
		for i, col := range [...]uintptr{pulse, glint} {
			a := theta + float64(i)*math.Pi
			sx := cx + int(float64(radius)*math.Cos(a))
			sy := bot - 2 + int(2*math.Sin(a))
			p.fill(sx-2, sy, 5, 1, col)
			p.fill(sx, sy-2, 1, 5, col)
		}
		p.fill(cx-4, bot-2, 9, 1, glint)
	case "neon":
		n := max(5, int(float64(rng)*k))
		if v.down {
			n = rng
		}
		if out {
			at := l - 9 + int(float64(rng+14)*t)
			sweep(top, at, 15, glint)
			sweep(bot, rr-(at-l), 14, pulse)
		} else {
			sweep(top, l, n, glint)
			sweep(bot, rr-n, n, pulse)
			p.fill(l, bot-2, 2, 4, glint)
			p.fill(rr-1, top, 2, 4, pulse)
		}
	case "linen":
		n := max(3, int(float64(rng/3)*k))
		if v.down {
			n = rng / 2
		}
		if out {
			n = int(float64(rng) * studioEase(min(1, t*3)) * (1 - t*.72))
		}
		bar(y+h-5, n, glint)
	case "mochi":
		if out {
			for i := 0; i < 4; i++ {
				dx := max(0, min(13, int(t*15)+i*2))
				dy := max(1, int(5*t))
				for _, side := range []int{-1, 1} {
					center := cx + side*(w/4+dx-i*3)
					center = max(l+2, min(rr-2, center))
					yy := top + dy + (i%2)*3
					if side < 0 {
						yy = bot - dy - (i%2)*2
					}
					p.circle(center, yy, max(1, 3-i/2-int(t*2)), []uintptr{pulse, glint}[i%2])
				}
			}
		} else {
			rad := 1 + int(k*2)
			yy := top + 3
			if v.down {
				yy = bot - 2
			}
			p.circle(l+4, yy, rad, pulse)
			p.circle(rr-3, yy, rad, glint)
		}
	case "pixel":
		step := max(3, min(5, h/6))
		n := int(k*4) + 1
		if out {
			n = min(5, int(t*7)+1)
		}
		for i := 0; i < n; i++ {
			xx := l + i*step
			if xx+step >= rr {
				break
			}
			yy := top
			if v.down || (out && int(t*9)%2 == 1) {
				yy = bot
			}
			p.fill(xx, yy, step-1, 2, glint)
			p.fill(rr-(xx-l)-3, top+((i+1)%2)*step, 2, 2, pulse)
		}
	case "sakura":
		count := 2
		if out {
			count = 5
		}
		for i := 0; i < count; i++ {
			pos := float64(i) * .124
			dx := int(float64(rng) * math.Mod(pos+t*.85+(1-k)*.12, .92))
			yy := top + 3 + int(math.Sin((t+pos)*7)*3)
			xx := min(rr-2, l+2+dx)
			if v.down {
				yy = bot - 2
			}
			p.comicPoly([]POINT{{int32(xx - 2), int32(yy)}, {int32(xx + 1), int32(yy - 2)}, {int32(xx + 4), int32(yy)}, {int32(xx + 1), int32(yy + 3)}}, pulse)
		}
	case "mecha":
		vv := k
		if v.down {
			vv = 1
		}
		if out {
			vv = max(0, 1-t)
		}
		j := int(11 * vv)
		for _, side := range []int{-1, 1} {
			xx := cx + side*(max(8, w/2-6)-min(w/5, j))
			p.line(xx, top, xx, bot, glint, 2)
			p.line(xx, top, xx-side*min(4, w/8), top, glint, 2)
			p.line(xx, bot, xx-side*min(4, w/8), bot, glint, 2)
		}
	case "print":
		n := max(1, int(float64(rng/4)*k))
		if out {
			n = max(2, int(float64(rng/4)*.3))
		}
		at := l
		if out {
			at += int(float64(rng-n*4) * t)
		}
		yy := bot
		if v.down {
			yy = top
		}
		for i := 0; i < n && at+i*4 < rr; i++ {
			p.fill(at+i*4, yy-i%2, 2, 2, pulse)
		}
	default: // 夜墨：兩側的掃光沿輪廓向外退散。
		s := 2 + int(7*k)
		if v.down {
			s = 9
			cy += 2
		}
		if out {
			s = 4 + int(11*t)
		}
		for _, xx := range []int{l, rr} {
			dir := 1
			if xx == rr {
				dir = -1
			}
			p.line(xx, cy, xx+dir*min(w/4, s), top, glint, 1)
			p.line(xx, cy, xx+dir*min(w/4, s), bot, pulse, 1)
		}
	}
}
func intBool(v bool) int {
	if v {
		return 1
	}
	return 0
}
