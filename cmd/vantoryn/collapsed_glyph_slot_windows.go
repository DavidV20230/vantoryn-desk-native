//go:build windows

package main

// A single slot per theme, shared by all built-in and custom-site icons.
// Its occupied mask is the union of opaque and antialiased sprite pixels.
type collapsedGlyphSlot struct {
	x, y, size int
	clear      [edgeTabH]uint64
}

func buildCollapsedGlyphCoverage() [23][22]uint64 {
	var coverage [23][22]uint64
	seen := make(map[string]bool, len(iconNames))
	for _, name := range iconNames {
		if seen[name] {
			continue
		}
		seen[name] = true
		mask := loadIconMask(name)
		if mask == nil {
			continue
		}
		for n := 16; n <= 22; n++ {
			top := (n - 16) * (n + 15) / 2
			for y := 0; y < n; y++ {
				for x := 0; x < n; x++ {
					if mask.GrayAt(x, y+top).Y != 0 {
						coverage[n][y] |= 1 << x
					}
				}
			}
		}
	}
	return coverage
}

func fitCollapsedGlyphSlot(key string, interior [edgeTabH]uint64, coverage [23][22]uint64) collapsedGlyphSlot {
	// The ranch roof/grass/side walls are separate from the door's clear area.
	// Use a slight downward optical offset there rather than clipping the roof.
	aimY := edgeTabH / 2
	maxSize := 21
	if key == "tankobon" {
		aimY += 3
		maxSize = 20
	}
	for size := maxSize; size >= 16; size-- {
		cx, cy := (edgeTabW-size)/2, aimY-size/2
		best := collapsedGlyphSlot{}
		score := 10000
		for dy := -4; dy <= 4; dy++ {
			for dx := -3; dx <= 3; dx++ {
				x, y := cx+dx, cy+dy
				if x <= 0 || y <= 0 || x+size >= edgeTabW || y+size >= edgeTabH {
					continue
				}
				dist := dx*dx + dy*dy
				if dist >= score {
					continue
				}
				var clear [edgeTabH]uint64
				good := true
				for i := 0; i < size; i++ {
					w := coverage[size][i] << x
					if w&^interior[y+i] != 0 {
						good = false
						break
					}
					if key == "tankobon" && w != 0 {
						// Roof materials end at row 12, grass begins at 32,
						// and door posts live at x=4..5 / x=31..32.
						const door = ((1 << 21) - 1) << 9
						if y+i < 14 || y+i >= 31 || w&^door != 0 {
							good = false
							break
						}
					}
					margin := w | w<<1 | w>>1
					clear[y+i-1] |= margin
					clear[y+i] |= margin
					clear[y+i+1] |= margin
				}
				for row, mask := range clear {
					if mask&^interior[row] != 0 {
						good = false
						break
					}
				}
				if good {
					best = collapsedGlyphSlot{x: x, y: y, size: size, clear: clear}
					score = dist
				}
			}
		}
		if best.size > 0 {
			return best
		}
	}
	return collapsedGlyphSlot{}
}
