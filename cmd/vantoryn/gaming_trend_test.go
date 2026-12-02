package main

import (
	"math"
	"testing"
)

func TestGamingTrendNeverMixesFPSAndNetwork(t *testing.T) {
	fps, net := []float64{59, 60, 61}, []float64{17, 19}
	for _, tc := range []struct {
		fps, net           []float64
		fresh, wantNetwork bool
		latest             float64
	}{
		{fps, net, true, false, 61},
		{fps[:1], net, true, true, 19},
		{fps[:1], net, false, false, 59},
		{nil, net, true, true, 19},
		{nil, net, false, false, 0},
		{nil, net[:1], true, true, 17},
		{[]float64{math.NaN(), 60, math.Inf(1)}, nil, true, false, 60},
	} {
		g := chooseGamingTrend(tc.fps, tc.net, tc.fresh)
		_, _, _, last := g.stats()
		got := 0.0
		if last >= 0 {
			got = g.values[last]
		}
		if g.network != tc.wantNetwork || got != tc.latest {
			t.Fatalf("got %+v %.0f; expected network=%v latest=%.0f", g, got, tc.wantNetwork, tc.latest)
		}
	}
}

func TestGamingTrendScaleContainsActualData(t *testing.T) {
	for _, p := range [][2]float64{{5, 5}, {1, 2}, {0.02, .03}, {57, 60}, {59, 1000}, {340, 400}, {100, 100}, {250, 260}, {1020, 45230}} {
		lo, hi := gamingTrendScale(p[0], p[1])
		if lo < 0 || lo > p[0] || hi < p[1] || hi <= lo {
			t.Fatalf("scale %.2f..%.2f doesn't contain %v", lo, hi, p)
		}
		x, y := gamingTrendPoint(pickerRect{10, 10, 100, 22}, 2, 3, p[1], lo, hi)
		if x != 109 || y < 10 || y > 31 {
			t.Fatalf("plot marker out of bounds: %d,%d", x, y)
		}
	}
}
