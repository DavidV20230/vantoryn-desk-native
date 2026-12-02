package main

import "math"

var mimiFur = petPigment{35, 28, 35}
var mimiFurLit = petPigment{60, 42, 57}
var mimiFurFar = petPigment{39, 30, 35}
var mimiEdge = petPigment{132, 80, 106}

func petBodySilhouette(dst []byte, b petBones, z petPose) {
	c, h := b.chest, b.hip
	full := float64(z.formAlpha) / 255
	sleeping := 0.
	if z.form == petNap {
		sleeping = full
	}
	stretch := max(0., min(1., (c.y-h.y)/20))
	tuck := max(sleeping, stretch*.36)
	// A single tail with a soft tip and taper, rooted at the back of the haunch.
	root := pp(h.x+13, h.y-1)
	tip := b.tail
	midX := max(root.x+20, tip.x+4)
	curve := [21]petPoint{}
	for i := range curve {
		t := float64(i) / float64(len(curve)-1)
		curve[i] = petCubic(root, pp(midX, h.y+14-16*tuck), pp(midX+12, tip.y-6), tip, t)
	}
	for layer := 0; layer < 2; layer++ {
		for i := 1; i < len(curve); i++ {
			r := petBlend(6.6, 3.3, float64(i)/20)
			col := mimiFur
			if layer == 0 {
				r += .95
				col = mimiEdge
			}
			petLimb(dst, curve[i-1], curve[i], r, col, 255)
		}
	}

	// Each leg is a continuous contour that widens toward its shoulder/haunch.
	leg := func(start, to petPoint, front, far bool, overlap bool) {
		dx, dy := to.x-start.x, to.y-start.y
		length := max(1., math.Hypot(dx, dy))
		n := pp(-dy/length, dx/length)
		if n.x < 0 {
			n.x = -n.x
			n.y = -n.y
		}
		side := func(a petPoint, r float64) petPoint { return pp(a.x+n.x*r, a.y+n.y*r) }
		bend := petMix(start, to, .51)
		if front {
			bend.x += 2.9
		} else {
			bend.x -= 5.3
		}
		bend.y += tuck * 1.7
		w0, w1, paw := 11.6, 7.6, 10.3
		fur := mimiFur
		if far {
			w0, w1, paw = 9.9, 6.6, 8.2
			fur = mimiFurFar
		}
		if !front {
			w0 += 2
		}
		topR := side(start, w0)
		path := []petPoint{topR}
		path = petCurve(path, side(petMix(start, bend, .33), w0), side(bend, w1), pp(to.x+paw, to.y-1))
		path = petCurve(path, pp(to.x+paw+1, to.y+5), pp(to.x+paw*.57, to.y+8.4), pp(to.x-1, to.y+7.5))
		path = petCurve(path, pp(to.x-paw*.70, to.y+7), pp(to.x-paw, to.y+4), pp(to.x-paw, to.y))
		path = petCurve(path, side(bend, -w1), side(petMix(start, bend, .35), -w0*.92), side(start, -w0))
		path = petCurve(path, side(start, -w0*.5), side(start, w0*.35), topR)
		petFillShape(dst, path, petTint(fur, mimiFurLit, .23), fur, 255)
		// Fill the rounded toe cap at the actual joint even when the leg
		// points back toward the chest during grooming.
		petOval(dst, pp(to.x, to.y+1.7), paw-.9, 4.7, fur, 255)
		// Root seams are never stroked. Only the paw and outside of the leg read.
		if overlap {
			petStroke(dst, path[10:len(path)-17], .83, mimiEdge, 171)
		} else {
			petStroke(dst, path[1:len(path)-11], .78, mimiEdge, 207)
		}
		if front && !far && dy < -13 {
			petOval(dst, pp(to.x-.3, to.y+1.2), 3.3, 2.1, petPink, 128)
			for i := -1; i <= 1; i++ {
				petOval(dst, pp(to.x+float64(i*3), to.y-1.7), .98, .76, petPink, 133)
			}
		} else if !far {
			petLimb(dst, pp(to.x-3, to.y+4), pp(to.x-3.4, to.y+5.3), .45, mimiEdge, 132)
		}
	}

	leg(pp(c.x+5, c.y+5), b.other, true, true, false)
	leg(pp(h.x-5, h.y+1), b.back, false, true, false)
	leg(pp(h.x+6, h.y+1), b.hind, false, false, false)
	shoulder := pp(c.x-9, c.y+8)
	raised := b.fore.y < shoulder.y-13
	if !raised {
		leg(shoulder, b.fore, true, false, false)
	}

	// Merge head/neck into the same silhouette. Use the rump as mass rather than a
	// round oval attached behind a thin neck.
	neck := petMix(b.face, c, .68)
	left := pp(neck.x-18, neck.y-5)
	body := []petPoint{left}
	body = petCurve(body, pp(neck.x-12, neck.y-20), pp(neck.x+9, neck.y-22), pp(neck.x+20, neck.y-9))
	body = petCurve(body, pp(c.x+25, c.y-11), pp(h.x+5, h.y-26+11*tuck), pp(h.x+16, h.y-13+7*tuck))
	body = petCurve(body, pp(h.x+31, h.y-3), pp(h.x+28, h.y+14-6*tuck), pp(h.x+14, h.y+18-7*tuck))
	body = petCurve(body, pp(h.x+5, h.y+21-8*tuck), pp(h.x-11, h.y+15-6*tuck), pp(c.x+10, c.y+23-7*tuck))
	body = petCurve(body, pp(c.x-2, c.y+26-7*tuck), pp(c.x-21, c.y+17), pp(c.x-22, c.y+3))
	body = petCurve(body, pp(c.x-24, c.y-7), pp(neck.x-21, neck.y+4), left)
	petFillShape(dst, body, mimiFurLit, mimiFur, 255)
	petStroke(dst, body[13:], .79, mimiEdge, 206)
	// A small chest brush stroke replaces the plastic circular shoulder joint.
	if raised {
		a := pp(shoulder.x-2, shoulder.y-3)
		leg(a, b.fore, true, false, true)
	}
	chestLine := []petPoint{pp(c.x-15, c.y-4)}
	chestLine = petCurve(chestLine, pp(c.x-8, c.y-3), pp(c.x-8, c.y+5), pp(c.x-6, c.y+10))
	petStroke(dst, chestLine, .84, petPigment{75, 50, 60}, 112)
}
