//go:build windows

package main

// Each selection has an authored shell and a different gesture. Coordinates
// are tenths of a percent of the existing hit box, so zoom and scrolling don't
// affect click targets. The pale title and the check remain semantic constants.
type selectedFrame struct {
	accent, shade uintptr
	shape         []int
	width         int
}

var selectedFrames = map[string]selectedFrame{
	"blockcraft": {0x7bc876, 0x426334, []int{0, 0, 938, 0, 938, 115, 996, 115, 996, 830, 945, 830, 945, 995, 0, 995}, 4},
	"music":      {0xfcacde, 0x79264c, []int{36, 0, 964, 0, 996, 120, 996, 882, 964, 995, 36, 995, 0, 882, 0, 120}, 2},
	"shop":       {0x60d8ff, 0x57287e, []int{0, 0, 855, 0, 996, 295, 996, 700, 855, 995, 0, 995}, 3},
	"rain":       {0xe5c397, 0x765840, []int{45, 0, 955, 0, 996, 100, 996, 900, 955, 995, 45, 995, 0, 900, 0, 100}, 2},
	"manga":      {0xf6c88c, 0x572645, []int{75, 0, 925, 0, 995, 160, 995, 840, 925, 995, 75, 995, 0, 840, 0, 160}, 2},                                     // orbital canopy
	"neon":       {0xffde58, 0x884620, []int{0, 120, 220, 120, 270, 0, 996, 0, 996, 735, 875, 995, 0, 995}, 3},                                             // traced PCB
	"linen":      {0xcaddd8, 0x656464, nil, 1},                                                                                                             // bookplate
	"mochi":      {0xc3b5ff, 0x824d87, nil, 3},                                                                                                             // candy capsule
	"prism":      {0xeec6fa, 0x714f89, nil, 2},                                                                                                             // double-pane straight glass
	"tea":        {0x9ed1b8, 0x355749, []int{35, 0, 965, 0, 996, 90, 996, 915, 965, 995, 35, 995, 0, 915, 0, 90}, 2},                                       // lacquer and inlay
	"ticket":     {0x72ccff, 0x573076, []int{0, 0, 996, 0, 996, 350, 960, 410, 960, 590, 996, 650, 996, 995, 0, 995, 0, 650, 36, 590, 36, 410, 0, 350}, 2}, // punched ticket
	"pixel":      {0x7fe3b1, 0x405e27, []int{38, 0, 962, 0, 962, 62, 996, 62, 996, 940, 962, 940, 962, 995, 38, 995, 38, 940, 0, 940, 0, 62, 38, 62}, 3},
	"ink":        {0xe9f6bd, 0x593258, []int{0, 0, 930, 0, 996, 110, 996, 872, 770, 872, 721, 995, 684, 872, 0, 872}, 3}, // speech bubble
	"sakura":     {0xdba4ff, 0x6556a0, nil, 2},                                                                           // soft vellum
	"mecha":      {0xfff178, 0xa05427, []int{84, 0, 906, 0, 996, 205, 996, 795, 906, 995, 84, 995, 0, 795, 0, 205}, 4},   // armor plating
	"print":      {0x70acff, 0x751f4c, []int{80, 0, 996, 0, 996, 780, 922, 995, 0, 995, 0, 245}, 3},                      // tag-team slash
	"tankobon":   {0xb9e792, 0x65572d, nil, 3},                                                                           // slime gel
	"pageflip":   {0xa9e0ff, 0x65504f, []int{0, 0, 891, 0, 996, 232, 996, 995, 0, 995}, 2},                               // turned corner
	"ending":     {0xabddff, 0x796585, nil, 2},                                                                           // credit frame
	"arcade":     {0x92c8ff, 0x902c66, []int{52, 0, 944, 0, 944, 95, 996, 95, 996, 900, 944, 900, 944, 995, 52, 995, 52, 900, 0, 900, 0, 95, 52, 95}, 3},
}

func selectionSurface(p *Canvas, r pickerRect, path []int, cr int, col uintptr) {
	if r.W < 4 || r.H < 4 {
		return
	}
	if len(path) == 0 {
		if cr > 1 {
			p.rounded(r.X, r.Y, r.W, r.H, cr, col)
		} else {
			p.fill(r.X, r.Y, r.W, r.H, col)
		}
		return
	}
	var pts [16]POINT
	for i := 0; i < len(path)/2; i++ {
		pts[i] = POINT{int32(r.X + path[2*i]*(r.W-1)/1000), int32(r.Y + path[2*i+1]*(r.H-1)/1000)}
	}
	p.comicPoly(pts[:len(path)/2], col)
}
func selectionInset(r pickerRect, i int) pickerRect {
	return pickerRect{r.X + i, r.Y + i, r.W - 2*i, r.H - 2*i}
}

func drawSelectedFrame(p *Canvas, box pickerRect, theme string, base uintptr, fx studioInput) {
	s, ok := selectedFrames[theme]
	if !ok || box.W < 27 || box.H < 23 {
		drawStudioCard(p, box, base, comicTrim, true, fx.hot)
		return
	}
	r := pickerRect{box.X + 1, box.Y + 1, box.W - 3, box.H - 3}
	face := mixComic(base, s.shade, 95)
	out := mixComic(s.accent, comicPaper, 70)
	if fx.hot {
		out = mixComic(out, comicPaper, 90)
		face = mixComic(face, s.shade, 65)
	}
	if fx.down {
		face = mixComic(face, comicInk, 56)
	}
	w := min(s.width, max(1, r.H/10))
	cr := 0
	switch theme {
	case "mochi":
		cr = min(21, r.H/3)
	case "tankobon":
		cr = min(23, r.H/2)
	case "sakura":
		cr = min(15, r.H/4)
	case "ending":
		cr = min(10, r.H/4)
	case "linen":
		cr = 3
	case "prism":
		cr = 5
	}
	// Geometry, background material, and trims are independent rather than
	// repainting an ordinary outline with a different color.
	selectionSurface(p, r, s.shape, cr, out)
	selectionSurface(p, selectionInset(r, w), s.shape, max(0, cr-w), face)
	l, t, rr, b := r.X+4, r.Y+4, r.X+r.W-6, r.Y+r.H-6
	if rr-l < 22 || b-t < 13 {
		return
	}
	M := (l + rr) / 2
	C := mixComic(face, out, 125)
	Q := mixComic(face, out, 215)
	line := func(x, y, u, v int, col uintptr, n int) { p.line(x, y, u, v, col, n) }
	dot := func(x, y, d int, col uintptr) { p.circle(x, y, d, col) }
	switch theme {
	case "blockcraft":
		for k := 0; k < 8; k++ {
			p.fill(l+k*6, t, 5, 2+k%3, Q)
			p.fill(rr-6*k, b-2, 5, 3, C)
		}
	case "music":
		for k := 0; k < 9; k++ {
			h := 1 + ((k * 7) % 4)
			p.fill(l+4+k*5, b-h, 3, h, Q)
		}
		line(rr-34, t+2, rr-5, t+2, C, 1)
	case "shop":
		dot(rr-15, t+4, 3, Q)
		line(l, b-3, M+15, b-3, Q, 1)
		for k := 0; k < 8; k++ {
			h := 2 + k%3
			p.fill(l+k*3, t, 1, h, C)
		}
	case "rain":
		line(l+4, t+2, M-6, t+2, C, 1)
		line(M+6, t+2, rr-4, t+2, C, 1)
		for _, x := range []int{l + 10, M, rr - 10} {
			dot(x, t+3, 2, C)
		}
		line(M-15, b-1, M+15, b-1, C, 1)
		line(M-8, b-4, M+8, b-4, Q, 1)
	case "manga": // star map, horizon and orbital dotted crown
		line(l+14, t, M-9, t, C, 1)
		dot(M, t+1, 3, Q)
		line(M+9, t, rr-14, t, C, 1)
		for k := -2; k <= 2; k++ {
			dot(M+9*k, b-2+(k*k)/2, 1, C)
		}
	case "neon":
		line(l+11, b-2, M-8, b-2, Q, 2)
		line(M-8, b-2, M, b-7, Q, 2)
		line(M, b-7, rr-17, b-7, C, 1)
		dot(rr-15, b-7, 2, Q)
	case "linen":
		line(l+11, t+2, rr-11, t+2, C, 1)
		line(l+11, b-2, rr-11, b-2, C, 1)
		for _, x := range []int{l + 5, rr - 5} {
			line(x-2, t+2, x+2, t+2, Q, 1)
			line(x, t, x, t+4, Q, 1)
		}
	case "mochi":
		for _, x := range []int{l + 13, l + 20, rr - 20, rr - 13} {
			dot(x, b-2, 2, C)
		}
		line(M-13, t+1, M+13, t+1, Q, 2)
	case "prism":
		line(l, t+1, rr, t+1, C, 1)
		line(l, b-1, rr, b-1, C, 1)
		line(l+5, t+4, rr-15, t+4, Q, 1)
		line(rr-12, t+4, rr-9, t+4, Q, 1)
	case "tea":
		line(l, t+1, M-10, t+1, C, 2)
		line(M+10, t+1, rr, t+1, C, 2)
		for k := -2; k <= 2; k++ {
			line(M+4*k-1, b+1, M+4*k+1, b-3, Q, 1)
		}
	case "ticket":
		for x := l + 8; x < rr-7; x += 7 {
			p.fill(x, t+1, 3, 1, Q)
			p.fill(x, b-1, 3, 1, C)
		}
	case "pixel":
		for k := 0; k < 4; k++ {
			p.fill(l+5+k*6, t+1, 4, 3, Q)
			p.fill(rr-9-k*6, b-2, 4, 3, C)
		}
	case "ink":
		for k := 0; k < 6; k++ {
			x := l + 6 + k*6
			line(x, t+5, x+4, t+1, C, 1)
		}
		line(l+7, b-5, M, b-5, Q, 2)
	case "sakura":
		for x := l + 10; x < rr-7; x += 11 {
			dot(x, t+x%3, 1, C)
		}
		for _, x := range []int{l + 9, rr - 9} {
			dot(x-2, b-2, 2, C)
			dot(x+2, b-3, 2, Q)
		}
	case "mecha":
		for k := 0; k < 4; k++ {
			x := l + 14 + k*6
			line(x, t+5, x+3, t+1, Q, 2)
		}
		line(M-15, b-2, rr-9, b-2, C, 3)
	case "print":
		line(l+10, t+1, M-10, t+1, Q, 3)
		line(M+10, t+1, rr-4, t+1, C, 2)
		line(l+4, b-2, M-13, b-2, C, 2)
		line(M+7, b-1, rr-14, b-1, Q, 3)
		for k := 0; k < 3; k++ {
			line(M-6+k*6, t+5, M-1+k*6, t+1, Q, 2)
		}
	case "tankobon":
		for i, x := range []int{l + 10, l + 18, l + 26, rr - 12} {
			dot(x, b-2-i%2, 2, Q)
		}
		line(M-13, t+1, M+13, t+1, C, 2)
	case "pageflip":
		p.comicPoly([]POINT{{int32(rr - 15), int32(t)}, {int32(rr), int32(t + 7)}, {int32(rr - 15), int32(t + 7)}}, C)
		line(l+2, b-2, M, b-2, Q, 1)
	case "ending":
		line(l+10, t, rr-11, t, C, 1)
		line(M-15, b-2, M+15, b-2, C, 1)
		dot(M, b-2, 2, Q)
	case "arcade":
		for k := 0; k < 3; k++ {
			p.fill(l+7+7*k, b-2, 4, 3, Q)
			p.fill(rr-10-7*k, t+1, 4, 3, C)
		}
		line(l+9, t+5, l+23, t+5, Q, 1)
	}
}

func drawSelectionGesture(p *Canvas, box pickerRect, theme string, base uintptr, fx studioInput) {
	s, ok := selectedFrames[theme]
	if !ok || box.W < 26 || box.H < 23 || !(fx.down || fx.release >= 0) {
		return
	}
	t := max(0, fx.release)
	if !fx.down && t >= .98 {
		return
	}
	fade := int(235 * (1 - t*t))
	color := mixComic(base, mixComic(s.accent, comicPaper, 145), fade)
	l, r := box.X+9, box.X+box.W-10
	a, b := box.Y+7, box.Y+box.H-9
	d := r - l
	if d < 12 {
		return
	}
	x := l + int(float64(d)*t)
	u := r - int(float64(d)*t)
	m := (l + r) / 2
	cl := func(v int) int { return max(l, min(r, v)) }
	line := func(x, y, u, v, n int) { p.line(cl(x), y, cl(u), v, color, n) }
	dot := func(x, y, rad int) { p.circle(cl(x), y, rad, color) }
	switch theme {
	case "blockcraft":
		for k := 0; k < 4; k++ {
			p.fill(cl(l+d*(k+int(t*8))/12), b-(k%3)*2, 4, 4, color)
		}
	case "music":
		for k := 0; k < 7; k++ {
			h := 1 + (int(t*14)+k*5)%6
			p.fill(cl(m-18+k*6), b-h, 3, h, color)
		}
	case "shop":
		for k := 0; k < 7; k++ {
			line(x-k*3, a, x-k*3, a+2+k%3, 1)
		}
		dot(u, b, 2)
	case "rain": // Droplet, soft bump and outward ripples
		if t < .35 {
			for k := 0; k < 3; k++ {
				xx := l + d*(k+1)/4
				yy := a - 3 + int(12*t)
				dot(xx, yy, 1+k%2)
			}
		}
		for k := 0; k < 3; k++ {
			p := (t - float64(k)*.13)
			if p <= 0 {
				continue
			}
			span := int((4 + float64(d)/4) * p)
			cx := m + (k-1)*d/5
			line(cx-span, b-2-k%2, cx+span, b-2-k%2, 1)
		}
	case "manga": // paired comets
		dot(x, a, 2)
		line(x-10, a+2, x, a, 2)
		dot(u, b, 2)
	case "neon": // current races around a circuit
		line(x-12, a, x, a, 2)
		line(x, a, x+4, a-3, 2)
		line(u, b, u+9, b, 1)
	case "linen": // a graphite underline is written across
		line(l, b, x, b, 1)
		dot(x, b, 1)
	case "mochi": // springing bubbles
		for i := -1; i <= 1; i++ {
			dot(m+i*int(7+12*t), a+int(4*t*float64(i*i)), 2)
		}
	case "prism": // two opposite glass streaks, no moving walls
		line(x-15, a, x+6, a, 2)
		line(u-6, b, u+15, b, 1)
	case "tea": // stamp lands, then the inlay spreads outward
		dot(m, a, max(1, 4-int(3*t)))
		line(m-(x-l)/2, b, m+(x-l)/2, b, 2)
	case "ticket": // punch head moves across perforations
		for i := 0; i < 5; i++ {
			dot(x-5*i, a, 1+i%2)
		}
	case "pixel": // stepping pixels snap, not tween
		pos := l + (int(t*8)*d)/8
		for k := 0; k < 3; k++ {
			p.fill(cl(pos-6*k), b-3-(k%2)*2, 3, 3, color)
		}
	case "ink": // three brush speed strokes
		for k := 0; k < 3; k++ {
			line(x-20-k*3, a-k*2, x+3-k*3, a-k*2, 3-k)
		}
	case "sakura": // petals separate from the center and fade
		for i := -2; i <= 2; i++ {
			dot(m+i*int(6+17*t), a+((i*i)%3)-int(t*3), 2)
		}
	case "mecha": // opposite clamps lock into place
		line(x-8, a, x, a, 3)
		line(x, a, x, a+4, 2)
		line(u, b, u+8, b, 3)
		line(u, b, u, b-4, 2)
	case "print": // Opposing player strokes meet and scatter
		step := int(float64(d/2) * t)
		for k := 0; k < 3; k++ {
			line(l+step-k*6, a+k*2, l+step+10-k*6, a, 3-k)
			line(r-step+k*6, b-k*2, r-step-10+k*6, b, 3-k)
		}
	case "tankobon": // Three blobs hop in a springy wave
		for k := 0; k < 3; k++ {
			hop := int(5 * (1 - t) * float64((k+int(t*8))%3) / 2)
			dot(m+(k-1)*11, b-hop, 2+k%2)
		}
	case "pageflip": // folded paper travels right to left
		line(u, a+4, u+7, a-2, 2)
		line(u, a+4, u+13, a+4, 1)
	case "ending": // credit flare closes from both sides
		dot(m, a, max(1, 4-int(3*t)))
		line(l+int(float64(d/2)*t), b, r-int(float64(d/2)*t), b, 1)
	case "arcade": // cabinet bulbs blink in sequence
		for k := 0; k < 6; k++ {
			if (k+int(t*9))%3 != 0 {
				p.fill(l+(k*d)/6, a, 4, 3, color)
			}
		}
	}
}
