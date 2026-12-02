package main

import "math"

type petPoint struct{ x, y float64 }
type petPigment struct{ r, g, b int }

var petInk = petPigment{32, 25, 33}
var petRim = petPigment{115, 65, 88}
var petVelvet = petPigment{48, 34, 44}
var petCream = petPigment{248, 226, 185}
var petLime = petPigment{207, 215, 113}
var petPink = petPigment{227, 151, 172}

type petBones struct {
	face, hip, chest, fore, other, hind, back, tail petPoint
	scale, tilt                                     float64
}

func pp(x, y float64) petPoint         { return petPoint{x, y} }
func petSmooth(t float64) float64      { t = max(0., min(1., t)); return t * t * (3 - 2*t) }
func petBlend(a, b, t float64) float64 { return a + (b-a)*t }
func petMix(a, b petPoint, t float64) petPoint {
	return pp(petBlend(a.x, b.x, t), petBlend(a.y, b.y, t))
}

var petFullSit = petBones{pp(104, 103), pp(132, 178), pp(106, 164), pp(85, 195), pp(109, 198), pp(156, 199), pp(134, 202), pp(180, 181), .95, -.03}

func petArtPose(kind int, t, wx, wy float64) petBones {
	b := petFullSit
	ease := func(from, to float64) float64 { return petSmooth((t - from) / (to - from)) }
	bell := func(a, c, d, e float64) float64 { return ease(a, c) * (1 - ease(d, e)) }
	switch kind {
	case petStretch:
		lean := bell(.06, .62, 1.19, 1.99)
		b.face = pp(104-28*lean, 103+26*lean)
		b.chest = pp(106-21*lean, 164+13*lean)
		b.hip = pp(132+16*lean, 178-17*lean)
		reach := bell(.15, .67, 1.20, 2.01)
		b.fore = pp(85-24*reach, 195)
		b.other = pp(109-22*reach, 198)
		b.tail = pp(180+12*lean, 181-33*lean)
		b.tilt -= .13 * lean
	case petNap:
		b = petBones{pp(79, 149), pp(140, 185), pp(103, 187), pp(67, 198), pp(92, 202), pp(162, 200), pp(138, 202), pp(164, 197), .91, -.12}
		breath := .65 * math.Sin(t*2.7)
		b.chest.y += breath
		b.hip.y += breath * .65
		b.face.y += breath * .42
	case petWave:
		shift := bell(.07, .37, 1.21, 1.63)
		lift := bell(.27, .65, 1.03, 1.49)
		tap := bell(.55, .73, .80, .99)
		b.face.x += 6 * shift
		b.face.y += 2*shift - 3*tap
		b.tilt += .11 * shift
		b.chest.x += 6 * shift
		b.hip.x += 3 * shift
		b.fore = pp(85-18*lift-7*tap, 195-64*lift-4*tap)
		b.tail.x += 7 * shift
		b.tail.y -= 7 * lift
	case petPounce:
		preload := bell(.10, .51, .59, .78)
		flight := max(0., min(1., (t-.63)/.49))
		arc := 4 * flight * (1 - flight)
		land := bell(1.05, 1.22, 1.29, 1.60)
		dx := -25*ease(.64, 1.16) + 25*ease(1.58, 2.02)
		b.face = pp(104+dx-8*preload, 103+11*preload-18*arc+8*land)
		b.chest = pp(106+dx-6*preload, 164+9*preload-23*arc+7*land)
		b.hip = pp(132+dx+7*preload, 178-26*arc+4*land)
		b.fore = pp(85+dx-12*arc, 195-36*arc)
		b.other = pp(109+dx-10*arc, 198-31*arc)
		b.hind = pp(156+dx+9*arc, 199-23*arc)
		b.back = pp(134+dx+9*arc, 202-27*arc)
		b.tail = pp(180+dx+8*arc, 181-22*arc-16*preload)
		if t >= 1.54 {
			step := func(start, end float64) float64 { return 25 * ease(start, end) }
			up := func(start, end float64) float64 { return 6 * math.Sin(math.Pi*max(0., min(1., (t-start)/(end-start)))) }
			b.fore = pp(60+step(1.59, 1.83), 195-up(1.59, 1.83))
			b.back = pp(109+step(1.59, 1.83), 202-up(1.59, 1.83))
			b.other = pp(84+step(1.77, 2.02), 198-up(1.77, 2.02))
			b.hind = pp(131+step(1.77, 2.02), 199-up(1.77, 2.02))
		}
		b.tilt -= .13*preload + .08*arc
	case petGroom:
		lift := bell(.10, .48, 1.21, 1.68)
		lick := math.Sin(max(0., t-.47)*12) * bell(.44, .60, 1.17, 1.37)
		b.fore = pp(85+8*lift, 195-59*lift+1.2*lick)
		b.face = pp(104-7*lift, 103+15*lift+1.8*lick)
		b.chest.x += 2 * lift
		b.hip.y += 1.5 * lift
		b.tilt += .17 * lift
		b.tail.x -= 3 * lift
	case petNotebook:
		down := bell(.09, .46, .94, 1.36)
		b.face.x += 10 * down
		b.face.y += 7 * down
		b.tilt += .107 * down
		b.chest.x += 2 * down
		b.tail.x -= 4 * down
	default:
		breath := math.Sin(t * 2.5)
		b.face.y += .7 * breath
		b.chest.y += .9 * breath
	}
	b.face.x += wx * .42
	b.face.y += wy * .58
	b.tail.y += 2.5 * math.Sin(t*2.1+.62)
	return b
}

func petRGBA(dst []byte, x, y int, r, g, b, a int) {
	if x < 0 || x >= petSize || y < 0 || y >= petSize || a <= 0 {
		return
	}
	i := (y*petSize + x) * 4
	k := 255 - a
	dst[i] = byte(min(255, b+int(dst[i])*k/255))
	dst[i+1] = byte(min(255, g+int(dst[i+1])*k/255))
	dst[i+2] = byte(min(255, r+int(dst[i+2])*k/255))
	dst[i+3] = byte(min(255, a+int(dst[i+3])*k/255))
}
func petPlot(dst []byte, x, y int, c petPigment, a int) {
	petRGBA(dst, x, y, c.r*a/255, c.g*a/255, c.b*a/255, a)
}
func petOval(dst []byte, c petPoint, rx, ry float64, color petPigment, a int) {
	if rx <= 0 || ry <= 0 {
		return
	}
	for y := int(c.y-ry) - 1; y <= int(c.y+ry)+1; y++ {
		for x := int(c.x-rx) - 1; x <= int(c.x+rx)+1; x++ {
			d := math.Hypot((float64(x)-c.x)/rx, (float64(y)-c.y)/ry)
			m := max(0., min(1., (1-d)*min(rx, ry)+.5))
			if m > 0 {
				petPlot(dst, x, y, color, int(float64(a)*m))
			}
		}
	}
}
func petLimb(dst []byte, p, q petPoint, width float64, c petPigment, a int) {
	dx, dy := q.x-p.x, q.y-p.y
	l := dx*dx + dy*dy
	for y := int(min(p.y, q.y)-width) - 1; y <= int(max(p.y, q.y)+width)+1; y++ {
		for x := int(min(p.x, q.x)-width) - 1; x <= int(max(p.x, q.x)+width)+1; x++ {
			px, py := float64(x)-p.x, float64(y)-p.y
			t := 0.
			if l > 0 {
				t = max(0., min(1., (px*dx+py*dy)/l))
			}
			m := max(0., min(1., width+.5-math.Hypot(px-t*dx, py-t*dy)))
			if m > 0 {
				petPlot(dst, x, y, c, int(float64(a)*m))
			}
		}
	}
}

func renderPetBones(dst []byte, art *mimiPetArt, z petPose, d petDisplay) {
	const a = 255
	b := d.b
	petBodySilhouette(dst, b, z)
	collar := petMix(b.face, b.chest, .76)
	collar.y += 8
	band := []petPoint{pp(collar.x-16, collar.y-3)}
	band = petCurve(band, pp(collar.x-6, collar.y+4), pp(collar.x+5, collar.y+5), pp(collar.x+15, collar.y-2))
	band = petCurve(band, pp(collar.x+8, collar.y+10), pp(collar.x-7, collar.y+11), band[0])
	petFillShape(dst, band, petCream, petPigment{177, 154, 116}, 255)
	tie := pp(collar.x-1, collar.y+6)
	left := []petPoint{tie, pp(tie.x-11, tie.y+13), pp(tie.x-4, tie.y+17), pp(tie.x+1, tie.y+3)}
	right := []petPoint{tie, pp(tie.x+7, tie.y+14), pp(tie.x+11, tie.y+10), pp(tie.x+3, tie.y+1)}
	petFillShape(dst, left, petLime, petPigment{158, 166, 84}, 255)
	petFillShape(dst, right, petLime, petPigment{168, 176, 86}, 255)
	petOval(dst, tie, 3.6, 2.5, petLime, 255)
	drawMimiHead(dst, art, d, a)
	drawMimiFeatures(dst, d)
	drawMimiNote(dst, b, d.note)
	if z.fx == 3 {
		cx, cy := b.face.x+63, b.face.y-15-float64(z.step)
		petOval(dst, pp(cx-3, cy), 4, 4, petPink, 255)
		petOval(dst, pp(cx+3, cy), 4, 4, petPink, 255)
		for i := 0; i < 8; i++ {
			petLimb(dst, pp(cx-float64(8-i), cy+float64(i)), pp(cx+float64(8-i), cy+float64(i)), .7, petPink, 255)
		}
	}
	if z.fx == 1 || z.fx == 2 {
		cx, cy := b.face.x+64, b.face.y-25-float64(z.step)
		petLimb(dst, pp(cx-6, cy), pp(cx+6, cy), 1, petLime, 255)
		petLimb(dst, pp(cx, cy-6), pp(cx, cy+6), 1, petLime, 255)
	}
	if z.form == petWave && z.formAlpha > 150 {
		for i := 0; i < 3; i++ {
			x := b.fore.x - 14 - float64(i*5)
			y := b.fore.y - 11 - float64((z.phase/100+i)%5*2)
			petLimb(dst, pp(x, y), pp(x-4, y-4), 1.6, petLime, a)
		}
	}
	if z.form == petPounce {
		t := float64(z.phase) / 1024
		alpha := int(220 * petSmooth(t/.28) * (1 - petSmooth((t-1.70)/.31)))
		dx := 18 * petSmooth((t-1.12)/.5)
		petOval(dst, pp(46-dx, 200-3*math.Sin(math.Pi*petSmooth((t-1.10)/.58))), 4, 4, petLime, alpha)
	}
	if z.form == petNap && z.formAlpha > 160 {
		zz := b.face.x + 55
		yy := b.face.y - 43 - float64((z.phase/100)%11)
		for i := 0; i < 2; i++ {
			x, y := zz+float64(i*15), yy-float64(i*14)
			p, q, r, s := pp(x, y), pp(x+8, y), pp(x, y+8), pp(x+8, y+8)
			petLimb(dst, p, q, 1, petCream, a)
			petLimb(dst, q, r, 1, petCream, a)
			petLimb(dst, r, s, 1, petCream, a)
		}
	}
}

func drawMimiHead(dst []byte, art *mimiPetArt, d petDisplay, a int) {
	const centerX, centerY = 87., 55.
	b := d.b
	data := art.eyes[0]
	sn, cs := math.Sincos(b.tilt)
	for y := max(0, int(b.face.y-70)); y < min(petSize, int(b.face.y+73)); y++ {
		for x := max(0, int(b.face.x-90)); x < min(petSize, int(b.face.x+90)); x++ {
			xx, yy := (float64(x)-b.face.x)/b.scale, (float64(y)-b.face.y)/b.scale
			sx, sy := cs*xx+sn*yy+centerX, -sn*xx+cs*yy+centerY
			// Round the cheeks without replacing the original head, star or linework.
			cheek := petSmooth((sy-41)/27) * (1 - petSmooth((sy-92)/19))
			sx = centerX + (sx-centerX)/(1+.105*cheek)
			// Make the ears a little rounder and let them follow attention.
			ear := 1 - petSmooth((sy-12)/33)
			sx -= (d.gaze*.61 + d.blush*1.5) * ear
			sy -= 3.6 * ear
			ix, iy := int(math.Floor(sx)), int(math.Floor(sy))
			if ix < 0 || ix >= petSide-1 || iy < 0 || iy >= 113 {
				continue
			}
			k := (iy*petSide + ix) * 4
			if data[k+3]|data[k+7]|data[k+petSide*4+3]|data[k+petSide*4+7] == 0 {
				continue
			}
			fx, fy := sx-float64(ix), sy-float64(iy)
			opacity := float64(a) * min(1., max(0., (114-sy)/5)) / 255
			comp := func(j int) int {
				AA, BB, CC, DD := float64(data[k+j]), float64(data[k+4+j]), float64(data[k+petSide*4+j]), float64(data[k+petSide*4+4+j])
				return int(math.Round(petBlend(petBlend(AA, BB, fx), petBlend(CC, DD, fx), fy) * opacity))
			}
			r, g, bl, alpha := comp(2), comp(1), comp(0), comp(3)
			// Recolor only the original ink/eye pigment underneath the expression.
			// Texture and unlit fur are untouched; there is no rectangular face patch.
			if sx >= 43 && sx <= 88 && sy >= 67 && sy <= 84 && g > bl+24 && g > 70 {
				w := d.eyeEdit
				r = int(petBlend(float64(r), float64(alpha)*31/255, w))
				g = int(petBlend(float64(g), float64(alpha)*24/255, w))
				bl = int(petBlend(float64(bl), float64(alpha)*28/255, w))
			} else if sx >= 89 && sx <= 106 && sy >= 82 && sy <= 96 && r > 85 && g > 65 {
				w := d.mouthEdit
				r = int(petBlend(float64(r), float64(alpha)*31/255, w))
				g = int(petBlend(float64(g), float64(alpha)*24/255, w))
				bl = int(petBlend(float64(bl), float64(alpha)*28/255, w))
			}
			petRGBA(dst, x, y, r, g, bl, alpha)
		}
	}
}
