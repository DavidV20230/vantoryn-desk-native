package main

import "math"

const (
	petNeutral = iota
	petSmile
	petYawn
	petFocused
	petPleased
	petSleeping
	petLick
	petStartled
)

type petDisplay struct {
	b petBones
	// Features are continuous and expressed in original head units.
	eye, mouth, smile, blush, tongue float64
	note                             float64
	eyeEdit, mouthEdit, gaze         float64
}

func mixPetBones(a, b petBones, t float64) petBones {
	return petBones{petMix(a.face, b.face, t), petMix(a.hip, b.hip, t), petMix(a.chest, b.chest, t), petMix(a.fore, b.fore, t), petMix(a.other, b.other, t), petMix(a.hind, b.hind, t), petMix(a.back, b.back, t), petMix(a.tail, b.tail, t), petBlend(a.scale, b.scale, t), petBlend(a.tilt, b.tilt, t)}
}
func mixPetDisplay(a, b petDisplay, t float64) petDisplay {
	return petDisplay{mixPetBones(a.b, b.b, t), petBlend(a.eye, b.eye, t), petBlend(a.mouth, b.mouth, t), petBlend(a.smile, b.smile, t), petBlend(a.blush, b.blush, t), petBlend(a.tongue, b.tongue, t), petBlend(a.note, b.note, t), petBlend(a.eyeEdit, b.eyeEdit, t), petBlend(a.mouthEdit, b.mouthEdit, t), petBlend(a.gaze, b.gaze, t)}
}
func petFace(kind int) (eye, mouth, smile, blush, tongue float64) {
	switch kind {
	case petYawn:
		return 2, 10, .04, 0, .2
	case petFocused:
		return 14, 0, 0, 0, 0
	case petPleased:
		return 1.3, 0, .30, 0, 0
	case petSleeping:
		return 0, 0, .2, 0, 0
	case petLick:
		return 7, 3, .6, .4, 1
	case petStartled:
		return 15, 5, .1, 0, 0
	}
	return 9, 0, .30, 0, 0
}
func petDisplayFor(z petPose) petDisplay {
	f := float64(z.formAlpha) / 255
	kind := z.form
	t := float64(z.phase) / 1024
	from := petArtPose(petIdle, t, float64(z.twist), float64(z.dy))
	alt := petArtPose(kind, t, float64(z.twist), float64(z.dy))
	b := mixPetBones(from, alt, f)
	switch kind {
	case petIdle, petWave, petGroom:
		b.other.x = max(b.other.x, b.fore.x+22)
	}
	if z.fx == 1 || z.expression == petStartled && kind == 0 {
		lift := float64(z.dy) * .72
		b.face.y += lift * .38
		b.hip.y += lift
		b.chest.y += lift
		b.fore.y += lift
		b.other.y += lift
		b.hind.y += lift
		b.back.y += lift
		b.tail.y += lift
	}
	// Keep paws separated enough to read as four shapes when they are grounded.
	b.hind.x = max(b.hind.x, b.back.x+22)
	if kind != petGroom {
		b.fore.x = min(b.fore.x, b.other.x-15)
	}
	eye, mouth, smile, blush, tongue := petFace(petNeutral)
	e, m, s, h, l := petFace(z.expression)
	weight := float64(z.expressionAlpha) / 255
	eye = petBlend(eye, e, weight)
	mouth = petBlend(mouth, m, weight)
	smile = petBlend(smile, s, weight)
	blush = petBlend(blush, h, weight)
	tongue = petBlend(tongue, l, weight)
	eye *= 1 - float64(z.blink)*.24
	eyeEdit := max(weight, float64(z.blink)/4)
	mouthEdit := weight
	note := 1 - f
	if kind == petNotebook {
		note = 1
	}
	return petDisplay{b, eye, mouth, smile, blush, tongue, note, eyeEdit, mouthEdit, max(-4., min(4., float64(z.twist)*.5))}
}

func drawMimiFeatures(dst []byte, d petDisplay) {
	b := d.b
	sn, cs := math.Sincos(b.tilt)
	loc := func(x, y float64) petPoint {
		cheek := petSmooth((y-41)/27) * (1 - petSmooth((y-92)/19))
		dx, dy := (x-87)*b.scale*(1+.105*cheek), (y-55)*b.scale
		return pp(b.face.x+cs*dx-sn*dy, b.face.y+sn*dx+cs*dy)
	}
	mark := func(x, y, rx, ry float64, c petPigment, a int) { petOval(dst, loc(x, y), rx*b.scale, ry*b.scale, c, a) }
	line := func(x, y, u, v, w float64, c petPigment, a int) { petLimb(dst, loc(x, y), loc(u, v), w*b.scale, c, a) }
	shadow := petPigment{29, 23, 27}
	open := petSmooth((d.eye - 1.5) / 4)
	e := int(255 * d.eyeEdit)
	if e > 0 {
		// Character's original slanted eye, not a floating oval.
		sy := max(.7, d.eye*.65)
		xy := []petPoint{loc(47, 71)}
		xy = petCurve(xy, loc(59, 73-sy*.24), loc(75, 74-sy*.56), loc(85, 75))
		xy = petCurve(xy, loc(75, 75+sy*.83), loc(59, 75+sy), xy[0])
		petFillShape(dst, xy, petPigment{231, 231, 147}, petLime, int(float64(e)*open))
		pupilX := 67 + d.gaze
		mark(pupilX, 75+sy*.19, 2.5, max(.7, sy*.55), shadow, int(float64(e)*open))
		if d.eye > 11 {
			mark(pupilX-2.5, 74, 1.4, 1.1, petCream, int(float64(e)*open*.85))
		}
		if open < 1 {
			arc := []petPoint{loc(49, 74)}
			arc = petCurve(arc, loc(57, 77+d.smile*1.8), loc(70, 78+d.smile*1.8), loc(82, 75))
			petStroke(dst, arc, .84*b.scale, petPigment{201, 205, 125}, int(float64(e)*(1-open)))
		}
	}
	m := int(255 * d.mouthEdit)
	if m > 0 {
		mark(98, 85, 2.5, 1.3, petCream, m)
		f := petSmooth(d.mouth / 5)
		if f > 0 {
			mark(98, 91, 3.2+d.mouth*.2, max(.55, d.mouth*.53), petPigment{125, 63, 77}, int(float64(m)*f))
			mark(98, 90.6, 2.8+d.mouth*.15, max(.5, d.mouth*.43), petPigment{64, 30, 43}, int(float64(m)*f))
			if d.tongue > .11 {
				mark(98, 92+d.tongue, 2.3, 1+d.tongue*1.4, petPink, int(float64(m)*d.tongue))
			}
		}
		if f < 1 {
			a := int(float64(m) * (1 - f))
			arc := []petPoint{loc(92, 91-d.smile*2)}
			arc = petCurve(arc, loc(94, 94), loc(96, 94), loc(98, 90))
			arc = petCurve(arc, loc(100, 94), loc(102, 94), loc(104, 91-d.smile*2))
			petStroke(dst, arc, .67*b.scale, petCream, a)
			line(98, 86, 98, 90, .66, petCream, a)
		}
	}
	blush := max(.39, d.blush)
	for _, x := range []float64{51, 119} {
		mark(x, 90, 7.7, 3.8, petPink, int(blush*90))
		for k := -1; k <= 1; k++ {
			q := x + float64(k*3)
			line(q-1, 89, q+1, 91, .49, petPink, int(blush*105))
		}
	}

}

func drawMimiNote(dst []byte, b petBones, e float64) {
	if e <= .03 {
		return
	}
	x := b.other.x + 22 + (1-e)*12
	y := b.other.y - 17 + 8*(1-e)
	a := int(petSmooth(e) * 255)
	for row := -9; row <= 10; row++ {
		shift := -float64(row) * .27
		petLimb(dst, pp(x-10+shift, y+float64(row)), pp(x+11+shift, y+float64(row)), 1.1, petCream, a)
	}
	for i := 0; i < 3; i++ {
		yy := y - 4 + float64(i*4)
		petLimb(dst, pp(x-6, yy), pp(x+5, yy), .55, petRim, a*3/4)
	}
}
