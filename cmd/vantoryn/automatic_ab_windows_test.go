//go:build windows && amd64

package main

import (
	"math"
	"testing"
	"time"
)

func TestAutomaticGameBenchmarkRunsBothStages(t *testing.T) {
	now := time.Now()
	w := &pmServiceWorker{pid: 77, hwnd: 1}
	a := &Application{gameTargetPID: 77, pmFPSWorker: w, pmFPS: fpsSnapshot{Updated: now, Active: true}, handles: map[string]uintptr{"gaming": 1}}
	b := &a.gameBench
	a.beginAutomaticBenchmark(now)
	if !b.running || !b.auto || b.slot != 0 || !w.benchmarkSampling.Load() {
		t.Fatal("one click did not arm A")
	}
	capture := func(base, step uint64, lean bool) {
		b.ingest(pmServiceResult{benchNow: base, benchFreq: 1000, benchChain: 5, epoch: 123, benchQPC: []uint64{base - 1}}, true, lean)
		for x := base; x < base+20000 && b.running; {
			seq := []uint64{x}
			for i := 1; i <= 5; i++ {
				seq = append(seq, x+uint64(i)*step)
			}
			b.ingest(pmServiceResult{benchNow: x, benchFreq: 1000, benchChain: 5, epoch: 123, benchQPC: seq}, true, lean)
			x = seq[len(seq)-1]
		}
	}
	capture(10000, 20, false)
	if b.status != "A" || b.scores[0].avg != 50 {
		t.Fatalf("A incomplete: %+v", b)
	}
	a.advanceAutomaticBenchmark(now.Add(20 * time.Second))
	if !b.running || b.slot != 1 || b.readyAt.IsZero() || !w.benchmarkSampling.Load() {
		t.Fatalf("A did not arm B: %+v", b)
	}
	capture(32000, 10, true)
	a.advanceAutomaticBenchmark(now.Add(42 * time.Second))
	if b.running || b.auto || w.benchmarkSampling.Load() || b.status != "B" || b.scores[1].avg != 100 || !b.modes[1] {
		t.Fatalf("B or cleanup failed: %+v", b)
	}
}
func TestLivePercentilesUseRecentChosenChain(t *testing.T) {
	const now = uint64(7000)
	var f []pmServiceFrame
	for i := uint64(0); i <= 60; i++ {
		f = append(f, pmServiceFrame{8, now - 1200 + i*20})
	}
	for i := uint64(0); i <= 140; i++ {
		p := now - 1400 + i*10
		if i == 75 {
			p += 5
		}
		f = append(f, pmServiceFrame{9, p}, pmServiceFrame{9, p})
	}
	f = append(f, pmServiceFrame{9, now - 4500})
	lo, p := serviceRecentFrameTimes(f, 9, now, 1000)
	if math.Abs(lo-80) > .01 || math.Abs(p-10) > .01 {
		t.Fatalf("unexpected stats %.2f %.2f", lo, p)
	}
	lo, p = serviceRecentFrameTimes(f, 8, now, 1000)
	if lo != 0 || p != 20 {
		t.Fatalf("1%% Low needs 100 intervals, independent P95: %v %v", lo, p)
	}
}

func TestAutomaticGameBenchmarkWaitsForCorrectModeAndRecoversThisStage(t *testing.T) {
	b := gameBenchmark{auto: true, running: true, slot: 1, scores: [2]benchScore{{frames: 1000, avg: 50}, {}}}
	event := func(base, chain uint64) pmServiceResult {
		return pmServiceResult{benchNow: base, benchFreq: 1000, benchChain: chain, epoch: 1, benchQPC: []uint64{base - 1}}
	}
	b.ingest(event(1000, 11), true, false)
	if b.cutoff != 0 {
		t.Fatal("started B while the A mode was still active")
	}
	b.ingest(event(2000, 11), true, true)
	b.ingest(pmServiceResult{benchNow: 2020, benchFreq: 1000, benchChain: 11, epoch: 1, benchQPC: []uint64{2000, 2020}}, true, true)
	b.ingest(event(3000, 11), false, false)
	if b.status != "paused" || !b.running || b.scores[0].frames != 1000 || b.series.elapsedMS() != 0 {
		t.Fatal("brief focus loss should reset only the B samples")
	}
	b.ingest(event(4000, 12), true, true)
	b.ingest(event(5000, 13), true, true)
	if b.status != "reacquire" || !b.running || b.cutoff != 0 || b.scores[0].frames != 1000 {
		t.Fatal("swapchain change should reacquire only the current stage")
	}
	b.ingest(event(6000, 13), true, true)
	for start := uint64(6000); start < 26000; {
		stamps := []uint64{start, start + 20, start + 40, start + 60, start + 80, start + 100}
		b.ingest(pmServiceResult{benchNow: stamps[5], benchFreq: 1000, benchChain: 13, epoch: 1, benchQPC: stamps}, true, true)
		start = stamps[5]
	}
	if b.running || b.status != "B" || b.scores[1].frames != 1000 || b.scores[1].avg != 50 || !b.modes[1] {
		t.Fatalf("no valid 20-second result after reacquire: %+v", b)
	}
}
