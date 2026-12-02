//go:build windows

package main

// Catgirl mouths are drawn as small, hard-edged patterns on the native
// sprite grid. Locate the old ink inside the skin band first, so the
// pattern tracks the original head pose rather than the window origin.
type mimiMouthMark struct{ x, y, w, h, count, score int }

func mimiMouthSkin(p []byte, x, y int) bool {
	if x < 0 || x >= petSize || y < 0 || y >= petSize {
		return false
	}
	i := 4 * (y*petSize + x)
	r, g, b, a := int(p[i+2]), int(p[i+1]), int(p[i]), int(p[i+3])
	return a >= 242 && r >= 223 && g >= 138 && g <= 229 && b >= 125 && b <= 228 && r-g >= 22 && r-b >= 20
}
func mimiMouthInk(p []byte, x, y int) bool {
	i := 4 * (y*petSize + x)
	return p[i+3] >= 239 && p[i+2] < 111 && p[i+1] < 70 && p[i] < 116
}
func findMimiGirlMouth(p []byte, names ...string) (mimiMouthMark, bool) {
	if len(p) != petSize*petSize*4 {
		return mimiMouthMark{}, false
	}
	const x0, y0, w, h = 70, 110, 82, 70
	var seen [w * h]bool
	var queue [w * h]int
	var best mimiMouthMark
	profile := len(names) > 0 && (names[0] == "left" || names[0] == "right")
	for j := 0; j < w*h; j++ {
		if seen[j] {
			continue
		}
		seen[j] = true
		x, y := x0+j%w, y0+j/w
		if !mimiMouthInk(p, x, y) {
			continue
		}
		l, r, t, b := x, x, y, y
		queue[0] = j
		size := 1
		for a := 0; a < size; a++ {
			k := queue[a]
			u, v := k%w, k/w
			l, r = min(l, x0+u), max(r, x0+u)
			t, b = min(t, y0+v), max(b, y0+v)
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx == 0 && dy == 0 {
						continue
					}
					xx, yy := u+dx, v+dy
					if xx < 0 || xx >= w || yy < 0 || yy >= h {
						continue
					}
					z := yy*w + xx
					if !seen[z] {
						seen[z] = true
						if mimiMouthInk(p, x0+xx, y0+yy) {
							queue[size] = z
							size++
						}
					}
				}
			}
		}
		ww, hh := r-l+1, b-t+1
		if ww < 1 || ww > 12 || hh > 7 || size < 1 || size > 42 || l == x0 || r == x0+w-1 || t == y0 || b == y0+h-1 {
			continue
		}
		// Reject cheek, eye, hair, chin and props: require peach skin above,
		// on both sides, and across the row below the ink.
		cx, cy := (l+r)/2, (t+b)/2
		up, down, left, right := 0, 0, 0, 0
		for u := l; u <= r; u++ {
			if mimiMouthSkin(p, u, t-1) || mimiMouthSkin(p, u, t-2) {
				up++
			}
			if mimiMouthSkin(p, u, b+1) || profile && mimiMouthSkin(p, u, b+2) {
				down++
			}
		}
		for v := t; v <= b; v++ {
			if mimiMouthSkin(p, l-1, v) || mimiMouthSkin(p, l-2, v) {
				left++
			}
			if mimiMouthSkin(p, r+1, v) || mimiMouthSkin(p, r+2, v) {
				right++
			}
		}
		if up*3 < ww*2 || down*3 < ww*2 || (left == 0 || right == 0) && !(profile && ww <= 5 && (cx < 100 || cx > 123) && left+right > 0) {
			continue
		}
		score := 120 + 9*(up+down+left+right) + min(size, 15)*2 - 2*absMimi(cx-110) - absMimi(cy-125) - 3*absMimi(ww-6)
		if score > best.score {
			best = mimiMouthMark{l, t, ww, hh, size, score}
		}
	}
	return best, best.score > 0
}

var mimiMouthSmile = [3]string{".....", "x...x", ".xxx."}
var mimiMouthSide = [3]string{".....", "x.x..", ".x..."}
var mimiMouthSoft = [3]string{".....", ".....", "xxxxx"}

// Calibration uses an integer translation only. A turned head uses the
// same pixel size and a narrower stencil rather than rescaling the mouth.
// If a cup, hand, or the transformation flash hides the mouth, retain that
// frame's occlusion instead of drawing ink on top of the object.
func mimiKeepsAuthoredTurnMouth(name string) bool {
	return name == "look" || name == "no" || name == "left" || name == "right"
}

func settleMimiGirlMouth(p []byte, name string) bool {
	if mimiKeepsAuthoredTurnMouth(name) {
		// The painted cheeks and lips change with the actual perspective.
		// A generic front-facing stamp can undo the authored profile.
		return false
	}
	m, ok := findMimiGirlMouth(p, name)
	if !ok {
		return false
	}
	cx := m.x + (m.w-1)/2
	base := m.y + m.h - 1
	pat := mimiMouthSmile
	if name == "sleep" {
		pat = mimiMouthSoft
	}
	x0 := cx - 2
	if (name == "left" || name == "right") && (cx < 99 || cx > 123) {
		pat = mimiMouthSide
		x0 = cx - 1
	}
	// Try the closest integer cells only. Never stamp over a prop or chin.
	fit := func(xx, bb int) bool {
		for y, row := range pat {
			for x, c := range row {
				sx, sy := xx+x, bb-2+y
				if c == 'x' && !mimiMouthSkin(p, sx, sy) && !(sx >= m.x && sx < m.x+m.w && sy >= m.y && sy < m.y+m.h && mimiMouthInk(p, sx, sy)) {
					return false
				}
			}
		}
		return true
	}
	if !fit(x0, base) {
		found := false
		for _, off := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {-1, -1}, {1, -1}, {0, 1}} {
			if fit(x0+off[0], base+off[1]) {
				x0 += off[0]
				base += off[1]
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	skin := [4]byte{184, 193, 255, 255}
	for x := m.x; x < m.x+m.w; x++ {
		if mimiMouthSkin(p, x, m.y+m.h) {
			i := 4 * ((m.y+m.h)*petSize + x)
			copy(skin[:], p[i:i+4])
			break
		}
	}
	for y := m.y; y < m.y+m.h; y++ {
		for x := m.x; x < m.x+m.w; x++ {
			if mimiMouthInk(p, x, y) {
				i := 4 * (y*petSize + x)
				copy(p[i:i+4], skin[:])
			}
		}
	}
	// Fractional rotation can split a corner into a separate ink speck.
	// Clear only those neighbors surrounded by skin on all four sides;
	// the face outline and a cup edge are left intact.
	var stray [30]int
	n := 0
	for y := max(108, m.y-2); y <= min(179, m.y+m.h+1); y++ {
		for x := max(70, cx-6); x <= min(151, cx+6); x++ {
			if n == len(stray) || !mimiMouthInk(p, x, y) {
				continue
			}
			if (mimiMouthSkin(p, x-1, y) || mimiMouthSkin(p, x-2, y)) &&
				(mimiMouthSkin(p, x+1, y) || mimiMouthSkin(p, x+2, y)) &&
				(mimiMouthSkin(p, x, y-1) || mimiMouthSkin(p, x, y-2)) &&
				(mimiMouthSkin(p, x, y+1) || mimiMouthSkin(p, x, y+2)) {
				stray[n] = 4 * (y*petSize + x)
				n++
			}
		}
	}
	for _, i := range stray[:n] {
		copy(p[i:i+4], skin[:])
	}
	for y, row := range pat {
		for x, c := range row {
			if c == 'x' {
				i := 4 * ((base-2+y)*petSize + x0 + x)
				p[i], p[i+1], p[i+2], p[i+3] = 53, 24, 48, 255
			}
		}
	}
	return true
}
