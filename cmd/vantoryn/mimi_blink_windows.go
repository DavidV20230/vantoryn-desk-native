//go:build windows

package main

import "time"

// Pixel eyelids use explicit, integer-height poses. The gold star on the
// covered eye is a separate design element and is never used as eyelid ink.
type mimiEyeAnchor struct{ x, y, iris int }

// The artist's previous four shape levels are preserved. Resample their
// exposure (fast lid down, faster release from full closure, soft reopening)
// without interpolating eye ink or moving the gold star.
func mimiBlinkLevel(elapsed time.Duration) int {
	if elapsed < 0 {
		return 0
	}
	ms := (elapsed.Milliseconds() + 1110) % 4230
	switch {
	case ms < 17:
		return 0
	case ms < 34:
		return 1
	case ms < 51:
		return 2
	case ms < 68:
		return 3
	case ms < 123:
		return 4
	case ms < 146:
		return 3
	case ms < 179:
		return 2
	case ms < 211:
		return 1
	default:
		return 0
	}
}

func mimiMotionBlinkLevel(name string, i, n int) int {
	if n < 2 || i < 2 || i >= n-2 {
		return 0
	}
	v := 1000 * i / (n - 1)
	switch name {
	case "sleep":
		// Runtime holds the sleep pose at its two-thirds mark; waking plays
		// that same envelope in reverse before releasing to the idle sprite.
		return clamp(min((v-306)/29, (973-v)/20), 0, 4)
	case "yes":
		return max(mimiEyeStroke(v, 202, 270, 292, 369), mimiEyeStroke(v, 588, 650, 670, 733))
	case "tea":
		return mimiEyeStroke(v, 412, 475, 564, 645)
	}
	return 0
}
func mimiEyeStroke(at, a, b, c, d int) int {
	if at < a || at > d {
		return 0
	}
	if at < b {
		return (at - a) * 4 / max(1, b-a)
	}
	if at <= c {
		return 4
	}
	return (d - at) * 4 / max(1, d-c)
}

func anchorMimiGirlEye(p []byte) (mimiEyeAnchor, bool) {
	if len(p) < petSize*petSize*4 {
		return mimiEyeAnchor{}, false
	}
	// C131 mouth ink is an unambiguous local marker even in tilted poses. If
	// a prop hides it we leave the entire expression alone.
	xx, yy, num := 0, 0, 0
	for y := 111; y <= 164; y++ {
		for x := 69; x <= 151; x++ {
			i := (y*petSize + x) * 4
			if p[i] == 53 && p[i+1] == 24 && p[i+2] == 48 && p[i+3] == 255 {
				xx += x
				yy += y
				num++
			}
		}
	}
	mx, my := 0, 0
	if num >= 3 && num <= 5 {
		mx, my = (xx+num/2)/num, (yy+num/2)/num
	} else {
		var ok bool
		mx, my, ok = mimiEyeCheekFallback(p)
		if !ok {
			return mimiEyeAnchor{}, false
		}
	}
	// Never touch the star. We locate it only as a second anchor.
	sx, sy, ns := 0, 0, 0
	for y := my - 24; y <= my-9; y++ {
		for x := mx + 6; x <= mx+22; x++ {
			i := 4 * (y*petSize + x)
			if p[i+3] >= 246 && p[i+2] >= 224 && p[i+1] >= 188 && p[i] < 124 {
				sx += x
				sy += y
				ns++
			}
		}
	}
	if ns < 4 || ns > 70 {
		return mimiEyeAnchor{}, false
	}
	sx, sy = sx/ns, sy/ns
	refX, refY := sx-27, sy+2
	gx, gy, count := 0, 0, 0
	for y := refY - 4; y <= refY+4; y++ {
		for x := refX - 7; x <= refX+7; x++ {
			i := 4 * (y*petSize + x)
			r, g, b := int(p[i+2]), int(p[i+1]), int(p[i])
			if p[i+3] >= 240 && g >= 137 && g >= r-20 && g > b+46 {
				gx += x
				gy += y
				count++
			}
		}
	}
	eye := mimiEyeAnchor{refX, refY, count}
	if count >= 13 {
		eye.x, eye.y = gx/count, gy/count
	}
	if eye.x < 55 || eye.x > sx-15 || sx-eye.x > 37 || eye.y < 91 || eye.y+6 >= my {
		return mimiEyeAnchor{}, false
	}
	return eye, true
}

func mimiEyeCheekFallback(p []byte) (int, int, bool) {
	// A raised cup can hide the mouth while the eye and star are still
	// visible. Register against the skin-only top of the cheek in that case.
	bestScore, bestX, bestY := 0, 0, 0
	for y := 112; y <= 149; y++ {
		for x := 71; x < 147; {
			if !mimiMouthSkin(p, x, y) {
				x++
				continue
			}
			start := x
			for x < 147 && mimiMouthSkin(p, x, y) {
				x++
			}
			width := x - start
			if width < 16 || width > 42 {
				continue
			}
			mx := start + (width-1)/2
			ok := mimiMouthSkin(p, mx, y+1) || mimiMouthSkin(p, mx+3, y+1)
			score := width*7 - 2*absMimi(mx-108) - absMimi(y-122)
			if ok && score > bestScore {
				bestScore, bestX, bestY = score, mx, y+4
			}
		}
	}
	return bestX, bestY, bestScore > 0
}

// Enforce a visibly soft final lash and progressively occlude the iris.
// No full-frame filters, alpha changes, mouth edits, hair/clip edits, or extra
// pixels outside the original face/eyelid are introduced.
func paintMimiGirlBlink(p []byte, level int, baked bool) bool {
	eye, ok := anchorMimiGirlEye(p)
	if !ok {
		return false
	}
	level = clamp(level, 0, 4)
	if baked && eye.iris < 10 {
		level = 4
	}
	if level == 0 {
		return false
	}
	cx, cy := eye.x, eye.y
	match := func(i int) bool {
		r, g, b := int(p[i+2]), int(p[i+1]), int(p[i])
		return p[i+3] >= 242 && (((g >= 108 && r >= 120 && g > b+25 && b <= 152) || (r == 105 && g == 113 && b == 79)) || (r < 117 && g < 70 && b < 125) || (r >= 204 && g >= 126 && g <= 226 && b >= 116 && b <= 213) || (r >= 115 && g < 128 && b >= 91 && b <= 181))
	}
	skin := [3]byte{184, 193, 255} // premultiplied, opaque peach
	shadow := [3]byte{164, 171, 251}
	lash := [3]byte{63, 27, 58}
	softTip := [3]byte{106, 56, 99}
	lineY := [5]int{0, -2, -1, 0, 1}[level]
	width := [5]int{0, 5, 6, 6, 5}[level]
	changed := false
	for dx := -8; dx <= 8; dx++ {
		edge := absMimi(dx)
		if edge > width+1 && level != 4 {
			continue
		}
		dyLine := lineY
		if edge >= width-1 {
			dyLine--
		}
		bottom := 4
		if level == 4 {
			bottom = 5
		}
		for dy := -3; dy <= bottom; dy++ {
			if edge > width && dy != dyLine && level != 4 {
				continue
			}
			if dy > dyLine && level < 4 {
				continue
			}
			i := 4 * ((cy+dy)*petSize + cx + dx)
			if level == 4 && edge > width+1 {
				r, g, b := int(p[i+2]), int(p[i+1]), int(p[i])
				if g < 108 || r < 120 || g <= b+25 || b > 152 {
					continue
				}
			}
			if !match(i) {
				continue
			}
			source := skin
			if dy == dyLine {
				source = lash
				if edge >= width {
					source = softTip
				}
			} else if dy == dyLine-1 && edge < width-1 {
				source = shadow
			}
			a := int(p[i+3])
			p[i], p[i+1], p[i+2] = byte((int(source[0])*a+127)/255), byte((int(source[1])*a+127)/255), byte((int(source[2])*a+127)/255)
			changed = true
		}
	}
	return changed
}
