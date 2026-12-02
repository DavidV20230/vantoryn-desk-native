package main

import (
	"math"
	"testing"
)

func TestBenchmarkSeriesDoesNotDoubleCountWindows(t *testing.T) {
	var s benchSeries
	const freq, cut = uint64(1000), uint64(10000)
	frames := []uint64{cut - 100, cut - 1, cut}
	for i := 1; i <= 1200; i++ {
		frames = append(frames, cut+uint64(i*17))
	}
	for i := 10; i <= len(frames); i += 10 {
		if i >= 20 {
			complete, ok := s.record(frames[i-20:i], cut, freq)
			if !ok {
				t.Fatal("overlapping frames marked as dropped")
			}
			if complete {
				break
			}
		}
	}
	got := s.score()
	if got.frames != 1177 || math.Abs(got.avg-1000.0/17) > 1e-8 || got.low1 != got.avg || got.p95 != 17 {
		t.Fatalf("not raw adjacent or counted duplicate: %+v", got)
	}
	if s.elapsedMS() < 20000 || s.elapsedMS() > 20017 {
		t.Fatalf("bad duration: %d", s.elapsedMS())
	}
}

func TestBenchmarkSeriesStrictGapsAndSlowTail(t *testing.T) {
	var s benchSeries
	if _, ok := s.record([]uint64{100, 110, 120}, 100, 1000); !ok {
		t.Fatal("initial step")
	}
	if _, ok := s.record([]uint64{140, 150}, 100, 1000); ok {
		t.Fatal("missing boundary was silently treated as a slow frame")
	}
	if s.score().frames != 0 {
		t.Fatal("tiny sample got a score")
	}
	s.ms = make([]float64, 200)
	for i := range s.ms {
		s.ms[i] = 10
	}
	s.ms[1], s.ms[4], s.ms[8] = 80, 100, 900
	got := s.score()
	if got.p95 != 10 || got.low1 != 2 || got.avg >= 100 {
		t.Fatalf("lost real slow frames: %+v", got)
	}
}
