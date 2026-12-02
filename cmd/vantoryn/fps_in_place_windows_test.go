//go:build windows && amd64

package main

import (
	"math"
	"testing"
)

func TestLiveFPSGraphMakesDropVisible(t *testing.T) {
	lo, hi := liveFPSTrendScale(130, 200)
	plot := pickerRect{14, 20, 280, 60}
	x0, y0 := liveFPSTrendPoint(plot, 0, 2, 200, lo, hi)
	x1, y1 := liveFPSTrendPoint(plot, 1, 2, 130, lo, hi)
	if x0 != plot.X || x1 <= x0 || x1-x0 > 6 || y1-y0 < 34 {
		t.Fatalf("graph not rolling or drop compressed: %d %d %d %d", x0, y0, x1, y1)
	}
}
func TestServiceLiveSlowFrameStats(t *testing.T) {
	q := []uint64{1000}
	for i := 0; i < 100; i++ {
		d := uint64(5)
		if i >= 90 {
			d = 10
		}
		if i == 99 {
			d = 50
		}
		q = append(q, q[len(q)-1]+d)
	}
	l, p := serviceFrameTimes(q, 1000)
	if math.Abs(l-20) > .01 || math.Abs(p-10) > .01 {
		t.Fatalf("bad low and percentile: %.2f %.2f", l, p)
	}
	if l, p = serviceFrameTimes(q[:7], 1000); l != 0 || p != 0 {
		t.Fatal("insufficient frame times shouldn't show a score")
	}
}
func TestNativeFPSOptionsFitMinimumPanel(t *testing.T) {
	for i := 0; i < 8; i++ {
		r := gameOptionRow(360, i)
		if r.Y+r.H > 420 || r.X+r.W > 360 {
			t.Fatalf("row %d clipped: %+v", i, r)
		}
	}
}
