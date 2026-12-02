package main

import "math"

// Side rails stay vertical; card materials and corner details remain themed.
func (g pickerGeometry) railPair(i, y, h int) pickerRect {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	margin, gap := s(10), s(5)
	band := pickerRect{g.LeftX + margin, y, g.LeftW - 2*margin - s(8), h}
	w := max(0, (band.W-gap)/2)
	return pickerRect{band.X + (i%2)*(w+gap), y, w, h}
}
