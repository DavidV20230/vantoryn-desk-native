package main

import (
	"testing"
	"time"
)

func TestGamingLatencyUsesTimedSamplesAndKeepsProbeGaps(t *testing.T) {
	now := time.Date(2026, 11, 28, 5, 0, 0, 0, time.UTC)
	history := []gamingLatencySample{
		{now.Add(-11 * time.Minute), 999},
		{now.Add(-2 * time.Minute), 21},
		{now.Add(-100 * time.Second), 39},
		{now.Add(-80 * time.Second), 0},
		{now.Add(-60 * time.Second), 24},
		{now, 56},
		{now.Add(time.Second), 111},
	}
	recent := gamingRecentLatency(history, now)
	s := summarizeGamingLatency(recent)
	if len(recent) != 5 || s.count != 4 || s.min != 21 || s.max != 56 || s.avg != 35 || s.p95 != 56 || !s.last.at.Equal(now) {
		t.Fatalf("unexpected visible history or summary: %v / %+v", recent, s)
	}
	if !gamingLatencyContinuous(recent[0], recent[1]) || gamingLatencyContinuous(recent[1], recent[2]) || gamingLatencyContinuous(recent[2], recent[3]) || gamingLatencyContinuous(recent[3], recent[4]) {
		t.Fatal("only adjacent successful probes should be joined")
	}
	plot := pickerRect{10, 10, 101, 22}
	if x := gamingLatencyX(plot, now.Add(-5*time.Minute), now); x != 60 {
		t.Fatalf("five-minute mark not centered: %d", x)
	}
	if x := gamingLatencyX(plot, now.Add(-2*time.Minute), now); x != 90 {
		t.Fatalf("actual time not preserved: %d", x)
	}
	if x := gamingLatencyX(plot, now, now); x != 110 {
		t.Fatalf("latest valid sample misplaced: %d", x)
	}
}

func TestGamingLatencyP95ExcludesAnIsolatedTopValueWhenSampleSupportsIt(t *testing.T) {
	points := make([]gamingLatencySample, 20)
	for i := range points {
		points[i].ms = float64(i + 1)
	}
	points[len(points)-1].ms = 400
	s := summarizeGamingLatency(points)
	if s.p95 != 19 || s.max != 400 {
		t.Fatalf("bad nearest-rank p95/peak: %+v", s)
	}
}
