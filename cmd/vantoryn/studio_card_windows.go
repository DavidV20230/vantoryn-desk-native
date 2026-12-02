//go:build windows

package main

// Static linework is independent of the animated reaction tracks. Draw each
// outline once at full contrast; darker interior marks never run over text.
func drawStudioCard(p *Canvas, r pickerRect, face, edge uintptr, active, hot bool) {
	x, y, w, h := r.X, r.Y, r.W, r.H
	if w < 28 || h < 23 {
		comicPanel(p, x, y, w, h, face, edge)
		return
	}
	z := pickerRect{x, y, w - 2, h - 2}
	theme := studioStyle
	key := sceneFor(themeSceneKey(theme))
	accent := key.shades[3]
	if active {
		edge = mixComic(mixComic(cardAlt, accent, 155), edge, 63)
		face = mixComic(face, key.shades[1], 31)
	} else {
		edge = mixComic(face, accent, 138)
	}
	if hot {
		edge = mixComic(edge, comicPaper, 95)
	}
	inner := pickerRect{z.X + 2, z.Y + 2, z.W - 4, z.H - 4}
	if hot {
		cardSilhouette(p, z, theme, edge)
		cardSilhouette(p, inner, theme, face)
	} else {
		p.fill(z.X, z.Y, z.W, z.H, edge)
		p.fill(inner.X, inner.Y, inner.W, inner.H, face)
	}
	// A small motif inside the card margin distinguishes material without
	// stacking a second bright outline or changing the hit box.
	l, bot := x+7, y+h-10
	c := mixComic(face, accent, 167)
	switch theme {
	case "pageflip":
		p.line(l, bot, l+12, bot, c, 2)
		p.line(l+9, bot, l+12, bot-4, c, 1)
	case "ending":
		p.circle(l+4, bot-2, 3, c)
		p.line(l+9, bot, l+20, bot, c, 1)
	case "arcade":
		p.fill(l, bot-3, 5, 4, c)
		p.fill(l+7, bot, 5, 2, c)
	case "tankobon":
		for i := 0; i < 4; i++ {
			p.line(l+i*4, bot, l+3+i*4, bot-4, c, 1)
		}
	case "manga":
		p.circle(l+7, bot-2, 3, c)
		p.line(l+1, bot, l+13, bot-4, c, 1)
		p.fill(l+16, bot-4, 2, 2, c)
	case "neon":
		p.line(l, bot, l+9, bot, c, 2)
		p.line(l+9, bot, l+15, bot-5, c, 2)
		p.fill(l+15, bot-6, 4, 3, c)
	case "linen":
		p.fill(l, bot, 14, 2, c)
		p.fill(l+17, bot, 3, 2, c)
	case "mochi":
		p.circle(l+3, bot-1, 2, c)
		p.circle(l+10, bot-1, 3, c)
	case "prism":
		p.line(l, bot, l+6, bot-4, c, 2)
		p.line(l+6, bot-4, l+13, bot, c, 2)
	case "tea":
		p.line(l, bot-1, l+4, bot+1, c, 2)
		p.line(l+4, bot+1, l+9, bot+1, c, 2)
		p.line(l+9, bot+1, l+13, bot-1, c, 2)
	case "ticket":
		for i := 0; i < 3; i++ {
			p.fill(l+i*5, bot, 3, 3, c)
		}
	case "pixel":
		p.fill(l, bot, 4, 3, c)
		p.fill(l+4, bot-3, 4, 3, c)
		p.fill(l+8, bot-6, 4, 3, c)
	case "ink":
		p.fill(l, bot, 15, 2, c)
		p.circle(l+15, bot+1, 2, c)
	case "sakura":
		p.line(l, bot, l+9, bot-2, c, 2)
		p.circle(l+11, bot-4, 2, c)
	case "mecha":
		p.fill(l, bot-2, 13, 2, c)
		p.fill(l, bot-5, 2, 5, c)
		p.fill(l+11, bot-5, 2, 5, c)
	case "print":
		p.fill(l+3, bot-4, 2, 9, c)
		p.fill(l, bot, 8, 2, c)
	}
}

func cardSilhouette(p *Canvas, r pickerRect, key string, col uintptr) {
	x, y, w, h := r.X, r.Y, r.W, r.H
	if w < 20 || h < 19 {
		p.fill(x, y, w, h, col)
		return
	}
	k := min(10, min(w, h)/5)
	q := func(v ...int) {
		var pt [16]POINT
		for i := 0; i < len(v)/2; i++ {
			pt[i] = POINT{int32(x + v[i*2]), int32(y + v[2*i+1])}
		}
		p.comicPoly(pt[:len(v)/2], col)
	}
	w--
	h--
	switch key {
	case "pageflip":
		q(0, 0, w-k, 0, w, k, w, h, 0, h)
	case "ending":
		p.rounded(x, y, w+1, h+1, min(h/2, 17), col)
	case "arcade":
		q(3, 0, w-3, 0, w-3, 3, w, 3, w, h-4, w-4, h-4, w-4, h, 0, h, 0, 3, 3, 3)
	case "tankobon":
		p.rounded(x, y, w+1, h+1, min(11, h/2), col)
	case "print":
		q(k, 0, w-k, 0, w, k, w-k/2, h-k, w-2*k, h, 0, h, 0, h-k/2)
	case "manga":
		p.rounded(x, y, w+1, h+1, min(13, h/3), col)
	case "neon":
		q(k, 0, w, 0, w, h-k, w-k, h, 0, h, 0, k)
	case "linen":
		p.rounded(x, y, w+1, h+1, 3, col)
	case "mochi":
		p.rounded(x, y, w+1, h+1, min(21, h/2), col)
	case "blockcraft":
		q(k, 0, w, 0, w, h-k, w-k, h-k, w-k, h, 0, h, 0, k, k, k)
	case "music":
		p.rounded(x, y, w+1, h+1, min(16, h/2), col)
	case "shop":
		q(0, 0, w-k, 0, w, k, w, h, 0, h, 0, h/2+k, k/2, h/2, 0, h/2-k)
	case "rain":
		p.rounded(x, y, w+1, h+1, min(6, h/2), col)
	case "prism":
		p.rounded(x, y, w+1, h+1, 3, col)
	case "tea":
		p.rounded(x, y, w+1, h+1, min(11, h/2), col)
	case "ticket":
		n := max(2, k/3)
		q(0, 0, w, 0, w, h/2-n, w-n, h/2, w, h/2+n, w, h, 0, h, 0, h/2+n, n, h/2, 0, h/2-n)
	case "pixel":
		q(3, 0, w-3, 0, w-3, 3, w, 3, w, h-3, w-3, h-3, w-3, h, 3, h, 3, h-3, 0, h-3, 0, 3, 3, 3)
	case "ink":
		q(0, 0, w-k, 0, w, k, w, h, k, h, 0, h-k)
	case "sakura":
		q(k, 0, w-k/2, 0, w, k/2, w, h-k, w-k, h, k/2, h, 0, h-k/2, 0, k)
	case "mecha":
		q(k, 0, w-k, 0, w, k, w, h-k, w-k, h, k, h, 0, h-k, 0, k)
	default:
		q(0, 0, w-k, 0, w-k, k, w, k, w, h, 0, h)
	}
}
