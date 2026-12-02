package main

import "math"

func drawStowedJacket(dst []byte, f float64) {
	p := []petPoint{pp(119, 132)}
	p = petCurve(p, pp(126, 152), pp(150, 150), pp(162, 175))
	p = petCurve(p, pp(168, 184), pp(169, 190), pp(168, 195))
	p = petCurve(p, pp(147, 203), pp(116, 204), pp(101, 200))
	p = append(p, pp(103, 156), p[0])
	a := int(f * 255)
	petFillShape(dst, p, petPigment{39, 29, 34}, petPigment{30, 24, 29}, a)
	petStroke(dst, p[1:37], 1.16, butlerSeam, a)
}

// A rigid miniature teapot: spout, handle, paw and stream use the same transform.
type butlerTeapot struct {
	center   petPoint
	sin, cos float64
}

func butlerTeaPot(pour float64) butlerTeapot {
	angle := .38 * pour
	return butlerTeapot{pp(153-19*pour, 153-8*pour), math.Sin(angle), math.Cos(angle)}
}

func (p butlerTeapot) at(x, y float64) petPoint {
	return pp(p.center.x+x*p.cos+y*p.sin, p.center.y-x*p.sin+y*p.cos)
}

func (p butlerTeapot) grip() petPoint   { return p.at(15, 1) }
func (p butlerTeapot) outlet() petPoint { return p.at(-19, -4) }

func drawButlerShortPot(dst []byte, q butlerTeapot, cream, edge petPigment, alpha int) {
	shade := petPigment{213, 166, 139}
	h := []petPoint{q.at(8, -5)}
	h = petCurve(h, q.at(19, -9), q.at(20, 9), q.at(8, 7))
	petStroke(dst, h, 2.8, edge, alpha)
	petStroke(dst, h, 1.35, cream, alpha)
	s := []petPoint{q.at(-8, 0)}
	s = petCurve(s, q.at(-12, 2), q.at(-15, .8), q.outlet())
	s = append(s, q.at(-19, -.5))
	s = petCurve(s, q.at(-16, 5), q.at(-13, 7), q.at(-8, 6))
	s = append(s, s[0])
	petFillShape(dst, s, cream, shade, alpha)
	petStroke(dst, s, 1.15, edge, alpha)
	body := []petPoint{q.at(0, -9)}
	body = petCurve(body, q.at(14, -9), q.at(15, 8), q.at(4, 10))
	body = petCurve(body, q.at(-8, 13), q.at(-16, 5), q.at(-10, -4))
	body = petCurve(body, q.at(-8, -8), q.at(-4, -9), body[0])
	petFillShape(dst, body, cream, shade, alpha)
	petStroke(dst, body, 1.35, edge, alpha)
	lid := []petPoint{q.at(-7, -7)}
	lid = petCurve(lid, q.at(-4, -13), q.at(4, -13), q.at(7, -7))
	lid = petCurve(lid, q.at(4, -5), q.at(-4, -5), lid[0])
	petFillShape(dst, lid, cream, shade, alpha)
	petStroke(dst, lid, 1.1, edge, alpha)
	petOval(dst, q.at(0, -12), 2.6, 2.35, edge, alpha)
	petOval(dst, q.at(0, -12.4), 1.5, 1.25, cream, alpha)
	petLimb(dst, q.at(-6, -1), q.at(-7, 3), .75, petCream, alpha)
}
func mimiTeaCup(m butlerMotion, t float64) petPoint {
	lift := m.sip
	if t < 2.05 {
		lift = 0
	}
	c := pp(104+11*lift+9*math.Sin(math.Pi*lift), 172-46*lift)
	if m.teaInTransit {
		held, _ := mimiTeaGripWeights(t)
		c = pp(c.x+m.teaShift.x*held, c.y+m.teaShift.y*held)
	}
	return c
}
func drawButlerTea(dst []byte, m butlerMotion, t float64) {
	if m.tea < .01 {
		return
	}
	a := int(255 * petSmooth(m.tea/.77))
	lift := m.sip
	if t < 2.05 {
		lift = 0
	}
	c := mimiTeaCup(m, t)
	_, potHeld := mimiTeaGripWeights(t)
	porcelain := petPigment{248, 230, 195}
	edge := petPigment{111, 65, 79}
	brew := petPigment{153, 85, 49}
	// Saucer stays below. The reaching paw first meets cup before lifting.
	baseA := int(float64(a) * (1 - petSmooth((t-3.94)/.14)))
	petOval(dst, pp(104, 192), 23, 3.9, edge, baseA)
	petOval(dst, pp(104, 190.8), 21.5, 3.2, porcelain, baseA)
	h := []petPoint{pp(c.x+10, c.y+1)}
	h = petCurve(h, pp(c.x+22, c.y-1), pp(c.x+22, c.y+11), pp(c.x+9, c.y+12))
	petStroke(dst, h, 2, edge, a)
	petStroke(dst, h, 1.12, porcelain, a)
	p := []petPoint{pp(c.x-12, c.y)}
	p = petCurve(p, pp(c.x-12, c.y+9), pp(c.x-10, c.y+15), pp(c.x, c.y+16))
	p = petCurve(p, pp(c.x+10, c.y+15), pp(c.x+12, c.y+9), pp(c.x+12, c.y))
	p = append(p, p[0])
	petFillShape(dst, p, porcelain, petPigment{215, 178, 143}, a)
	petStroke(dst, p, 1.18, edge, a)
	petOval(dst, c, 12.6, 3.8, edge, a)
	petOval(dst, c, 11.6, 2.9, porcelain, a)
	fill := petSmooth((t - 1.12) / .56)
	petOval(dst, c, 9.6, 1.8, petTint(edge, brew, fill), a)
	if m.pour > .005 {
		show := petSmooth(m.pour / .38)
		alpha := int(float64(a) * show)
		q := butlerTeaPot(m.pour)
		if m.teaInTransit {
			q.center = pp(q.center.x+m.teaShift.x*potHeld, q.center.y+m.teaShift.y*potHeld)
		}
		spout := q.outlet()
		if m.pour > .62 {
			stream := int(float64(a) * petSmooth((m.pour-.62)/.24))
			land := pp(c.x+1, c.y-.8)
			path := []petPoint{spout}
			path = petCurve(path, pp(spout.x-6, spout.y+4), pp(land.x+2, land.y-6), land)
			petStroke(dst, path, 1.65, edge, stream)
			petStroke(dst, path, .93, petPigment{200, 129, 67}, stream)
		}
		drawButlerShortPot(dst, q, porcelain, edge, alpha)
	}

	if t > 1.35 {
		for j := 0; j < 2; j++ {
			phase := math.Mod(t*.74+float64(j)*.40, 1)
			x, y := c.x-4+float64(j)*8, c.y-5-phase*12
			f := math.Sin(math.Pi * phase)
			alpha := int(float64(a) * .48 * f * (1 - .72*lift) * petSmooth((t-1.35)/.32))
			q := []petPoint{pp(x, y)}
			q = petCurve(q, pp(x-3, y-3), pp(x+5, y-6), pp(x+2, y-10))
			petStroke(dst, q, .76, petCream, alpha)
		}
	}
}
func butlerLeaf(p, t float64) []petPoint {
	progress := petSmooth((t - .43) / .67)
	// The cat reads the face away from the viewer; the exposed leaf is
	// the back. The outer edge turns monotonically across the rear seam.
	// Keep the entire leaf above and left of the supporting right paw.
	seam := pp(124, 168)
	top := pp(127, 146)
	edge := petBlend(134, 103, progress)
	y := petBlend(149, 153, progress) - 6*math.Sin(progress*math.Pi)
	q := []petPoint{top}
	q = petCurve(q, pp(126, 147), pp(edge+4, y-1), pp(edge, y))
	q = petCurve(q, pp(edge+1, y+5), pp(edge+1, 162), pp(edge, 165))
	q = append(q, seam, top)
	return q
}
func drawButlerPage(dst []byte, p, t float64) {
	if p < .02 {
		return
	}
	q := butlerLeaf(p, t)
	a := int(244 * petSmooth(p/.35))
	petFillShape(dst, q, petPigment{247, 231, 200}, petPigment{182, 152, 118}, a)
	petStroke(dst, q, .8, petRim, a)
}
func drawButlerTie(dst []byte, f float64) {
	if f < .02 {
		return
	}
	a := int(240 * petSmooth(f/.4))
	start := pp(82, 168)
	end := pp(99+9*f, 165-17*f)
	petTaper(dst, start, end, 9, 7, petPigment{113, 71, 86}, a)
	petTaper(dst, start, end, 8, 6, petInk, a)
	petLimb(dst, pp(end.x-6, end.y+3), pp(end.x-2, end.y+8), 1.2, petCream, a)
	petOval(dst, end, 5.8, 4.4, petInk, a)
}
