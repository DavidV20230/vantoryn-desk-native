//go:build windows

package main

import "math"

// The selected tile gives its theme a commissioned insignia, not a check
// with differently colored trim. The small corner tick is a distinct state key.
func pickerSelectionBadge(card pickerRect, zoom float64) pickerRect {
	d := max(19, min(56, int(math.Round(36*zoom))))
	d = min(d, min(card.W/3, card.H-10))
	pad := max(6, int(math.Round(7*zoom)))
	y := card.Y + (card.H-d)/2
	if float64(card.H) >= 76*zoom {
		y = card.Y + card.H - pad - d
	}
	return pickerRect{card.X + card.W - pad - d, y, d, d}
}

func selectionTickRect(b pickerRect) pickerRect {
	d := max(8, b.W/3)
	return pickerRect{b.X + b.W - d, b.Y + b.H - d, d, d}
}

func drawPickerSelection(p *Canvas, _ pickerRect, b pickerRect, theme string, on bool, face uintptr) {
	if b.W < 9 {
		return
	}
	box := selectionTickRect(b)
	if !on {
		c := mixComic(face, comicTrim, 112)
		p.rounded(box.X, box.Y, box.W, box.H, max(2, box.H/4), c)
		p.rounded(box.X+1, box.Y+1, box.W-2, box.H-2, max(1, box.H/4-1), face)
		return
	}
	s := selectedFrames[theme]
	bright := mixComic(s.accent, dRGB(255, 252, 239), 155)
	warm := mixComic(s.accent, dRGB(255, 167, 125), 100)
	shadow := mixComic(s.shade, comicInk, 115)
	mid := mixComic(s.accent, shadow, 105)
	px := func(x int) int { return b.X + x*(b.W-1)/48 }
	py := func(y int) int { return b.Y + y*(b.H-1)/48 }
	ln := func(c uintptr, n, x, y, u, v int) { p.line(px(x), py(y), px(u), py(v), c, max(1, n*b.W/48)) }
	circle := func(c uintptr, x, y, r int) { p.circle(px(x), py(y), max(1, r*b.W/48), c) }
	fill := func(c uintptr, x, y, w, h int) { p.fill(px(x), py(y), max(1, px(x+w)-px(x)), max(1, py(y+h)-py(y)), c) }
	round := func(c uintptr, x, y, w, h, r int) {
		p.rounded(px(x), py(y), max(1, px(x+w)-px(x)), max(1, py(y+h)-py(y)), max(1, r*b.W/48), c)
	}
	poly := func(c uintptr, q ...int) {
		var pts [32]POINT
		for i := 0; i < len(q)/2; i++ {
			pts[i] = POINT{int32(px(q[2*i])), int32(py(q[2*i+1]))}
		}
		p.comicPoly(pts[:len(q)/2], c)
	}
	star := func(x, y, r int, c uintptr) {
		poly(c, x, y-r, x+max(1, r/4), y-max(1, r/4), x+r, y, x+max(1, r/4), y+max(1, r/4), x, y+r, x-max(1, r/4), y+max(1, r/4), x-r, y, x-max(1, r/4), y-max(1, r/4))
	}
	switch theme {
	case "blockcraft": // Three visible faces of a grassy voxel
		poly(shadow, 3, 14, 23, 4, 43, 14, 43, 34, 23, 45, 3, 34)
		poly(dRGB(88, 198, 97), 4, 15, 23, 6, 41, 15, 23, 25)
		poly(dRGB(139, 88, 54), 4, 17, 23, 26, 23, 42, 4, 33)
		poly(dRGB(101, 62, 48), 24, 26, 41, 17, 41, 33, 24, 42)
		poly(dRGB(105, 180, 62), 4, 17, 23, 26, 23, 32, 17, 29, 17, 27, 12, 26, 12, 24, 7, 23, 7, 21, 4, 21)
		for _, v := range [][2]int{{9, 16}, {13, 13}, {17, 15}, {28, 11}, {29, 18}, {22, 18}, {10, 29}, {16, 33}, {29, 32}, {35, 26}} {
			fill(bright, v[0], v[1], 2, 2)
		}
	case "music": // Vinyl disc and music note
		circle(shadow, 23, 23, 21)
		circle(s.accent, 23, 23, 19)
		circle(shadow, 23, 23, 17)
		circle(mid, 23, 23, 13)
		circle(shadow, 23, 23, 10)
		circle(warm, 23, 23, 7)
		circle(bright, 23, 23, 3)
		ln(bright, 3, 28, 31, 28, 10)
		poly(bright, 27, 10, 39, 7, 39, 12, 29, 15)
		circle(bright, 24, 33, 5)
	case "shop": // Kraft parcel with a ribbon
		poly(shadow, 3, 14, 23, 5, 44, 14, 44, 34, 22, 44, 3, 35)
		poly(warm, 5, 15, 23, 7, 42, 15, 23, 24)
		poly(bright, 5, 17, 23, 25, 22, 42, 5, 34)
		poly(s.accent, 23, 26, 42, 17, 42, 34, 23, 42)
		poly(mid, 14, 11, 18, 9, 35, 18, 35, 33, 30, 35, 30, 21)
		ln(shadow, 2, 9, 30, 16, 33)
		ln(shadow, 2, 10, 33, 14, 35)
	case "rain": // A drop falls into an illuminated puddle
		poly(shadow, 23, 2, 29, 11, 34, 20, 34, 26, 30, 32, 24, 35, 17, 33, 13, 28, 13, 21, 17, 12)
		poly(s.accent, 23, 5, 28, 13, 32, 22, 31, 28, 25, 32, 20, 31, 16, 27, 16, 22)
		poly(bright, 21, 14, 19, 23, 20, 27, 17, 25, 17, 22)
		ln(bright, 2, 10, 36, 16, 36)
		ln(bright, 2, 19, 38, 28, 38)
		ln(bright, 2, 31, 36, 36, 36)
		ln(mid, 2, 4, 41, 16, 41)
		ln(mid, 2, 24, 42, 33, 42)
		ln(bright, 2, 7, 10, 5, 15)
		ln(bright, 2, 40, 10, 38, 16)
	case "manga": // Ringed planet
		circle(shadow, 23, 23, 18)
		circle(bright, 23, 22, 13)
		poly(mid, 11, 22, 34, 14, 36, 20, 12, 30)
		poly(s.accent, 3, 29, 14, 23, 14, 26, 8, 31, 15, 32, 36, 23, 43, 17, 45, 19, 37, 26, 15, 36, 5, 34)
		star(40, 8, 5, bright)
		star(6, 13, 3, warm)
	case "neon": // Circuit power symbol
		poly(shadow, 12, 2, 38, 2, 46, 11, 46, 35, 36, 45, 7, 45, 2, 32, 2, 11)
		ln(mid, 2, 5, 29, 15, 29)
		ln(mid, 2, 34, 9, 43, 9)
		circle(bright, 6, 29, 2)
		circle(bright, 42, 9, 2)
		poly(bright, 25, 4, 12, 26, 23, 26, 18, 42, 36, 19, 25, 19, 30, 4)
		ln(s.accent, 2, 24, 25, 20, 36)
	case "linen": // Bookplate ribbon and sprig
		poly(shadow, 10, 4, 36, 4, 36, 44, 23, 35, 10, 44)
		poly(bright, 13, 6, 33, 6, 33, 37, 23, 30, 13, 37)
		ln(mid, 2, 23, 11, 23, 27)
		ln(mid, 2, 23, 20, 17, 15)
		ln(mid, 2, 23, 24, 29, 18)
		ln(mid, 2, 23, 16, 29, 12)
	case "mochi": // Cat paw cookie
		for i, pos := range [][2]int{{9, 17}, {16, 10}, {26, 9}, {35, 15}} {
			r := 5
			if i == 1 || i == 2 {
				r = 6
			}
			circle(shadow, pos[0]+1, pos[1]+1, r+1)
			circle(bright, pos[0], pos[1], r)
		}
		poly(shadow, 3, 35, 9, 27, 17, 21, 29, 21, 37, 29, 41, 36, 37, 42, 26, 41, 20, 38, 13, 42, 6, 41)
		poly(s.accent, 6, 35, 11, 28, 18, 23, 28, 23, 35, 29, 38, 35, 35, 39, 27, 38, 21, 35, 13, 39, 8, 38)
		circle(bright, 15, 30, 3)
		circle(bright, 20, 27, 2)
	case "prism": // Cut-glass crystal with distinct facets
		poly(shadow, 23, 2, 42, 16, 43, 30, 22, 45, 4, 29, 5, 15)
		poly(bright, 23, 3, 40, 16, 38, 29, 22, 42, 7, 28, 8, 16)
		poly(s.accent, 23, 4, 25, 18, 39, 16, 38, 28, 25, 31, 22, 41, 18, 29, 8, 27, 8, 17, 17, 19)
		poly(mid, 25, 18, 37, 20, 28, 30, 23, 40, 22, 28, 15, 22)
		star(40, 8, 5, bright)
	case "tea": // Tea bowl, glaze and curling steam
		ln(bright, 2, 19, 15, 19, 12)
		ln(bright, 2, 19, 12, 23, 8)
		ln(bright, 2, 23, 8, 21, 4)
		ln(bright, 2, 27, 15, 30, 11)
		ln(bright, 2, 30, 11, 28, 7)
		poly(shadow, 3, 23, 44, 23, 39, 36, 30, 43, 18, 43, 9, 36)
		poly(s.accent, 6, 23, 40, 23, 36, 33, 30, 39, 18, 39, 11, 33)
		round(bright, 5, 20, 36, 7, 3)
		ln(mid, 3, 11, 29, 36, 29)
		ln(bright, 3, 15, 42, 32, 42)
	case "ticket": // A diagonal ticket with actual punched ends
		poly(shadow, 0, 23, 34, 3, 39, 7, 37, 13, 43, 16, 48, 27, 12, 47, 8, 41, 10, 36, 5, 34)
		poly(bright, 3, 23, 33, 7, 36, 11, 34, 16, 40, 19, 44, 26, 13, 42, 10, 39, 12, 33, 7, 31)
		ln(mid, 2, 27, 12, 29, 16)
		ln(mid, 2, 31, 19, 33, 23)
		ln(mid, 2, 34, 25, 37, 30)
		star(19, 26, 8, shadow)
		star(19, 26, 5, s.accent)
	case "pixel": // 8-bit vitality pickup
		poly(shadow, 3, 12, 8, 12, 8, 7, 17, 7, 17, 12, 23, 12, 23, 7, 33, 7, 33, 12, 39, 12, 39, 25, 34, 25, 34, 31, 28, 31, 28, 37, 22, 37, 22, 43, 17, 43, 17, 37, 11, 37, 11, 31, 5, 31, 5, 25, 1, 25, 1, 15, 3, 15)
		poly(s.accent, 5, 15, 10, 15, 10, 10, 16, 10, 16, 15, 25, 15, 25, 10, 32, 10, 32, 15, 36, 15, 36, 24, 31, 24, 31, 29, 26, 29, 26, 34, 21, 34, 21, 39, 18, 39, 18, 34, 13, 34, 13, 29, 8, 29, 8, 24, 5, 24)
		fill(bright, 9, 15, 5, 5)
		fill(bright, 14, 12, 4, 3)
		fill(mid, 22, 28, 8, 4)
	case "ink": // Manga balloon with a flash
		poly(shadow, 3, 9, 13, 4, 33, 4, 45, 11, 45, 29, 35, 36, 24, 36, 15, 45, 15, 35, 3, 29)
		poly(bright, 5, 12, 14, 7, 32, 7, 42, 13, 42, 27, 34, 33, 23, 33, 17, 39, 17, 33, 5, 27)
		star(23, 20, 11, shadow)
		star(23, 20, 6, s.accent)
		ln(mid, 2, 7, 39, 13, 35)
	case "sakura": // Five separately shaded petals
		for i, v := range [][2]int{{23, 10}, {35, 18}, {30, 31}, {16, 31}, {11, 18}} {
			circle(shadow, v[0], v[1]+1, 10)
			cc := bright
			if i%2 == 1 {
				cc = s.accent
			}
			circle(cc, v[0], v[1], 8)
			ln(shadow, 1, 23, 22, v[0], v[1])
		}
		circle(warm, 23, 22, 5)
		circle(bright, 23, 21, 2)
	case "mecha": // Mechanical faceplate
		poly(shadow, 7, 9, 17, 3, 33, 3, 43, 11, 46, 28, 39, 31, 35, 42, 11, 42, 7, 31, 2, 28)
		poly(bright, 7, 13, 17, 6, 33, 6, 40, 13, 42, 26, 34, 29, 32, 38, 15, 38, 13, 29, 5, 26)
		poly(mid, 10, 18, 38, 18, 34, 26, 14, 26)
		ln(s.accent, 3, 14, 21, 34, 21)
		ln(shadow, 2, 18, 33, 29, 33)
		fill(shadow, 21, 7, 5, 8)
	case "print": // Original arcade challenger badge, no glove or fighter artwork.
		coral, cyan := dRGB(255, 90, 108), dRGB(83, 225, 240)
		poly(dRGB(16, 18, 32), 7, 6, 37, 6, 37, 10, 44, 10, 44, 28, 39, 28, 39, 33, 32, 33, 32, 39, 7, 39, 7, 35, 2, 35, 2, 13, 7, 13)
		fill(coral, 7, 8, 16, 2)
		fill(coral, 5, 13, 2, 17)
		fill(cyan, 25, 8, 12, 2)
		fill(cyan, 40, 14, 2, 13)
		fill(cyan, 8, 34, 22, 2)
		// A block-built VS reads clearly even with the check in the corner.
		for row, pair := range [7]string{"11011011111", "11011011000", "11011011000", "11011011111", "11011000011", "01110000011", "00100011111"} {
			for x, bit := range pair {
				if bit == '1' {
					col := coral
					if x >= 6 {
						col = cyan
					}
					fill(col, 10+x*2+max(0, 2-row/3), 13+row*2, 2, 2)
				}
			}
		}
		fill(bright, 8, 3, 3, 3)
		fill(bright, 42, 30, 2, 2)
	case "tankobon": // Original smiling rainbow-pasture slimes
		poly(shadow, 2, 30, 6, 21, 13, 15, 20, 16, 25, 22, 29, 31, 28, 38, 21, 41, 9, 41, 2, 36)
		poly(dRGB(124, 221, 171), 3, 31, 7, 22, 13, 17, 20, 18, 24, 23, 27, 31, 25, 37, 20, 39, 10, 39, 4, 35)
		circle(bright, 11, 24, 3)
		circle(shadow, 11, 31, 2)
		circle(shadow, 20, 31, 2)
		ln(shadow, 2, 14, 34, 16, 35)
		ln(shadow, 2, 16, 35, 18, 33)
		poly(dRGB(251, 150, 192), 25, 24, 28, 17, 34, 13, 39, 15, 43, 20, 45, 27, 41, 31, 31, 31)
		circle(bright, 31, 18, 2)
		circle(shadow, 32, 24, 2)
		circle(shadow, 39, 24, 2)
		poly(dRGB(141, 213, 145), 28, 12, 25, 3, 31, 5, 34, 11, 35, 5, 41, 2, 40, 9, 35, 13)
	case "pageflip": // Dog-eared storyboard sheet
		poly(shadow, 7, 3, 28, 3, 41, 16, 41, 42, 7, 42)
		poly(bright, 9, 5, 27, 5, 27, 18, 38, 18, 38, 40, 9, 40)
		poly(s.accent, 29, 7, 37, 16, 29, 16)
		fill(mid, 12, 12, 10, 10)
		fill(mid, 12, 25, 23, 4)
		fill(s.accent, 12, 32, 15, 4)
	case "ending": // Cinema clapper
		round(shadow, 4, 19, 39, 24, 3)
		round(bright, 6, 21, 35, 19, 3)
		poly(s.accent, 4, 12, 37, 4, 42, 14, 7, 23)
		for k := 0; k < 4; k++ {
			ln(shadow, 3, 12+7*k, 19-k*2, 8+7*k, 12-k*2)
		}
		poly(mid, 21, 25, 21, 36, 31, 31)
	case "arcade": // Joystick, button and cabinet deck
		poly(shadow, 2, 33, 9, 24, 31, 24, 46, 32, 43, 41, 5, 43)
		poly(s.accent, 4, 32, 11, 26, 33, 26, 43, 32, 38, 38, 8, 39)
		circle(bright, 35, 31, 4)
		ln(shadow, 6, 17, 29, 13, 14)
		circle(shadow, 12, 11, 9)
		circle(warm, 12, 10, 7)
		circle(bright, 10, 8, 2)
	default:
		star(23, 23, 17, bright)
	}
	// Separate contrast-safe status tag; the primary icon is never a check.
	ink := dRGB(26, 19, 36)
	p.rounded(box.X, box.Y, box.W, box.H, max(2, box.H/4), ink)
	boxPad := max(1, box.W/9)
	p.rounded(box.X+boxPad, box.Y+boxPad, box.W-2*boxPad, box.H-2*boxPad, max(2, box.H/5), bright)
	x, y, d := box.X, box.Y, box.W
	n := max(1, d/7)
	if theme == "print" {
		p.fill(x+1, y+1, d-2, d-2, dRGB(18, 25, 37))
		p.fill(x+1, y+d-2, d-2, 1, dRGB(255, 90, 108))
		ink = dRGB(145, 255, 235)
	}
	p.line(x+d*4/16, y+d*8/16, x+d*7/16, y+d*11/16, ink, n)
	p.line(x+d*7/16, y+d*11/16, x+d*12/16, y+d*5/16, ink, n)
}
