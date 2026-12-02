//go:build windows

package main

import "math"

// A very small borrowed gesture transfers to the pixel cat, not the
// reference art: ear anticipation, a pressure-bearing paw, an extended hold.
type mimiCatCue struct{ t, value float64 }

func mimiCatTrack(t float64, key ...mimiCatCue) float64 {
	if t <= key[0].t {
		return key[0].value
	}
	for i := 1; i < len(key); i++ {
		if t <= key[i].t {
			a, b := key[i-1], key[i]
			return petBlend(a.value, b.value, petSmooth((t-a.t)/(b.t-a.t)))
		}
	}
	return key[len(key)-1].value
}

func mimiCatPulse(t, on, peak, hold, off float64) float64 {
	return petSmooth((t-on)/(peak-on)) * petSmooth((off-t)/(off-hold))
}

type mimiCatSeat struct{ chest, nod, yaw, nearEar, farEar, tail, blink float64 }

// Change the volumes independently on the approved seated artwork. Feet and
// tail root do not wander, and far/near ears can be read at desktop size.
func paintMimiCatSeat(dst []byte, q mimiCatSeat) bool {
	src := mimiFourPawNeutral()
	if len(src) != petSize*petSize*4 || len(dst) < len(src) {
		return false
	}
	if q == (mimiCatSeat{}) {
		copy(dst, src)
		return true
	}
	clear(dst[:len(src)])
	for y := 93; y < 218; y++ {
		for x := 60; x < 178; x++ {
			xx, yy := float64(x), float64(y)
			look := q.yaw * petSmooth((172-yy)/24)
			dx := look
			dy := q.nod * petSmooth((187-yy)/31)
			dx += (xx - 109) * q.chest * .020 * petSmooth((yy-169)/8) * petSmooth((210-yy)/16)
			dy -= q.chest * petSmooth((yy-159)/20) * petSmooth((212-yy)/21)
			if xx > 140 && yy >= 169 {
				f := petSmooth((xx-140)/9) * petSmooth((216-yy)/38)
				dx += q.tail * f
				dy += q.tail * .29 * f
			}
			dist := math.Abs(xx - 109)
			if yy < 118 && dist > 17 {
				f := petSmooth((119-yy)/19) * petSmooth((dist-16)/15)
				if xx < 109 {
					dx -= q.nearEar * .40 * f
					dy += q.nearEar * f
				} else {
					dx += q.farEar * .37 * f
					dy += q.farEar * f
				}
			}
			if yy >= 118 && yy < 166 {
				// One rigid face cel: never distribute yaw or nod by facial row.
				dx = math.Round(q.yaw)
				dy = math.Round(q.nod)
			}
			sx, sy := int(math.Round(xx-dx)), int(math.Round(yy-dy))
			if sx < 0 || sy < 0 || sx >= petSize || sy >= petSize {
				continue
			}
			at, to := (sy*petSize+sx)*4, (y*petSize+x)*4
			if src[at+3] == 0 {
				continue
			}
			copy(dst[to:to+4], src[at:at+4])
			// Fold the moving upper lid down into the actual iris color
			// cluster, rather than paint a stray rectangle through the face.
			if q.blink > 0 && sx >= 80 && sx <= 110 && sy >= 141 && sy <= 156 &&
				src[at+2] >= 95 && src[at+1] >= 95 && src[at+1] > src[at]+28 &&
				sy < float64ToInt(145+10*q.blink) {
				dst[to], dst[to+1], dst[to+2] = 0x2b, 0x20, 0x32
			}
		}
	}
	if q.blink > .77 {
		x, y := int(math.Round(94+q.yaw)), int(math.Round(147+q.nod))
		for i := -5; i <= 4; i++ {
			yy := y
			if i == -5 || i == 4 {
				yy--
			}
			j := (yy*petSize + x + i) * 4
			if dst[j+3] > 160 {
				dst[j], dst[j+1], dst[j+2] = 0x6d, 0x91, 0xa1
			}
		}
	}
	return true
}
func float64ToInt(v float64) int { return int(math.Round(v)) }

func mimiBlackBakedPose(dst []byte, id string, t float64) bool {
	if t <= 0 || t >= 1 {
		return paintFourPawCatStage(dst)
	}
	k := func(p ...mimiCatCue) float64 { return mimiCatTrack(t, p...) }
	c := func(a, v float64) mimiCatCue { return mimiCatCue{a, v} }
	switch id {
	case "catIdle":
		chest := mimiCatPulse(t, .02, .23, .24, .50)*1.2 + mimiCatPulse(t, .52, .72, .73, .97)*1.2
		return paintMimiCatSeat(dst, mimiCatSeat{chest: chest, nod: -.95 * chest, nearEar: 2.4 * mimiCatPulse(t, .22, .28, .29, .34), tail: 3.7 * mimiCatPulse(t, .55, .67, .71, .98), blink: mimiCatPulse(t, .37, .47, .51, .63)})
	case "catPerk":
		q := mimiCatSeat{
			chest:   k(c(0, 0), c(.09, -.4), c(.22, 1.8), c(.65, 1.4), c(.96, 0)),
			nod:     k(c(0, 0), c(.08, 3.4), c(.22, -5.8), c(.44, -4.3), c(.66, -4.2), c(.97, 0)),
			yaw:     k(c(0, 0), c(.11, 0), c(.25, -6.4), c(.40, -6.1), c(.58, 7.0), c(.70, 6.6), c(.98, 0)),
			nearEar: k(c(0, 0), c(.08, -3.1), c(.23, -4.8), c(.49, 0), c(.72, 2), c(.98, 0)),
			farEar:  k(c(0, 0), c(.11, -2), c(.40, 1.2), c(.58, -5), c(.79, -2), c(.97, 0)),
			tail:    4.8 * mimiCatPulse(t, .40, .60, .65, .95),
			blink:   mimiCatPulse(t, .74, .79, .82, .93),
		}
		return paintMimiCatSeat(dst, q)
	case "catStretch":
		out := mimiCatPulse(t, .15, .41, .63, .91)
		stand := mimiCatPulse(t, .03, .21, .72, .99)
		q := mimiBlackPose{direction: -1, turn: .71 * stand, dip: 34 * out, reach: 28 * out, rearLift: 5 * out, tail: -.8 * out, blink: .88 * out}
		q.foreAir = 4*mimiCatPulse(t, .23, .30, .31, .39) + 3.5*mimiCatPulse(t, .70, .74, .77, .83)
		q.foreOffset = 5 * out
		return paintMimiBlackPose(dst, q)
	case "catNap":
		curl := mimiCatPulse(t, .055, .35, .70, .97)
		breath := 2.0*mimiCatPulse(t, .38, .49, .51, .60) + 2.0*mimiCatPulse(t, .61, .69, .71, .81)
		q := mimiBlackPose{direction: 1, turn: .63 * curl, dip: 34*curl + breath, reach: 2 * curl, curl: curl, tail: curl * .16, blink: mimiCatPulse(t, .14, .26, .74, .90)}
		return paintMimiBlackPose(dst, q)
	default:
		return false
	}
}

// Bridge the tightly seated anatomy to the standing side articulation
// using a solid silhouette, not a dissolve between two sets of legs.
// Banded 3–4 distance fields keep this dirt cheap at desktop size.
const (
	mimiCatTorsoX = 48
	mimiCatTorsoY = 167
	mimiCatTorsoW = 132
	mimiCatTorsoH = 54
	mimiCatTorsoN = mimiCatTorsoW * mimiCatTorsoH
)

func mimiCatDistance(s *[mimiCatTorsoN]bool, to bool, value *[mimiCatTorsoN]int16) {
	// Distances further than 20 cells never affect the narrow bridge.
	for i := range value {
		value[i] = 80
		if s[i] == to {
			value[i] = 0
		}
	}
	for y := 0; y < mimiCatTorsoH; y++ {
		for x := 0; x < mimiCatTorsoW; x++ {
			i := y*mimiCatTorsoW + x
			if x > 0 {
				value[i] = min(value[i], value[i-1]+3)
			}
			if y == 0 {
				continue
			}
			up := i - mimiCatTorsoW
			value[i] = min(value[i], value[up]+3)
			if x > 0 {
				value[i] = min(value[i], value[up-1]+4)
			}
			if x+1 < mimiCatTorsoW {
				value[i] = min(value[i], value[up+1]+4)
			}
		}
	}
	for y := mimiCatTorsoH - 1; y >= 0; y-- {
		for x := mimiCatTorsoW - 1; x >= 0; x-- {
			i := y*mimiCatTorsoW + x
			if x+1 < mimiCatTorsoW {
				value[i] = min(value[i], value[i+1]+3)
			}
			if y+1 == mimiCatTorsoH {
				continue
			}
			down := i + mimiCatTorsoW
			value[i] = min(value[i], value[down]+3)
			if x > 0 {
				value[i] = min(value[i], value[down-1]+4)
			}
			if x+1 < mimiCatTorsoW {
				value[i] = min(value[i], value[down+1]+4)
			}
		}
	}
}

func mimiMorphCatTorso(dst, src []byte, dir int, turn, amount float64) {
	var a, b [mimiCatTorsoN]bool
	var source [mimiCatTorsoW]int
	for x := 0; x < mimiCatTorsoW; x++ {
		sx := float64(mimiCatTorsoX + x)
		if dir < 0 {
			sx = float64(petSize-1) - sx
		}
		sx = 110 + (sx-110+5*turn)/(1+turn*.34)
		if dir < 0 {
			sx = float64(petSize-1) - sx
		}
		source[x] = max(0, min(petSize-1, float64ToInt(sx)))
	}
	for y := 0; y < mimiCatTorsoH; y++ {
		sy := y + mimiCatTorsoY
		for x := 0; x < mimiCatTorsoW; x++ {
			j := y*mimiCatTorsoW + x
			at := (sy*petSize + x + mimiCatTorsoX) * 4
			sp := (sy*petSize + source[x]) * 4
			a[j], b[j] = src[sp+3] >= 100, dst[at+3] >= 100
		}
	}
	var ain, aout, bin, bout [mimiCatTorsoN]int16
	mimiCatDistance(&a, true, &ain)
	mimiCatDistance(&a, false, &aout)
	mimiCatDistance(&b, true, &bin)
	mimiCatDistance(&b, false, &bout)
	for y := 0; y < mimiCatTorsoH; y++ {
		sy := y + mimiCatTorsoY
		for x := 0; x < mimiCatTorsoW; x++ {
			j := y*mimiCatTorsoW + x
			at := (sy*petSize + x + mimiCatTorsoX) * 4
			sp := (sy*petSize + source[x]) * 4
			need := petBlend(float64(aout[j]-ain[j]), float64(bout[j]-bin[j]), amount) > 0
			if !need {
				clear(dst[at : at+4])
				continue
			}
			if a[j] && (!b[j] || amount < .55) {
				copy(dst[at:at+4], src[sp:sp+4])
			}
		}
	}
}
