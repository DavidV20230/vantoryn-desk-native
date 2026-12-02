package main

import (
	"math"
	"time"
)

const petSize = 226
const petSide = 180
const petPad = 22
const (
	petIdle = iota
	petPerk
	petNotebook
	petCuddle
	petNap
	petCarry
	petStretch
	petWave
	petPounce
	petGroom
	petWake
	petTea
	petTidy
	petYawnButler
	petChecklist
	petMonocle
	petWatch
	petEarGroom
	petButlerBow
	petSlowBlink
	petLookAround
	petListen
	petInspectNote
	petConfirmNote
	petFaceProud
	petFacePuzzled
	petFaceSurprised
	petFaceRelaxed
)

// The former smile/proud clip is not an action in user-facing routes.
// This guard also handles old control or scripted trigger IDs.
var mimiDesktopExpressions = [...]int{petFacePuzzled, petFaceSurprised, petFaceRelaxed}

func mimiPublicDesktopAction(action int) int {
	if action == petFaceProud || action == petWave {
		return petSlowBlink
	}
	return action
}

type petPose struct {
	expression, expressionAlpha                  int
	display                                      petDisplay
	hasDisplay                                   bool
	form, formAlpha, phase                       int
	dx, dy, twist, squash, blink, face, fx, step int
}
type mimiPetArt struct {
	eyes  [5][]byte
	stage [petSize * petSize * 4]byte
}

// Derive a premultiplied sprite directly from the unchanged square artwork.
// Coverage comes from supersampling the original low-saturation plum backdrop.
func newMimiPetArt(src wallBitmap) *mimiPetArt {
	if src.W < 1000 || src.H < 1000 || len(src.Pixels) != src.W*src.H*4 {
		return nil
	}
	out := &mimiPetArt{}
	// The crop leaves generous margins around the whiskers and cap.
	const cropX, cropY, crop = 160, 145, 970
	for e := 0; e <= 4; e++ {
		dst := make([]byte, petSide*petSide*4)
		for y := 0; y < petSide; y++ {
			for x := 0; x < petSide; x++ {
				bsum, gsum, rsum, ns := 0, 0, 0, 0
				for iy := 0; iy < 3; iy++ {
					for ix := 0; ix < 3; ix++ {
						sx := min(src.W-1, (cropX+(3*x+ix)*crop/(3*petSide))*src.W/1254)
						sy := min(src.H-1, (cropY+(3*y+iy)*crop/(3*petSide))*src.H/1254)
						i := (sy*src.W + sx) * 4
						if e > 0 && x >= 44 && x < 87 && y >= 67 && y <= 86 {
							rgb := func(k int) (int, int, int) { return int(src.Pixels[k+2]), int(src.Pixels[k+1]), int(src.Pixels[k]) }
							isEye := func(k int) bool { r, g, b := rgb(k); return g > 115 && g-b > 40 && r > 100 }
							eyeY := 553 * src.H / 1254
							yy := eyeY + (sy-eyeY)*5/(5-e)
							if yy >= 514*src.H/1254 && yy < 598*src.H/1254 && isEye((yy*src.W+sx)*4) {
								i = (yy*src.W + sx) * 4
							} else if isEye(i) {
								i = ((602*src.H/1254)*src.W + sx) * 4
							}
						}
						b, g, r := int(src.Pixels[i]), int(src.Pixels[i+1]), int(src.Pixels[i+2])
						if b <= 73 && b-r >= 5 && b-g >= 14 {
							continue
						}
						bsum += b
						gsum += g
						rsum += r
						ns++
					}
				}
				i := (y*petSide + x) * 4
				dst[i], dst[i+1], dst[i+2], dst[i+3] = byte(bsum/9), byte(gsum/9), byte(rsum/9), byte(ns*255/9)
			}
		}
		out.eyes[e] = dst
	}
	return out
}

func mimiDesktopPose(elapsed, since time.Duration, mode, lookX, lookY int, motion bool) petPose {
	if !motion {
		return petPose{}
	}
	t := elapsed.Seconds()
	a := since.Seconds()
	round := func(x float64) int { return int(math.Round(x)) }
	p := petPose{twist: lookX, dy: lookY, squash: round(2 * math.Sin(t*2.4))}
	blink := math.Mod(t+1, 4.3)
	if blink < .25 {
		p.blink = round(4 * math.Sin(math.Pi*blink/.25))
	}
	if mode == petIdle && lookX == 0 && lookY == 0 {
		slot := math.Mod(t, 28)
		if slot >= 15 && slot < 17.3 {
			mode, a = petStretch, slot-15
		} else if slot >= 23 && slot < 24.85 {
			mode, a = petYawnButler, slot-23
		}
		read := math.Mod(t+3, 10)
		if read >= 8 && read < 9.8 {
			e := math.Sin(math.Pi * (read - 8) / 1.8)
			p.twist = round(6 * e)
			p.dy = round(5 * e)
			p.blink = max(p.blink, round(2*e))
		}
	}
	switch mode {
	case petPerk:
		if a >= 0 && a < 1.1 {
			b := math.Sin(math.Pi * min(1., a/.72))
			p.dy -= round(18 * b)
			p.squash -= round(8 * b)
			p.fx = 1
			p.step = int(a * 16)
			if a < .48 {
				p.face = 1 + int(a*12)%3
			}
		}
	case petNotebook:
		if a >= 0 && a < 1.35 {
			b := math.Sin(math.Pi * a / 1.35)
			p.dy += round(4 * b)
			p.twist -= round(8 * b)
			p.squash += round(5 * b)
			p.fx = 2
			p.step = int(a * 14)
		}
	case petCuddle:
		if a >= 0 && a < 1.15 {
			p.blink = 4
			p.fx = 3
			p.step = int(a * 13)
			p.twist += round(6 * math.Sin(a*10) * (1 - a/1.15))
		}
	case petStretch, petWave, petPounce, petGroom, petTea, petTidy, petYawnButler, petChecklist, petMonocle, petWatch, petEarGroom, petButlerBow, petSlowBlink, petLookAround, petListen, petInspectNote, petConfirmNote, petFaceProud, petFacePuzzled, petFaceSurprised, petFaceRelaxed:
		duration := petActionLength(mode).Seconds()
		if a >= 0 && a < duration {
			f := petSmooth(a/.24) * petSmooth((duration-a)/.26)
			p.form, p.formAlpha, p.phase = mode, round(255*f), round(1024*a)
			if mode == petGroom {
				p.blink = max(p.blink, round(3*f))
			}
		}
	case petWake:
		if a < .6 {
			p.form, p.formAlpha, p.phase = petNap, round(255*(1-petSmooth(a/.6))), round(t*1024)
			p.blink = round(4 * (1 - petSmooth(a/.42)))
		} else if a < 1.0 {
			p.dy -= round(9 * math.Sin(math.Pi*(a-.6)/.4))
		}
	case petNap:
		p.form, p.formAlpha, p.phase = petNap, round(255*petSmooth(a/.70)), round(math.Mod(t, 60)*1024)
		p.blink = 4
		p.dy += 5
		p.twist = 2
		p.squash += 5
		p.fx = 0
	case petCarry:
		p.dy -= 5
		p.squash = -8
		p.blink = min(p.blink, 2)
	}
	switch mode {
	case petPerk:
		p.expression, p.expressionAlpha = petStartled, round(255*petSmooth(a/.16)*petSmooth((.83-a)/.24))
	case petCuddle:
		p.expression, p.expressionAlpha = petPleased, round(255*petSmooth(a/.15)*petSmooth((1.18-a)/.28))
	case petStretch:
		p.expression, p.expressionAlpha = petYawn, round(255*petSmooth((a-.22)/.37)*(1-petSmooth((a-1.12)/.39)))
	case petGroom:
		p.expression, p.expressionAlpha = petLick, round(255*petSmooth((a-.38)/.30)*(1-petSmooth((a-1.10)/.43)))
	case petPounce:
		p.expression, p.expressionAlpha = petFocused, p.formAlpha
	case petNap:
		p.expression, p.expressionAlpha = petSleeping, p.formAlpha
	case petWake:
		p.expression, p.expressionAlpha = petStartled, round(100*petSmooth((a-.22)/.31)*petSmooth((1.05-a)/.36))
	case petCarry:
		p.expression, p.expressionAlpha = petStartled, 165
	case petNotebook:
		p.form, p.formAlpha, p.phase = petNotebook, 255, round(a*1024)
		p.expression, p.expressionAlpha = petFocused, round(196*petSmooth(a/.22)*petSmooth((1.36-a)/.28))
	}
	if p.form == 0 {
		p.phase = round(math.Mod(t, 60) * 1024)
	}

	return p
}

func petActionLength(mode int) time.Duration {
	switch mode {
	case petEarGroom:
		return 2000 * time.Millisecond
	case petButlerBow:
		return 1520 * time.Millisecond
	case petSlowBlink:
		return 1720 * time.Millisecond
	case petLookAround:
		return 2340 * time.Millisecond
	case petListen:
		return 1780 * time.Millisecond
	case petInspectNote:
		return 2460 * time.Millisecond
	case petFaceProud, petFacePuzzled, petFaceSurprised, petFaceRelaxed:
		return 1560 * time.Millisecond
	case petConfirmNote:
		return 1690 * time.Millisecond
	case petTea:
		return 4700 * time.Millisecond
	case petChecklist:
		return 2300 * time.Millisecond
	case petMonocle:
		return 2300 * time.Millisecond
	case petWatch:
		return 2500 * time.Millisecond
	case petTidy:
		return 1650 * time.Millisecond
	case petYawnButler:
		return 1800 * time.Millisecond
	case petStretch:
		return 2300 * time.Millisecond
	case petWave:
		return 1750 * time.Millisecond
	case petPounce:
		return 2150 * time.Millisecond
	case petGroom:
		return 1850 * time.Millisecond
	case petWake:
		return 1100 * time.Millisecond
	default:
		return 1500 * time.Millisecond
	}
}

func renderMimiPet(dst []byte, art *mimiPetArt, z petPose) {
	clear(dst)
	if art == nil {
		return
	}
	d := z.display
	if !z.hasDisplay {
		d = petDisplayFor(z)
	}
	renderPetBones(dst, art, z, d)
}
