//go:build windows

package main

import (
	"math"
)

type mimiSwapArc struct {
	x, y, s int
	color   [3]byte
}

func mimiSwapSpark(dst []byte, x, y, r int, c [3]byte) {
	if x < 6 || x > petSize-7 || y < 6 || y > petSize-7 {
		return
	}
	for i := -r; i <= r; i++ {
		for _, p := range [][2]int{{x + i, y}, {x, y + i}} {
			n := (p[1]*petSize + p[0]) * 4
			if dst[n+3] != 0 {
				continue
			}
			dst[n], dst[n+1], dst[n+2], dst[n+3] = c[0], c[1], c[2], 255
		}
	}
}

// One silhouette per tick. The old bright centre diamond is replaced by
// two quiet side trails anchored around the form's stable floor line.
// The gesture leads the swap rather than holding a static portrait.
func mimiSwapPose(base []byte, i, total, change int, forward bool) []byte {
	dst := make([]byte, len(base))
	p := float64(i) / float64(total-1)
	pre := float64(change) / float64(total-1)
	floor := 216
	up := 0.
	if p < pre {
		k := p / pre
		up = -3.2 * math.Sin(k*math.Pi) * petSmooth(k/.3)
	} else {
		k := (p - pre) / (1 - pre)
		up = 2.4 * math.Sin(k*math.Pi*1.55) * math.Pow(1-k, 2)
	}
	for y := 0; y < petSize; y++ {
		v := max(0., min(1., float64(floor-y)/107))
		sy := int(math.Round(float64(y) - up*v))
		if sy >= 0 && sy < petSize {
			copy(dst[y*petSize*4:(y+1)*petSize*4], base[sy*petSize*4:(sy+1)*petSize*4])
		}
	}
	d := i - change
	if -3 <= d && d <= 3 {
		// A narrow colour cluster travels around the outside of the outline at
		// the hand-off. It never paints over eyes, seams, or props.
		for y := 40; y < 212; y++ {
			lo, hi := petSize, -1
			for x := 32; x < petSize-30; x++ {
				if dst[(y*petSize+x)*4+3] >= 224 {
					lo = min(lo, x)
					hi = max(hi, x)
				}
			}
			if hi < 0 || (y+2*i)%12 >= 5 {
				continue
			}
			c := [3]byte{172, 222, 255}
			if d >= 0 {
				c = [3]byte{219, 173, 244}
			}
			mimiSwapSpark(dst, lo-4, y, 1, c)
			mimiSwapSpark(dst, hi+4, y, 1, c)
		}
	}
	color := [3]byte{154, 212, 250}
	if !forward {
		color = [3]byte{231, 157, 220}
	}
	for j := 0; j < 5; j++ {
		phase := p - float64(j)*.043 - .105
		if phase < 0 || phase > .42 {
			continue
		}
		q := phase / .42
		y := 198 - int(152*q)
		if !forward {
			y = 44 + int(150*q)
		}
		for dir := -1; dir <= 1; dir += 2 {
			x := 113 + dir*(63+int(15*math.Sin(q*math.Pi))+j*2)
			rad := 1
			if q > .2 && q < .8 && j%2 == 0 {
				rad = 2
			}
			mimiSwapSpark(dst, x, y+dir*4, rad, color)
		}
	}
	return dst
}

func mimiNewSwapTiming(s *mimiSpriteSet) {
	// Retain the source catalogue/art inspection slots and canonical end
	// points. Reuse other slots instead of keeping a second full atlas alive.
	slots := make([]int, 0, len(s.pixels))
	for i := range s.pixels {
		if i != s.black && i != s.girl && (i < 57 || i > 93) {
			slots = append(slots, i)
		}
	}
	n := 0
	makeSequence := func(forward bool, total, change int) []int {
		from, to := s.black, s.girl
		if !forward {
			from, to = to, from
		}
		seq := make([]int, total)
		seq[0] = from
		for i := 1; i < total-1; i++ {
			if i%2 == 0 && i != change {
				seq[i] = seq[i-1]
				continue
			}
			sprite := s.pixels[from]
			if i >= change {
				sprite = s.pixels[to]
			}
			if n >= len(slots) {
				slots = append(slots, len(s.pixels))
				s.pixels = append(s.pixels, nil)
			}
			seq[i] = slots[n]
			if forward {
				s.pixels[slots[n]] = mimiC190Starlight(sprite, i, total, change)
			} else {
				s.pixels[slots[n]] = mimiSwapPose(sprite, i, total, change, false)
			}
			n++
		}
		// Last frames rest on the original, unedited pose.
		for i := total - 5; i < total; i++ {
			seq[i] = to
		}
		return seq
	}
	s.timing.Frames = makeSequence(true, 127, 57)
	s.timing.ReverseFrames = makeSequence(false, 79, 33)
}
