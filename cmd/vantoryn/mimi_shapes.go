package main

import (
	"math"
	"sort"
)

func petCubic(a, b, c, d petPoint, t float64) petPoint {
	u := 1 - t
	return pp(u*u*u*a.x+3*u*u*t*b.x+3*u*t*t*c.x+t*t*t*d.x, u*u*u*a.y+3*u*u*t*b.y+3*u*t*t*c.y+t*t*t*d.y)
}
func petCurve(path []petPoint, b, c, d petPoint) []petPoint {
	a := path[len(path)-1]
	for i := 1; i <= 12; i++ {
		path = append(path, petCubic(a, b, c, d, float64(i)/12))
	}
	return path
}
func petTint(a, b petPigment, w float64) petPigment {
	return petPigment{int(petBlend(float64(a.r), float64(b.r), w)), int(petBlend(float64(a.g), float64(b.g), w)), int(petBlend(float64(a.b), float64(b.b), w))}
}

// Scanlines with half-pixel coverage keep the contour clean on light desktops.
func petFillShape(dst []byte, p []petPoint, top, bottom petPigment, opacity int) {
	if len(p) < 3 || opacity == 0 {
		return
	}
	low, high := p[0].y, p[0].y
	for _, v := range p {
		low = min(low, v.y)
		high = max(high, v.y)
	}
	var cuts [128]float64
	for y := max(0, int(math.Floor(low))); y <= min(petSize-1, int(math.Ceil(high))); y++ {
		yf := float64(y) + .5
		n := 0
		last := p[len(p)-1]
		for _, v := range p {
			if (v.y > yf) != (last.y > yf) && n < len(cuts) {
				cuts[n] = petBlend(v.x, last.x, (yf-v.y)/(last.y-v.y))
				n++
			}
			last = v
		}
		sort.Float64s(cuts[:n])
		shade := petTint(top, bottom, max(0., min(1., (yf-low)/max(1., high-low))))
		for j := 0; j+1 < n; j += 2 {
			a, b := cuts[j], cuts[j+1]
			for x := max(0, int(math.Floor(a))); x < min(petSize, int(math.Ceil(b))); x++ {
				coverage := min(float64(x+1), b) - max(float64(x), a)
				if coverage > 0 {
					petPlot(dst, x, y, shade, int(float64(opacity)*min(1., coverage)))
				}
			}
		}
	}
}
func petStroke(dst []byte, p []petPoint, w float64, c petPigment, a int) {
	for i := 1; i < len(p); i++ {
		petLimb(dst, p[i-1], p[i], w, c, a)
	}
}

func petTaper(dst []byte, a, b petPoint, ra, rb float64, col petPigment, opacity int) {
	dx, dy := b.x-a.x, b.y-a.y
	l := math.Hypot(dx, dy)
	if l < .2 {
		petOval(dst, a, ra, ra, col, opacity)
		return
	}
	nx, ny := -dy/l, dx/l
	poly := [4]petPoint{pp(a.x+nx*ra, a.y+ny*ra), pp(b.x+nx*rb, b.y+ny*rb), pp(b.x-nx*rb, b.y-ny*rb), pp(a.x-nx*ra, a.y-ny*ra)}
	petFillShape(dst, poly[:], col, col, opacity)
	petOval(dst, a, ra, ra, col, opacity)
	petOval(dst, b, rb, rb, col, opacity)
}

func petAnatomy(dst []byte, b petBones, z petPose) {
	const ink = 255
	mid := petMix(b.hip, b.tail, .52)
	// Tail starts inside the rump and sweeps rather than bending at a hard joint.
	t0 := pp(b.hip.x+12, b.hip.y-2)
	points := [17]petPoint{}
	for i := range points {
		points[i] = petCubic(t0, pp(mid.x+24, mid.y+13), pp(b.tail.x+17, b.tail.y+12), b.tail, float64(i)/16)
	}
	for layer := 0; layer < 2; layer++ {
		for i := 1; i < len(points); i++ {
			r := petBlend(7.4, 3.8, float64(i)/16)
			color := petInk
			if layer == 0 {
				r += 1.3
				color = petRim
			}
			petLimb(dst, points[i-1], points[i], r, color, ink)
		}
	}
	leg := func(root, to petPoint, front, near bool) {
		// Keep elbows in front, hocks behind; far pair sits behind torso.
		k := petMix(root, to, .54)
		k.x += 4
		if !front {
			k.x -= 4
		}
		if to.y < root.y-12 {
			k.x += 8
			k.y += 5
		}
		a, c := 11., 6.1
		fur := petInk
		if !near {
			fur = petVelvet
			a -= 1
			c -= .5
		}
		petTaper(dst, root, k, a+1.3, 7.2, petRim, ink)
		petTaper(dst, k, to, 7.2, c+1.3, petRim, ink)
		petTaper(dst, root, k, a, 6, fur, ink)
		petTaper(dst, k, to, 6, c, fur, ink)
		w, h := 9., 6.6
		if near {
			w += .8
		}
		petOval(dst, to, w, h, petRim, ink)
		petOval(dst, to, w-1.25, h-1.25, fur, ink)
		// Toe marks only on a visible raised palm, not on every step.
		if near && front && to.y < root.y-12 {
			petOval(dst, pp(to.x, to.y+1), 3.7, 2.3, petPink, 156)
			for i := -1; i <= 1; i++ {
				petOval(dst, pp(to.x+float64(i*3), to.y-1.6), 1, .8, petPink, 160)
			}
		}
	}
	leg(pp(b.chest.x+8, b.chest.y+5), b.other, true, false)
	leg(pp(b.hip.x-3, b.hip.y+6), b.back, false, false)
	c, h := b.chest, b.hip
	frontRoot, backRoot := pp(c.x-7, c.y+9), pp(h.x+6, h.y+10)
	raised := b.fore.y < frontRoot.y-14
	// Hide roots under chest/rump, so the shoulder does not look like a hinge.
	leg(backRoot, b.hind, false, true)
	if !raised {
		leg(frontRoot, b.fore, true, true)
	}
	body := []petPoint{pp(c.x-18, c.y-3)}
	body = petCurve(body, pp(c.x-19, c.y-26), pp(c.x+9, c.y-31), pp(c.x+23, c.y-18))
	body = petCurve(body, pp(h.x-14, h.y-24), pp(h.x+18, h.y-29), pp(h.x+22, h.y-9))
	body = petCurve(body, pp(h.x+33, h.y+12), pp(h.x+20, h.y+28), pp(h.x-7, h.y+20))
	body = petCurve(body, pp(h.x-24, h.y+17), pp(c.x+1, c.y+28), pp(c.x-15, c.y+17))
	body = petCurve(body, pp(c.x-22, c.y+12), pp(c.x-21, c.y+4), body[0])
	petFillShape(dst, body, petPigment{46, 34, 43}, petInk, ink)
	petStroke(dst, body, .87, petRim, 224)
	// Only the near shin overlays the shoulder; leave the torso contour intact.
	if raised {
		shoulder := petMix(frontRoot, b.fore, .30)
		leg(shoulder, b.fore, true, true)
		petTaper(dst, frontRoot, shoulder, 9, 8, petInk, 255)
	}
	petTaper(dst, petMix(b.face, c, .48), pp(c.x-3, c.y-4), 13, 16, petInk, ink)
}
