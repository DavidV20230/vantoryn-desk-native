//go:build windows && amd64

package main

import (
	"testing"
	"time"
)

func TestGameBenchmarkHoldTargetAndSource(t *testing.T) {
	now := time.Now()
	w := &pmServiceWorker{pid: 77, hwnd: 1}
	a := &Application{gameTargetPID: 77, pmFPSWorker: w, pmFPS: fpsSnapshot{Updated: now, Active: true}, handles: map[string]uintptr{"gaming": 1}}
	b := &a.gameBench
	a.startGameBenchmark(1, now)
	if b.status != "baseline" || b.running {
		t.Fatal("B started without A")
	}
	a.startGameBenchmark(0, now)
	if !b.running || !w.benchmarkSampling.Load() {
		t.Fatal("A not armed")
	}
	capture := func(chain, base uint64, focus bool) {
		b.ingest(pmServiceResult{benchNow: base, benchFreq: 1000, benchChain: chain, epoch: 123, benchQPC: []uint64{base - 1}}, true, focus)
		times := []uint64{base}
		for i := 1; i <= 1000; i++ {
			times = append(times, base+uint64(20*i))
		}
		for off := 0; off < 1000; off += 25 {
			b.ingest(pmServiceResult{benchNow: base, benchFreq: 1000, benchChain: chain, epoch: 123, benchQPC: times[off : off+26]}, true, focus)
		}
	}
	capture(100, 50000, false)
	if b.running || w.benchmarkSampling.Load() || b.status != "A" || b.scores[0].frames != 1000 || b.scores[0].avg != 50 || b.scores[0].p95 != 20 || b.scores[1].frames != 0 {
		t.Fatalf("bad A %+v", b)
	}
	a.startGameBenchmark(1, now)
	b.ingest(pmServiceResult{benchNow: 70001, benchFreq: 1000, benchChain: 99, benchQPC: []uint64{70000}}, true, true)
	if b.running || b.status != "mismatch" || b.scores[1].frames != 0 {
		t.Fatal("wrong chain accepted")
	}
	a.startGameBenchmark(1, now)
	capture(100, 80000, true)
	if b.running || b.status != "B" || b.scores[1].avg != 50 || b.modes[0] || !b.modes[1] {
		t.Fatalf("bad B %+v", b)
	}
	a.pmFPSWorker = &pmServiceWorker{pid: 77, hwnd: 1}
	a.startGameBenchmark(1, now)
	if b.running || b.status != "mismatch" {
		t.Fatal("new provider session accepted")
	}
}

func TestGameBenchmarkRejectsFocusAndModeChanges(t *testing.T) {
	v := pmServiceResult{benchNow: 1000, benchFreq: 1000, benchChain: 25, benchQPC: []uint64{1000}}
	for _, tt := range []struct {
		focus, lean bool
		status      string
	}{{false, false, "foreground"}, {true, true, "mode"}} {
		b := gameBenchmark{running: true}
		b.ingest(v, false, false)
		if b.cutoff != 0 || !b.running {
			t.Fatal("started before foreground")
		}
		b.ingest(v, true, false)
		if b.cutoff == 0 || !b.running {
			t.Fatal("did not enter run")
		}
		b.ingest(v, tt.focus, tt.lean)
		if b.running || b.status != tt.status || b.scores[0].frames != 0 {
			t.Fatalf("did not discard: %+v", b)
		}
	}
}

func TestGameBenchmarkLinkAndActionsFitReport(t *testing.T) {
	for _, w := range []int{360, 540, 880} {
		for _, h := range []int{420, 504} {
			link, back, actions := benchLink(w), benchBack(w), benchActions(w, h)
			if link.X+link.W > back.X || actions[0].X+actions[0].W > actions[1].X || actions[1].X+actions[1].W > w || h-87 < 330 {
				t.Fatalf("A/B control geometry overflow: %d %d", w, h)
			}
		}
	}
}
