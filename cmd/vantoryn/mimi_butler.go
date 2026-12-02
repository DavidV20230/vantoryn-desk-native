package main

import (
	"math"
	"time"
)

type butlerMotion struct {
	lean, nod, bob, blink, cheek, tea, sip, page, tidy, yawn, stow, pour, check, glass, watch, groom, pawBlend float64
	pawFrom                                                                                                    petPoint
	yaw                                                                                                        float64
	teaShift                                                                                                   petPoint
	teaInTransit                                                                                               bool
	face                                                                                                       mimiFaceBlend
}

func butlerPose(z petPose) butlerMotion {
	t := float64(z.phase) / 1024
	act := float64(z.formAlpha) / 255
	ease := func(a, b float64) float64 { return petSmooth((t - a) / (b - a)) }
	r := butlerMotion{lean: float64(z.twist) * .57, bob: .85*math.Sin(t*(2*math.Pi/3)) + float64(z.dy)*.37, blink: float64(z.blink), cheek: 0}
	switch z.form {
	case petFaceProud, petFacePuzzled, petFaceSurprised, petFaceRelaxed:
		r.face = mimiExpression(z.form-petFaceProud, ease(.05, .30)*(1-ease(1.10, 1.5)))
		r.nod += 2*r.face[faceProud] - 4*r.face[faceSurprised]
		r.yaw += .27 * r.face[facePuzzled]
	case petInspectNote:
		hold := ease(.12, .53) * (1 - ease(1.97, 2.31))
		scan := ease(.64, 1.10) * (1 - ease(1.83, 2.16))
		r.nod += 9*hold - 2.3*scan
		r.lean += 3 * hold
		r.yaw = -.41*hold + .74*scan
		r.page = ease(.51, .84) * (1 - ease(1.38, 1.82))
		r.blink = max(r.blink, 1.6*hold)
	case petConfirmNote:
		first := ease(.16, .34) * (1 - ease(.41, .59))
		second := ease(.57, .80) * (1 - ease(.93, 1.14))
		lift := ease(1.02, 1.22) * (1 - ease(1.34, 1.58))
		r.nod += 5*first + 8.5*second - 3*lift
		r.cheek = .5 * lift
		r.blink = max(r.blink, 2.7*second)
	case petLookAround, petListen:
		r = mimiAttentionPose(r, time.Duration(z.phase)*time.Second/1024, z.form)
	case petEarGroom:
		r.stow = ease(.04, .42) * (1 - ease(1.55, 1.94))
		r.groom = act * ease(.31, .61) * (1 - ease(1.27, 1.68))
		r.lean += 4.5 * r.groom
		r.nod += 3.5 * r.groom
		r.blink = max(r.blink, 3.25*r.groom)
	case petButlerBow:
		f := act * ease(.12, .58) * (1 - ease(.79, 1.39))
		r.nod += 12 * f
		r.blink = max(r.blink, 3.8*f)
	case petSlowBlink:
		f := ease(.20, .59) * (1 - ease(.85, 1.36))
		r.blink = max(r.blink, 3.95*f)
		r.nod += 4 * f
		r.cheek = .48 * f
	case petTea:
		r.stow = ease(.02, .40) * (1 - ease(4.16, 4.57))
		r.tea = ease(.48, .73) * (1 - ease(3.93, 4.13))
		r.pour = ease(.72, 1.18) * (1 - ease(1.75, 2.02))
		r.sip = ease(2.12, 2.75) * (1 - ease(3.32, 3.95))
		contact := ease(2.57, 2.95) * (1 - ease(3.25, 3.61))
		r.nod = 5*contact + 3*r.pour
		r.lean += -4*contact + 3*r.pour
		r.blink = max(r.blink, 3.8*contact)
	case petChecklist:
		r.check = act * ease(.18, .52) * (1 - ease(1.83, 2.10))
		r.nod = 7 * r.check
		r.lean += 7 * r.check
		r.blink = max(r.blink, 1.7*r.check)
	case petMonocle:
		r.glass = act * ease(.11, .45) * (1 - ease(1.85, 2.13))
		r.nod = 4*r.glass + 2*ease(.64, 1.03)*(1-ease(1.52, 1.83))
		r.lean += 5 * r.glass
		r.blink = max(r.blink, 1.1*r.glass)
	case petWatch:
		r.stow = ease(.03, .34) * (1 - ease(2.16, 2.44))
		r.watch = act * ease(.38, .80) * (1 - ease(1.73, 2.09))
		r.nod = 5 * r.watch
		r.lean += 5 * r.watch
		r.blink = max(r.blink, 1.4*r.watch)
	case petTidy:
		r.tidy = act * ease(.16, .54) * (1 - ease(1.06, 1.46))
		r.nod = 5 * r.tidy
		r.lean -= 2 * r.tidy
		r.cheek = .40 * r.tidy
	case petYawnButler:
		r.yawn = act * ease(.16, .56) * (1 - ease(.94, 1.48))
		r.blink = max(r.blink, 3.9*r.yawn)
		r.nod -= 3.5 * r.yawn
	case petStretch:
		r.nod = 11 * act * ease(.15, .74) * (1 - ease(1.16, 1.91))
		r.blink = max(r.blink, r.nod*.26)
	case petNotebook:
		hold := ease(.06, .45) * (1 - ease(.98, 1.35))
		r.nod = 7 * hold
		r.page = ease(.43, .81) * (1 - ease(.91, 1.32))
		r.lean += 9 * hold
		r.blink = max(r.blink, 2*hold)
	case petNap:
		r.nod = 8 * act
		r.lean = -3 * act
		r.blink = max(r.blink, 4*act)
	case petGroom:
		r.cheek = act
	}
	if r.face.weight() == 0 && r.yawn < .04 {
		w := float64(z.expressionAlpha) / 255
		switch z.expression {
		case petStartled:
			r.face = mimiExpression(faceSurprised, w)
		case petPleased:
			r.blink = max(r.blink, 3.5*w)
		case petSleeping:
			r.face = mimiExpression(faceRelaxed, w)
		}
		if z.form == petInspectNote {
			r.face = mimiExpression(facePuzzled, ease(.40, .7)*(1-ease(1.5, 2.17))*.69)
		}
	}
	return r
}
func mixButler(a, b butlerMotion, u float64) butlerMotion {
	q := func(l, r float64) float64 { return petBlend(l, r, u) }
	return butlerMotion{q(a.lean, b.lean), q(a.nod, b.nod), q(a.bob, b.bob), q(a.blink, b.blink), q(a.cheek, b.cheek), q(a.tea, b.tea), q(a.sip, b.sip), q(a.page, b.page), q(a.tidy, b.tidy), q(a.yawn, b.yawn), q(a.stow, b.stow), q(a.pour, b.pour), q(a.check, b.check), q(a.glass, b.glass), q(a.watch, b.watch), q(a.groom, b.groom), 0, petPoint{}, q(a.yaw, b.yaw), petPoint{}, false, mimiBlendFace(a.face, b.face, u)}
}

func renderMimiButler(dst []byte, art *mimiPetArt, z petPose, m butlerMotion) {
	clear(dst)
	if art == nil {
		return
	}
	// Rebuild the full original waist-up artwork as a single textured surface.
	// The lower jacket stays anchored; only the head bends and the chest breathes.
	bx := 24.
	by := 24.
	scale := .99
	if m.stow > .001 {
		drawStowedJacket(dst, m.stow)
	}
	eye := max(0., min(4., m.blink))
	e0, e1 := int(eye), min(4, int(eye)+1)
	frac := eye - float64(e0)
	a, b := art.eyes[e0], art.eyes[e1]
	faceWeight := m.face.weight()
	eyeMask := petSmooth(faceWeight / .54)
	mouthMask := petSmooth(mimiMuzzleFor(m).style / .54)
	shift := func(y float64) (float64, float64) {
		upper := 1 - petSmooth((y-77)/57)
		return m.lean * upper, (m.nod*upper + m.bob*(1-petSmooth((y-100)/80)))
	}
	t := float64(z.phase) / 1024
	gx, gy := shift(76)
	lens := pp(bx+mimiProjectX(113.5, 76, m.yaw)*scale+gx, by+76*scale+gy)
	paw := mimiRenderedPaw(m, t, lens)
	hideOld := 1 - m.stow
	for y := 12; y < 217; y++ {
		yf := (float64(y) - by) / scale
		_, lift := shift(yf)
		v := (float64(y) - by - lift) / scale
		iy := int(math.Floor(v))
		if iy < 0 || iy >= petSide-1 {
			continue
		}
		fy := v - float64(iy)
		lean, _ := shift(v)
		axis, left, right := mimiYawRow(v, m.yaw)
		invL, invR := 1/left, 1/right
		for x := 7; x < 219; x++ {
			flat := (float64(x) - bx - lean) / scale
			u := mimiFacePivot + (flat-axis)*invR
			if flat < axis {
				u = mimiFacePivot + (flat-axis)*invL
			}
			if m.tidy > .01 {
				knot := petSmooth((v-106)/18) * (1 - petSmooth((v-150)/28))
				side := petSmooth((u-68)/14) * (1 - petSmooth((u-101)/14))
				u -= m.tidy * 4 * knot * side
			}
			ix := int(math.Floor(u))
			if ix < 0 || ix >= petSide-1 {
				continue
			}
			fx := u - float64(ix)
			k := (iy*petSide + ix) * 4
			s := petSide * 4
			if a[k+3]|a[k+7]|a[k+s+3]|a[k+s+7] == 0 {
				continue
			}
			out := (y*petSize + x) * 4
			edit := ix >= 43 && ix <= 88 && iy >= 66 && iy <= 88 && frac > 0
			var colors [4]int
			for ch := 0; ch < 4; ch++ {
				blend := func(d []byte) float64 {
					return petBlend(petBlend(float64(d[k+ch]), float64(d[k+ch+4]), fx), petBlend(float64(d[k+ch+s]), float64(d[k+ch+s+4]), fx), fy)
				}
				v := blend(a)
				if edit && ch < 3 {
					v = petBlend(v, blend(b), frac)
				}
				if ch < 3 && (eyeMask > .01 || mouthMask > .01) {
					isEye := u >= 43 && u <= 87 && iy >= 66 && iy <= 87 && a[k+1] > 52 && int(a[k+1])-int(a[k]) > 17
					isMouth := u >= 89 && u <= 107 && iy >= 87 && iy <= 96 && a[k+2] > 67 && a[k+1] > 50
					if isEye {
						v = petBlend(v, float64(a[k+3])*.088, eyeMask)
					}
					if isMouth {
						v = petBlend(v, float64(a[k+3])*.088, mouthMask)
					}
				}
				colors[ch] = int(v + .5)
			}
			// The illustration already holds a paper in one drawn paw.
			// Replace that paw with the same rendered paw used by every pose.
			if hideOld > .002 && u > 103 && v > 141 && v < 175 && colors[2] < 148 && colors[1] < 125 {
				mask := petSmooth((u-103)/4) * petSmooth((v-141)/5)
				paperEdge := 139 - (v-122)*.46
				mix := hideOld * mask
				paper := petSmooth((paperEdge - u) / 2.4)
				if paper > 0 && u > 99-.265*(v-130) {
					grain := float64((ix*17 + iy*13) % 9)
					for k, l := range []float64{184 + grain, 220 + grain, 240 + grain} {
						colors[k] = int(petBlend(float64(colors[k]), l, mix*paper))
					}
				} else {
					for k, l := range []float64{29, 24, 34} {
						colors[k] = int(petBlend(float64(colors[k]), l, mix))
					}
				}
			}
			// Lift the existing mauve ink, not the blacks, whites, or lime details.
			// Compute in the premultiplied range to keep antialiased edges clean.
			if alpha := colors[3]; alpha > 0 && colors[2] > colors[1] && colors[0] > colors[1] {
				purple := float64(min(colors[2]-colors[1], colors[0]-colors[1])) * 255 / float64(alpha)
				luma := float64(colors[2]) * 255 / float64(alpha)
				f := petSmooth((purple-7)/17) * petSmooth((luma-40)/32) * (1 - petSmooth((luma-174)/49))
				if f > .01 {
					colors[2] = min(alpha, colors[2]+int(f*float64(alpha)*.19))
					colors[1] = min(alpha, colors[1]+int(f*float64(alpha)*.11))
					colors[0] = min(alpha, colors[0]+int(f*float64(alpha)*.18))
				}
			}
			if m.stow > .001 && v > 115 {
				// Remove the notebook and its holding paw, not the collar or tie.
				start := 99. - .265*(v-130)
				paper := petSmooth((u - start + 2) / 3)
				if v < 129 {
					paper *= petSmooth((u - 103) / 12)
				}
				retain := 1 - m.stow*paper
				for ch := 0; ch < 4; ch++ {
					colors[ch] = int(float64(colors[ch])*retain + .5)
				}
			}
			for ch := 0; ch < 3; ch++ {
				colors[ch] = min(colors[ch], colors[3])
			}
			if m.stow > .001 {
				petRGBA(dst, x, y, colors[2], colors[1], colors[0], colors[3])
			} else {
				for ch := 0; ch < 4; ch++ {
					dst[out+ch] = byte(colors[ch])
				}
			}
		}
	}
	pageTime := t
	if z.form == petInspectNote {
		pageTime = .43 + (t-.51)*.78
	}
	drawButlerPage(dst, m.page, pageTime)
	drawButlerTea(dst, m, t)
	if m.tea < .01 {
		drawButlerChecklist(dst, m, t)
		drawButlerMonocle(dst, m, lens, t)
		drawButlerWatch(dst, m, t)
	}

	butlerRightGrip(dst, paw)
	drawButlerExpression(dst, m, func(sx, sy float64) petPoint {
		dx, dy := shift(sy)
		return pp(bx+mimiProjectX(sx, sy, m.yaw)*scale+dx, by+sy*scale+dy)
	})
	if m.cheek > 2 { // Blush is disabled in all public poses.
		for _, sx := range []float64{51, 119} {
			ty := 90.
			dx, dy := shift(ty)
			xx, yy := bx+mimiProjectX(sx, ty, m.yaw)*scale+dx, by+ty*scale+dy
			petOval(dst, pp(xx, yy), 7, 2.6, petPink, int(113*m.cheek))
		}
	}
	if z.form == petNap && z.formAlpha > 155 {
		j := float64(z.phase%1536) / 1536
		for i := 0; i < 2; i++ {
			x, y := 174.+12*float64(i), 82.-13*float64(i)-8*j
			a := int(210 * (1 - j*.67))
			petLimb(dst, pp(x, y), pp(x+7, y), .85, petCream, a)
			petLimb(dst, pp(x+7, y), pp(x, y+8), .85, petCream, a)
			petLimb(dst, pp(x, y+8), pp(x+7, y+8), .85, petCream, a)
		}
	}
	if z.fx == 3 {
		x, y := 165., 91.-float64(z.step)
		petOval(dst, pp(x-3, y), 4, 4, petPink, 220)
		petOval(dst, pp(x+3, y), 4, 4, petPink, 220)
		for k := 0; k < 7; k++ {
			petLimb(dst, pp(x-float64(7-k), y+float64(k)), pp(x+float64(7-k), y+float64(k)), .6, petPink, 220)
		}
	}
}
