//go:build windows

package main

func extraThemeShape(p *Canvas, r pickerRect, key string, c uintptr) {
	x, y, w, h := r.X, r.Y, r.W, r.H
	if w < 3 || h < 3 {
		return
	}
	d := min(w/5, h/3)
	if d < 2 {
		p.fill(x, y, w, h, c)
		return
	}
	switch key {
	case "prism":
		p.rounded(x, y, w, h, min(5, h/3), c)
	case "tea":
		p.rounded(x, y, w, h, min(h/2, 22), c)
		p.fill(x+d, y, w-2*d, h/3, c)
		p.fill(x+d, y+h-h/3, w-2*d, h/3, c)
	case "ticket":
		n := min(d, 5)
		p.fill(x, y, w, h/2-n, c)
		p.fill(x+n, y+h/2-n, w-2*n, n*2, c)
		p.fill(x, y+h/2+n, w, h-h/2-n, c)
	}
}

func paintExtraBackdrop(p *Canvas, key string, c uintptr) {
	switch key {
	case "facets":
		for x := -p.H; x < p.W+p.H; x += 95 {
			p.line(x, 0, x+p.H, p.H, c, 1)
			p.line(x, 0, x-p.H, p.H, c, 1)
		}
	case "tatami":
		for y := 0; y < p.H; y += 34 {
			p.line(0, y, p.W, y, c, 1)
			for x := 21 + y/34%2*27; x < p.W; x += 54 {
				p.line(x, y, x, min(p.H, y+33), c, 1)
			}
		}
	case "marquee":
		for y := 13; y < p.H; y += 33 {
			for x := 13; x < p.W; x += 43 {
				p.fill(x, y, 13, 8, c)
				p.fill(x+2, y+2, 9, 4, backdrop)
			}
		}
	}
}

func extraThemeTrim(key string, w, h int, u, t float64, bit func(int, int, int, int)) {
	if w < 4 || h < 1 {
		return
	}
	switch key {
	case "prism":
		m := int(t * float64(w))
		for i := 0; i < 3; i++ {
			at := (m + i*w/3) % w
			bit(at, 0, min(3, 1+i), 1)
			bit(at-2, h-1, 7-i*2, 1)
		}
	case "tea":
		for i := 0; i < 3; i++ {
			x := w/2 + (i-1)*min(9, w/4)
			n := max(1, int(u*float64(h)))
			bit(x+i%2, h-n, 1, n)
			bit(x-1, h-n, 3, 1)
		}
	case "ticket":
		for i := 0; i < min(7, w/4); i++ {
			segment := min(7, w/4)
			x := i * w / segment
			height := 1
			if int(t*float64(segment)) == i {
				height = h
			}
			bit(x, h-height, 2, height)
		}
	}
}

// Keep feedback in its own narrow lane, over the theme gesture but away
// from the text. Each action can keep a recognizable motion in every theme.
func drawActionFeedback(p *Canvas, r pickerRect, kind keyKind, label string, face, accent uintptr, v studioInput) {
	lane := pickerRect{r.X + min(8, r.W/5), r.Y + 2, r.W - 2*min(8, r.W/5), min(4, r.H/5)}
	if lane.W < 6 || lane.H < 2 {
		return
	}
	t, u := .16, 1.0
	if v.release >= 0 {
		t = v.release
		u = 1 - t
	}
	c := mixComic(face, accent, int(235*u))
	paint := func(x, y, w, h int) {
		q := intersectComicRect(pickerRect{lane.X + x, lane.Y + y, w, h}, lane)
		p.fill(q.X, q.Y, q.W, q.H, c)
	}
	if keyActionTrack(kind, lane.W, lane.H, studioEase(t), t, paint) {
		return
	}
	switch kind {
	case keyPrev, keyNext:
		x := int(t * float64(lane.W-3))
		if kind == keyPrev {
			x = lane.W - 3 - x
		}
		paint(x, 0, 3, 2)
		paint(x-3, 1, 2, 1)
	case keyPause, keyQuiet:
		x := int(t * float64(lane.W/4))
		paint(lane.W/2-3-x, 0, 2, lane.H)
		paint(lane.W/2+2+x, 0, 2, lane.H)
	case keyAdd, keyFontUp, keyExpand:
		w := 2 + int(t*float64(lane.W-2))
		paint((lane.W-w)/2, 0, w, 1)
		paint(lane.W/2, 0, 2, lane.H)
	default:
		seed := studioButtonSeed(label, r.X, r.Y)
		at := int(studioEase(t) * float64(lane.W-3))
		if seed&1 != 0 {
			at = lane.W - 3 - at
		}
		paint(at, int((seed>>1)%2)%(lane.H-1), 3, 2)
	}
}

func drawStudioSwatch(p *Canvas, r pickerRect, hex string, active bool) {
	v := p.comicInput(r)
	col := colorhex(hex)
	halo := mixComic(cardAlt, col, 120)
	if active || v.hot {
		halo = mixComic(col, comicPaper, 150)
	}
	if v.down {
		halo = comicPaper
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	k := max(2, min(6, min(r.W, r.H)/2-1))
	if v.down {
		k = max(1, k-1)
	}
	shell := pickerRect{cx - k, cy - k, 2*k + 1, 2*k + 1}
	studioShape(p, shell.X, shell.Y, shell.W, shell.H, 2, halo)
	if k >= 2 {
		studioShape(p, shell.X+1, shell.Y+1, shell.W-2, shell.H-2, 2, col)
	}
	if v.release >= 0 {
		n := int(v.release * float64(max(1, r.W-2)))
		p.fill(r.X+n, r.Y+r.H-2, 2, 2, mixComic(cardAlt, col, int(255*(1-v.release))))
	}
	p.trackStudioLane(r, hex, col, v, active)
}
