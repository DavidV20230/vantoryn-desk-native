package main

import "math"

// Button effects stay in two slender rails. Working in logical rectangles
// keeps their rendering deterministic and independent from the native DC.
func studioButtonRails(cap pickerRect, kind keyKind) (upper, lower, label pickerRect) {
	pad := min(12, max(3, cap.H/4))
	if cap.W < 32 {
		pad = min(pad, 3)
	}
	if kind == keySelect || kind == keySave || kind == keyWork || kind == keyReset {
		pad = min(15, pad+2)
	}
	pad = min(pad, max(1, (cap.W-4)/2))
	edge := 1
	switch {
	case cap.H >= 28:
		edge = 4
	case cap.H >= 23:
		edge = 3
	case cap.H >= 17:
		edge = 2
	}
	upper = pickerRect{cap.X + pad, cap.Y + 1, max(0, cap.W-2*pad), edge}
	lower = pickerRect{cap.X + pad, cap.Y + cap.H - edge - 1, upper.W, edge}
	label = pickerRect{cap.X, upper.Y + edge, cap.W, max(0, lower.Y-upper.Y-edge)}
	return
}

type studioTrackSink func(x, y, w, h int)

func studioTrackClip(w, h int, emit studioTrackSink) studioTrackSink {
	return func(x, y, n, m int) {
		q := intersectComicRect(pickerRect{x, y, n, m}, pickerRect{0, 0, w, h})
		if q.W > 0 && q.H > 0 {
			emit(q.X, q.Y, q.W, q.H)
		}
	}
}

// One shape vocabulary per theme, regardless of its palette. Keep the number
// of fragments bounded so that idling several widgets is inexpensive.
func studioThemeTrack(key string, w, h int, t float64, row int, emit studioTrackSink) {
	if w < 4 || h < 1 {
		return
	}
	t = min(1, max(0, t))
	put := studioTrackClip(w, h, emit)
	u := .5 - .5*math.Cos(2*math.Pi*t)
	x := int(t * float64(w))
	m := h / 2
	sweep := func(y, step, count int) {
		for i := 0; i < count; i++ {
			put((x+step*i)%w, y, 2, 1)
		}
	}
	switch key {
	case "manga": // Orbit Atlas: satellites track a halo with opposite phases.
		radius := max(2, w/3)
		z := 2 * math.Pi * t
		if row == 1 {
			z += math.Pi / 2
		}
		for i := 0; i < 2; i++ {
			a := z + float64(i)*math.Pi
			px := w/2 + int(float64(radius)*math.Cos(a))
			py := int((.5 + .5*math.Sin(a)) * float64(h-1))
			put(px-1, py, 3, 1)
			put(px, py-1, 1, 3)
		}
		put(w/2-3, m, 7, 1)
		put(w/2-1, m-1, 3, 3)
	case "neon": // A split electrical trace crosses a staircase of vias.
		a := int(u * float64(max(1, w-15)))
		if row == 1 {
			a = w - a - 14
		}
		put(a, 0, 7, 1)
		put(a+6, 0, 1, h)
		put(a+6, h-1, 8, 1)
		put(a+13, h-1, 3, 1)
	case "linen": // A single quiet rule expands and retracts in place.
		n := max(2, int(float64(w)*(.13+.43*u)))
		put((w-n)/2, m, n, 1)
	case "mochi": // Jelly drops have a belly and hop at different phases.
		for i := 0; i < 3; i++ {
			q := math.Mod(t+float64(i)*.31, 1)
			a := int(q * float64(w-3))
			y := int((1 - math.Sin(q*math.Pi)) * float64(max(0, h-2)))
			put(a, y, 2, 1)
			put(a-1, y+1, 4, 2)
		}
	case "prism": // A slash splits into two staggered refracted rays.
		base := int(u * float64(max(1, w-13)))
		for j := 0; j < h; j++ {
			put(base+3*j, j, 2, 1)
			put(base+3*j+6, j, 1, 1)
		}
	case "tea": // Two curls of steam drift upwards from the cup.
		for i := 0; i < 2; i++ {
			z := math.Mod(t+float64(i)*.46, 1)
			j := int(float64(h-1) * (1 - z))
			a := w/2 + (2*i-1)*min(6, w/4) + int(math.Sin(z*2*math.Pi)*3)
			put(a, j, 2, 1)
			put(a-1, min(h-1, j+1), 2, 1)
		}
	case "ticket": // Running theatre bulbs with one illuminated cue lamp.
		n := min(8, max(2, w/5))
		for i := 0; i < n; i++ {
			a := 1 + i*(w-2)/n
			put(a, h-1, 2, 1)
			if i == int(t*float64(n))%n {
				put(a, 0, 3, max(1, h-1))
			}
		}
	case "pixel": // Stepped console loading blocks, not a sliding streak.
		n := min(8, max(2, w/6))
		current := int(t*float64(n)) % n
		for i := 0; i <= current; i++ {
			d := 1 + i%max(1, h)
			put(1+i*(w-2)/n, h-d, max(1, (w-2)/n-2), d)
		}
	case "ink": // Two dark-ink strokes open into a batwing silhouette.
		n := max(2, int(u*float64(w/4)))
		put(1, m, n, 1)
		put(w-n-1, m, n, 1)
		put(n, min(m+1, h-1), max(2, n/2), 1)
		put(w-n-max(2, n/2), min(m+1, h-1), max(2, n/2), 1)
	case "sakura": // Fluttering angled petals, each with a small shoulder.
		for i := 0; i < 3; i++ {
			q := math.Mod(t+float64(i)*.33, 1)
			a := int(q * float64(w-2))
			j := int((.5 + .5*math.Sin(2*math.Pi*q)) * float64(h-1))
			put(a, j, 3, 1)
			put(a+1, min(h-1, j+1), 1, 1)
		}
	case "mecha": // Servo brackets lock onto a centered calibration mark.
		d := max(2, int((1-u)*float64(w/3)))
		for _, a := range [...]int{w/2 - d - 4, w/2 + d} {
			put(a, 0, 1, h)
			put(a, 0, 4, 1)
			put(a, h-1, 4, 1)
		}
		put(w/2, m, 2, 1)
	case "print": // Rival brush strokes collide; tiny sparks spread from the point of impact.
		center := w / 2
		if t < .55 {
			d := int(float64(max(1, w/2-4)) * (1 - t/.55))
			for row := 0; row < h; row++ {
				put(center-d-5+row, row, 4, 1)
				put(center+d+3-row, h-1-row, 5, 1)
			}
		} else {
			d := 2 + int(float64(w/3)*(t-.55)/.45)
			put(center-d, m, 3, 1)
			put(center+d, m, 4, 1)
			if t < .68 {
				put(center-1, 0, 3, h)
				put(center-h, m, 2*h, 1)
			}
		}
	case "tankobon": // Tiny jelly shapes hop in a stagger.
		for i := 0; i < 3; i++ {
			phase := math.Mod(t+float64(i)*.29, 1)
			j := int((1 - math.Sin(math.Pi*phase)) * float64(max(0, h-2)))
			a := (i+1)*w/4 + int((phase-.5)*6)
			put(a-1, j, 3, 1)
			put(a-2, min(h-1, j+1), 5, 1)
		}
	case "pageflip": // Inked speed rays converge, then the impact reads as a starburst.
		a := w / 2
		if t < .5 {
			d := (w/2 - 2) * int(100-200*t) / 100
			for y := 0; y < h; y++ {
				put(a-d-y-3, y, 4, 1)
				put(a+d+y, h-1-y, 4, 1)
			}
		} else {
			d := max(2, int(float64(w/3)*(2*t-1)))
			put(a-d-2, m, 3, 1)
			put(a+d, m, 3, 1)
			put(a-1, 0, 3, h)
		}
	case "ending": // A long end-credit track punctuated by star highlights.
		n := max(3, min(w/4, 16))
		put(x-n, h-1, n, 1)
		for _, a := range [...]int{(x + w/4) % w, w - 1 - (x+w*2/3)%w} {
			put(a, m, 1, h-m)
			put(a-1, m, 3, 1)
		}
	case "arcade": // Cabinet maze: a runner eats dots; walls turn in steps.
		step := max(4, w/10)
		dot := x / step * step
		for i := 0; i < min(10, w/step); i++ {
			a := 1 + i*step
			if a >= dot || a < dot-4*step {
				put(a, h-1, 1, 1)
			}
		}
		put(dot, m, 3, 2)
		put(dot, h-1, 2, 1)
		for i := 0; i < 3; i++ {
			a := (x + w/3 + i*step) % w
			put(a, 0, step-1, 1)
			put(a, 0, 1, min(h, 2))
		}
	case "blockcraft": // Quadrat stones rise from alternating courses.
		n := min(8, max(2, w/6))
		for i := 0; i < n; i++ {
			j := (i + int(t*float64(n)) + row) % n
			if j < n/2+1 {
				size := 1 + j%max(1, h)
				put(1+i*w/n, h-size, max(1, w/n-2), size)
			}
		}
	case "music": // Segments pulse like an equalizer instead of sliding.
		n := min(16, max(4, w/5))
		for i := 0; i < n; i++ {
			v := .5 + .5*math.Sin(2*math.Pi*t+float64(i)*1.13+float64(row))
			d := 1 + int(v*float64(h-1))
			put(i*w/n, h-d, max(1, w/n-2), d)
		}
	case "shop": // Tags flip and a ribbon travels between them.
		n := min(7, max(2, w/7))
		k := int(u * float64(n-1))
		for i := 0; i < n; i++ {
			x := i * (w - 4) / max(1, n-1)
			if i == k {
				put(x, 0, 3, max(1, h-1))
				put(x+2, m, 3, 1)
			} else {
				put(x, m, 2, 1)
			}
		}
	case "rain": // Raindrops slide down the window, then widen into a quiet ripple.
		n := min(10, max(3, w/9))
		for i := 0; i < n; i++ {
			phase := math.Mod(t+float64(i)*.37+float64(row)*.17, 1)
			xx := 2 + i*(w-4)/max(1, n-1)
			yy := int(phase * float64(h))
			if phase < .8 {
				put(xx, yy, 1, 2)
			} else {
				put(xx-2, h-1, 5, 1)
			}
		}
	default:
		sweep(m, 6, 3)
	}
}

func absTrack(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Native widget operations have independent semantics even when the current
// desktop theme changes. Compact icon buttons still receive a subtle edge cue.
func studioActionTrack(kind keyKind, w, h int, t float64, seed uint32, emit studioTrackSink) {
	if w < 4 || h < 1 {
		return
	}
	put := studioTrackClip(w, h, emit)
	u := studioEase(t)
	c := w / 2
	a := int(u * float64(w-3))
	m := h / 2
	switch kind {
	case keyPrev, keyNext:
		if kind == keyPrev {
			a = w - 1 - a
		}
		for j := 0; j < h; j++ {
			d := absTrack(m - j)
			if kind == keyNext {
				d = -d
			}
			put(a+d, j, 2, 1)
		}
	case keySave:
		for i := 0; i < 5; i++ {
			if t >= float64(i)*.08 {
				put(c-5+i*2, absTrack(1-i)%h, 2, 1)
			}
		}
	case keyAdd:
		d := 1 + int(u*float64(w/3))
		put(c-d, m, d*2+1, 1)
		put(c, 0, 1, h)
	case keyExpand:
		d := 2 + int(u*float64(w/3))
		put(c-d, 0, 3, 1)
		put(c-d, 0, 1, h)
		put(c+d-2, 0, 3, 1)
		put(c+d, 0, 1, h)
	case keyMinimize, keyFontDown, keyFontUp:
		tick := int(u * float64(h-1))
		if kind == keyFontUp {
			tick = h - 1 - tick
		}
		left := c - 4
		if kind == keyMinimize {
			left = c - 2 - int((1-u)*float64(w/4))
		}
		put(left, tick, w-2*left, 1)
		put(c, tick, min(2, w-c), 1)
	case keyClear, keyBroom:
		d := 2 + int((1-u)*float64(w/3))
		put(c-d, m, d*2+1, 1)
		put(c+d, max(0, m-1), 1, min(3, h))
		if kind == keyBroom {
			for i := 1; i < 4; i++ {
				put(c+d+i*3, (m+i)%h, 2, 1)
			}
		}
	case keyClose, keyExit:
		for j := 0; j < h; j++ {
			put(a+j, j, 1, 1)
			put(a+h-j-1, j, 1, 1)
		}
	case keyPause, keyQuiet:
		d := 2 + int(u*float64(w/5))
		put(c-d, 0, 2, h)
		put(c+d, 0, 2, h)
	case keyMimi, keyMimiHide:
		d := 2 + int((1-u)*float64(w/3))
		if kind == keyMimiHide {
			d = 2 + int(u*float64(w/3))
		}
		put(c-d, h-1, 3, 1)
		put(c-d+1, 0, 1, h)
		put(c+d-1, 0, 1, h)
		put(c+d-2, h-1, 3, 1)
	case keyPlay, keyLaunch:
		for i := 0; i < 3; i++ {
			put(a-i*4, max(0, m-i), max(1, 3-i), min(h, 1+i%2))
		}
	case keyReset, keySettings, keyTarget, keySearch:
		x := int((.5 - .5*math.Cos(t*2*math.Pi)) * float64(max(1, w-6)))
		put(x, 0, 5, 1)
		put(x, h-1, 5, 1)
		put(x, 0, 1, h)
		put(x+4, 0, 1, h)
	case keyTheme:
		for i := 0; i < 3; i++ {
			x := (i + 1) * w / 4
			d := 1 + (i+int(t*9))%h
			put(x, h-d, min(4, w/7), d)
		}
	case keyDate:
		d := min(5, w/6)
		for i := 0; i < d; i++ {
			x := c - 3*d + i*6
			put(x, 0, 4, 1)
			if i == int(t*float64(d))%d {
				put(x, h-1, 4, 1)
			}
		}
	case keyLayer:
		for i := 0; i < h; i++ {
			d := max(1, int((1-u)*float64(w/5))+i*2)
			put(c-d, i, d*2+1, 1)
		}
	case keySelect:
		n := min(6, max(2, w/7))
		for i := 0; i < n; i++ {
			if i <= int(t*float64(n)+1) {
				put(i*(w-3)/n+1, i%h, 3, h-i%h)
			}
		}
	case keyMarket, keyIndex, keyReport:
		for i := 0; i < min(6, max(2, w/6)); i++ {
			d := 1 + (i+int(t*8))%h
			put(2+i*4, h-d, 2, d)
		}
	case keySound:
		for i := -2; i <= 2; i++ {
			d := 1 + (2-absTrack(i)+int(t*6))%h
			put(c+i*3, h-d, 1, d)
		}
	case keyGame:
		put(c-5, 0, 1, h)
		put(c-7, m, 5, 1)
		put(c+3+int(u*4), 0, 2, 1)
		put(c+7-int(u*4), h-1, 2, 1)
	case keyWork, keyFlag, keyLink:
		d := max(2, int(u*float64(w/4)))
		put(c-d, h-1, d, 1)
		put(c, h-1, d, 1)
		put(c, 0, 2, h)
	default:
		if n := kind.scale(); n > 0 {
			for i := 0; i < n; i++ {
				if i <= int(t*float64(n)) {
					d := min(h, i+1)
					put(2+i*4, h-d, 3, d)
				}
			}
			return
		}
		sign := 1
		if seed&1 != 0 {
			a = w - 3 - a
			sign = -1
		}
		put(a, m, 3, 1)
		put(a-4*sign, int(seed>>1)%h, 2, 1)
		if seed&4 != 0 {
			put(a+4*sign, h-1, 1, 1)
		}
	}
}
