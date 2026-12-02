package main

import "math"

var butlerBrass = petPigment{204, 165, 102}
var butlerGold = petPigment{245, 218, 158}
var butlerCuff = petPigment{240, 221, 191}
var butlerSuit = petPigment{37, 26, 34}
var butlerSeam = petPigment{158, 101, 127}

const (
	butlerShoulderRadius = 8.9
	butlerWristRadius    = 5.9
	butlerCuffRadius     = 6.15
)

var butlerRightRest = pp(142, 177)
var butlerRightShoulder = pp(157, 187)

func butlerSleeveRadius(t float64) float64 {
	return petBlend(butlerShoulderRadius, butlerWristRadius, t)
}

type butlerSleevePose struct {
	start, control, wrist, tangent, normal petPoint
}

func butlerRightSleeve(end petPoint) butlerSleevePose {
	start := butlerRightShoulder
	dx, dy := end.x-start.x, end.y-start.y
	d := math.Hypot(dx, dy)
	if d < .1 {
		dx, dy, d = 0, -1, 1
	}
	fwd := pp(dx/d, dy/d)
	wrist := pp(end.x-4.4*fwd.x, end.y-4.4*fwd.y)
	mid := petMix(start, wrist, .48)
	bend := min(6, d*.14)
	control := pp(mid.x-fwd.y*bend, mid.y+fwd.x*bend)
	tx, ty := wrist.x-control.x, wrist.y-control.y
	length := math.Hypot(tx, ty)
	if length < .1 {
		tx, ty, length = fwd.x, fwd.y, 1
	}
	tangent := pp(tx/length, ty/length)
	return butlerSleevePose{start, control, wrist, tangent, pp(-tangent.y, tangent.x)}
}

func (p butlerSleevePose) section(t float64) (petPoint, petPoint) {
	mid := petMix(petMix(p.start, p.control, t), petMix(p.control, p.wrist, t), t)
	dx := petBlend(p.control.x-p.start.x, p.wrist.x-p.control.x, t)
	dy := petBlend(p.control.y-p.start.y, p.wrist.y-p.control.y, t)
	d := math.Hypot(dx, dy)
	if d < .1 {
		return mid, p.normal
	}
	return mid, pp(-dy/d, dx/d)
}

// A rigid, shared paw and cuff. Only the sleeve centerline bends; thickness
// follows the same profile at every orientation, without overlapping elbows.
func butlerRightGrip(dst []byte, end petPoint) {
	g := butlerRightSleeve(end)
	const steps = 12
	for _, layer := range []struct {
		extra       float64
		top, bottom petPigment
	}{
		{1.22, butlerSeam, petPigment{122, 74, 100}},
		{0, petPigment{46, 32, 43}, butlerSuit},
	} {
		var contour [2 * (steps + 1)]petPoint
		for i := 0; i <= steps; i++ {
			t := float64(i) / steps
			mid, n := g.section(t)
			r := butlerSleeveRadius(t) + layer.extra
			contour[i] = pp(mid.x+n.x*r, mid.y+n.y*r)
			contour[len(contour)-i-1] = pp(mid.x-n.x*r, mid.y-n.y*r)
		}
		petFillShape(dst, contour[:], layer.top, layer.bottom, 255)
	}
	at := func(t, n float64) petPoint {
		return pp(g.wrist.x+g.tangent.x*t+g.normal.x*n, g.wrist.y+g.tangent.y*t+g.normal.y*n)
	}
	cuff := [4]petPoint{at(-2.7, -butlerCuffRadius), at(.9, -butlerCuffRadius), at(.9, butlerCuffRadius), at(-2.7, butlerCuffRadius)}
	petFillShape(dst, cuff[:], butlerCuff, petPigment{191, 163, 141}, 255)
	// Build the tucked toes in wrist-local coordinates. A broad knuckle
	// ridge, two grooves and the heel replace the round mitten silhouette.
	paw := func(u, v float64) petPoint {
		return pp(end.x+g.tangent.x*u+g.normal.x*v, end.y+g.tangent.y*u+g.normal.y*v)
	}
	outline := []petPoint{paw(-6.4, -5)}
	outline = petCurve(outline, paw(-5.7, -7), paw(-3.1, -9), paw(.9, -8.6))
	outline = petCurve(outline, paw(3.8, -8.6), paw(5.8, -7.0), paw(4.1, -4.4))
	outline = petCurve(outline, paw(6.4, -3.9), paw(7.0, -.6), paw(4.9, .8))
	outline = petCurve(outline, paw(6.3, 1.7), paw(6.0, 5.8), paw(3.6, 7.0))
	outline = petCurve(outline, paw(-.1, 8.5), paw(-4.7, 7.9), paw(-6.3, 5.8))
	outline = petCurve(outline, paw(-7.4, 3.1), paw(-7.1, -2.5), paw(-6.4, -5))
	petFillShape(dst, outline, petPigment{60, 45, 55}, butlerSuit, 255)
	petStroke(dst, outline, .59, butlerSeam, 202)
	for _, v := range []float64{-4.1, .8} {
		petLimb(dst, paw(4.32, v), paw(1.0, v+.48), .62, butlerSeam, 254)
	}
	petLimb(dst, paw(-1.1, -6.3), paw(1.8, -6.6), .52, petPigment{109, 76, 94}, 166)
}
func drawButlerChecklist(dst []byte, m butlerMotion, t float64) {
	if m.check < .01 {
		return
	}
	a := int(255 * m.check)
	for n := 0; n < 2; n++ {
		y := 159. + float64(n)*8
		x := 130. - float64(n)*2
		ink := petPigment{91, 112, 62}
		f := petSmooth((t - .64 - float64(n)*.28) / .27)
		petLimb(dst, pp(x, y), pp(x+2, y+2), .73, ink, int(float64(a)*f))
		petLimb(dst, pp(x+2, y+2), pp(x+6, y-2), .73, ink, int(float64(a)*f))
		petLimb(dst, pp(x+9, y-1), pp(x+19, y-3), .62, petRim, a*2/3)
	}
	f := petSmooth((t - .89) / .27)
	tip := pp(133-2*f+2*math.Sin(t*19), 159+8*f)
	petLimb(dst, tip, pp(tip.x+22, tip.y-16), 1.7, petPigment{113, 69, 79}, a)
	petLimb(dst, pp(tip.x+3, tip.y-2), pp(tip.x+20, tip.y-14), .81, butlerGold, a)
	petLimb(dst, tip, pp(tip.x+2.2, tip.y-1.7), .77, petInk, a)
}
func drawButlerMonocle(dst []byte, m butlerMotion, c petPoint, t float64) {
	if m.glass < .01 {
		return
	}
	a := int(240 * m.glass)
	c.x += 5 * (1 - m.glass)
	c.y += 5 * (1 - m.glass)
	chain := []petPoint{pp(c.x+12, c.y+5)}
	chain = petCurve(chain, pp(c.x+16, c.y+22), pp(155, 148), pp(146, 158))
	petStroke(dst, chain, .9, butlerBrass, a*4/5)
	petOval(dst, c, 12.8, 10.9, petPigment{230, 225, 180}, int(float64(a)*.13))
	rim := make([]petPoint, 25)
	for i := range rim {
		p := float64(i) * 2 * math.Pi / 24
		rim[i] = pp(c.x+12.6*math.Cos(p), c.y+10.7*math.Sin(p))
	}
	petStroke(dst, rim, 1.45, butlerBrass, a)
	petLimb(dst, pp(c.x-7, c.y-4), pp(c.x-3, c.y-7), .65, butlerGold, a)

}
func drawButlerWatch(dst []byte, m butlerMotion, t float64) {
	if m.watch < .01 {
		return
	}
	a := int(255 * m.watch)
	c := pp(155-5*m.watch, 169-25*m.watch)
	chain := []petPoint{pp(145, 177)}
	chain = petCurve(chain, pp(163, 183), pp(163, 164), pp(c.x+3, c.y+10))
	petStroke(dst, chain, 1.02, butlerBrass, a)
	petOval(dst, pp(c.x, c.y-13), 3.1, 2.5, butlerBrass, a)
	petOval(dst, c, 12.8, 12.8, petPigment{107, 62, 71}, a)
	petOval(dst, c, 11.25, 11.25, butlerGold, a)
	petOval(dst, c, 9.8, 9.8, petPigment{255, 243, 212}, a)
	for k := 0; k < 12; k++ {
		f := float64(k) * math.Pi / 6
		x, y := math.Sin(f), math.Cos(f)
		petLimb(dst, pp(c.x+7*x, c.y+7*y), pp(c.x+8.5*x, c.y+8.5*y), .53, butlerBrass, a)
	}
	petLimb(dst, c, pp(c.x-3, c.y-3), 1.02, petRim, a)
	petLimb(dst, c, pp(c.x+4, c.y-4), .70, petRim, a)
	petOval(dst, c, 1.1, 1.1, butlerBrass, a)
}

func mimiChoosePaw(m butlerMotion, t float64, lens petPoint) petPoint {
	rest := petMix(butlerRightRest, pp(146, 183), m.stow)
	if m.tea > .001 {
		m.teaInTransit = false
		c := mimiTeaCup(m, t)
		cup, pot := mimiTeaGripWeights(t)
		p := petMix(rest, butlerTeaPot(m.pour).grip(), pot)
		return petMix(p, pp(c.x+16, c.y+8), cup)
	}
	p := petMix(rest, pp(161-5*m.watch, 173-25*m.watch), m.watch)
	f := petSmooth((t - .89) / .27)
	p = petMix(p, pp(146-2*f+2*math.Sin(t*19), 150+8*f), m.check)
	monocle := m.glass * petSmooth((t-.11)/.36) * (1 - petSmooth((t-.48)/.26))
	p = petMix(p, pp(lens.x+12+5*(1-m.glass), lens.y+8+5*(1-m.glass)), monocle)
	p = petMix(p, pp(110+5*m.tidy, 174-24*m.tidy), m.tidy)
	p = petMix(p, pp(149, 178), m.page)
	return petMix(p, pp(lens.x+13+2*math.Sin((t-.47)*22), lens.y+16+3*math.Sin((t-.47)*22)), m.groom)
}
