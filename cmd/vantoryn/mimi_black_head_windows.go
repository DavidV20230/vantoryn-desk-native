//go:build windows

package main

import "math"

// Mimi has a dark face, warm ear lining and an anatomical left star.
// Each profile is drawn in screen-aligned 2×2 cells; there is no sampling,
// squash or mirroring of face pixels from the neutral bitmap.
func (r mimiCatRaster) drawTurnHead(src []byte, q mimiBlackPose) {
	if q.turn < .19 {
		mimiPrepareBlackHead(src)
		dx := int(math.Round(9*q.turn + .25*q.reach))
		dy := int(math.Round(.82*q.dip - q.bob - q.lift))
		for y := 94; y < 169; y++ {
			for x := 61; x < 170; x++ {
				r.sampleFront(src, x+dx, y+dy, x, y, q.blink)
			}
		}
		return
	}

	deep := q.turn >= .61
	cx := 56 + int(math.Round(8*q.turn+.23*q.reach))
	cy := 68 + int(math.Round(.43*q.dip-(q.bob+q.lift)/2))
	p := func(x, y int) mimiCatPixelPoint { return mimiCatPixelPoint{cx + x, cy + y} }
	poly := func(c uint32, xy ...int) {
		var v [21]mimiCatPixelPoint
		for j := 0; j < len(xy); j += 2 {
			v[j/2] = p(xy[j], xy[j+1])
		}
		r.poly(c, v[:len(xy)/2]...)
	}
	line := func(c uint32, x1, y1, x2, y2 int) { r.line(p(x1, y1), p(x2, y2), 0, c) }
	dot := func(c uint32, x, y int) { z := p(x, y); r.put(z.x, z.y, c) }

	const dark = uint32(0x31212f)
	const light = uint32(0x9c7584)
	if deep {
		// Far ear sits partly behind the brow. Near cheek ends at the
		// jaw; the muzzle advances instead of shrinking the front face.
		poly(mimiCatInk, -17, -2, -17, -23, -15, -25, -12, -22, -7, -12, 1, -12, 9, -23, 14, -21, 16, -14, 16, -6, 19, 0, 18, 4, 23, 7, 22, 11, 17, 14, 9, 16, 0, 15, -10, 12, -16, 7)
		poly(dark, -15, -2, -15, -21, -13, -22, -7, -10, 2, -10, 10, -21, 13, -20, 14, -13, 14, -5, 17, 0, 16, 5, 21, 8, 20, 10, 15, 12, 8, 14, 0, 13, -9, 10, -14, 6)
		poly(light, -15, -20, -13, -21, -10, -16, -8, -9, -13, -9, -15, -12)
		poly(mimiCatCream, -14, -17, -12, -17, -9, -10, -13, -10, -14, -12)
		poly(light, 7, -12, 10, -20, 12, -19, 13, -14, 13, -9, 9, -8)
		poly(mimiCatCream, 9, -12, 11, -17, 12, -16, 12, -11, 10, -9)
		line(light, -11, -8, 0, -10)
		line(light, -13, 7, -9, 10)
		line(light, -6, 11, 0, 13)
		poly(mimiCatShadow, 10, 4, 16, 4, 20, 7, 20, 9, 15, 11, 9, 11, 6, 8)
		if q.blink < .58 {
			poly(mimiCatBowLight, 6, 1, 13, 1, 13, 3, 10, 6, 8, 5, 6, 3)
			line(mimiCatInk, 11, 1, 11, 4)
		} else {
			line(light, 7, 4, 12, 4)
		}
		line(mimiCatPink, 18, 6, 20, 7)
		line(mimiCatInk, 19, 8, 16, 10)
		line(mimiCatCream, 12, 9, 19, 9)
		line(mimiCatCream, 12, 11, 17, 12)
		// Near-side star is visible on the right-facing drawing only.
		if r.dir > 0 {
			line(0xe3c778, 1, 0, 1, 4)
			line(0xe3c778, -1, 2, 3, 2)
			dot(0xffdf99, 1, 2)
		}
		return
	}
	poly(mimiCatInk, -19, 0, -19, -21, -17, -25, -14, -23, -6, -13, 1, -13, 10, -23, 14, -23, 17, -18, 18, -10, 18, -4, 20, 1, 21, 6, 18, 11, 13, 14, 5, 16, -4, 15, -12, 12, -18, 8, -21, 4)
	poly(dark, -17, 0, -17, -20, -16, -23, -14, -22, -6, -11, 2, -11, 11, -21, 13, -21, 15, -17, 16, -10, 16, -4, 18, 1, 19, 6, 17, 9, 12, 12, 5, 14, -4, 13, -12, 10, -17, 6, -19, 4)
	poly(light, -16, -20, -14, -20, -9, -13, -9, -9, -14, -9, -16, -13)
	poly(mimiCatCream, -15, -17, -13, -17, -10, -11, -14, -11, -15, -13)
	poly(light, 7, -12, 11, -20, 13, -19, 15, -15, 15, -10, 11, -8)
	poly(mimiCatCream, 9, -12, 12, -18, 14, -16, 14, -11, 11, -9)
	line(light, -14, -8, -7, -10)
	line(light, -16, 7, -11, 10)
	line(light, -7, 11, 0, 13)
	if q.blink < .58 {
		poly(mimiCatBowLight, -8, 1, 2, 1, 1, 4, -3, 6, -7, 4)
		line(dark, -1, 1, -1, 4)
	} else {
		line(light, -7, 4, 0, 4)
	}
	if r.dir > 0 {
		line(0xe3c778, 12, 0, 12, 6)
		line(0xe3c778, 9, 3, 15, 3)
		dot(0xffdf99, 12, 3)
	} else {
		line(0xe3c778, -11, 1, -11, 5)
		line(0xe3c778, -13, 3, -9, 3)
		dot(0xffdf99, -11, 3)
	}
	line(mimiCatPink, 6, 7, 8, 7)
	line(light, 6, 9, 10, 10)
	line(mimiCatCream, 12, 8, 16, 7)
	line(mimiCatCream, 12, 10, 17, 10)
	line(mimiCatCream, -13, 8, -8, 8)
}
