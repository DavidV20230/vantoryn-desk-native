//go:build windows

package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/performance"
)

func TestNativeGameProcessMemoryWithoutAdmin(t *testing.T) {
	pid := uint32(os.Getpid())
	start := time.Now()
	first := readGameProcess(pid, start)
	if first.pid != pid || first.created == 0 || !first.memoryValid || first.workingSet == 0 {
		t.Fatalf("expected CPU start/working set on own process: %+v", first)
	}
	time.Sleep(300 * time.Millisecond)
	second := readGameProcess(pid, time.Now()).withCPUFrom(first, 1)
	if !second.cpuValid || second.cpu < 0 || second.cpu > 100 {
		t.Fatalf("expected genuine CPU interval on own process: %+v", second)
	}
	if invalid := readGameProcess(0, time.Now()); invalid.cpuValid || invalid.memoryValid || invalid.pid != 0 {
		t.Fatalf("untargeted reading: %+v", invalid)
	}
}

func TestGameCPUInvalidatesWhenPIDReused(t *testing.T) {
	now := time.Now()
	old := gameProcessReading{pid: 2, created: 1, ticks: 2000000, at: now}
	current := gameProcessReading{pid: 2, created: 1, ticks: 7000000, at: now.Add(time.Second)}
	if v := current.withCPUFrom(old, 4); !v.cpuValid || math.Abs(v.cpu-12.5) > .001 {
		t.Fatalf("wrong normalized CPU percent: %+v", v)
	}
	current.created++
	if v := current.withCPUFrom(old, 4); v.cpuValid {
		t.Fatalf("stale PID reused: %+v", v)
	}
}

func TestHistoricalGameFPSNeverReplacesCurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "games.csv")
	content := "Application,ProcessID,SwapChainAddress,MsBetweenPresents\r\nfirst.exe,42,0x1,10\r\nsecond.exe,51,0x9,20\r\nfirst.exe,42,0x1,10\r\nsecond.exe,51,0x9,20\r\nfirst.exe,42,0x1,10\r\nsecond.exe,51,0x9,20\r\nsecond.exe,51,0x9,20\r\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	targets, err := performance.CaptureTargets(path)
	if err != nil || len(targets) != 2 || targets[0].PID != 42 || targets[1].PID != 51 {
		t.Fatalf("multigame targets: %v %v", targets, err)
	}
	r := loadHistoricalGameFPS(path, targets[0])
	if r.data.Err != nil || r.data.Active || r.data.Frames != 3 || r.data.FPS != 100 || r.data.Game != "first.exe" {
		t.Fatalf("wrong scope: %+v", r)
	}
	if r := loadHistoricalGameFPS(path, performance.CaptureTarget{}); r.data.Err == nil || r.data.FPS != 0 {
		t.Fatalf("unattributed report: %+v", r)
	}
	a := &Application{gameTargetPID: 99}
	a.gameTelemetry.ownedFPS = fpsSampleInput{"active.csv", 99}
	ch := make(chan historicalFPSResult, 1)
	ch <- r
	a.gameTelemetry.history.pending = ch
	a.gameTelemetry.history.visible = true
	a.acceptHistoricalGameFPS()
	if a.gameTelemetry.history.result.file != "games.csv" || a.currentFPSInput() != (fpsSampleInput{"active.csv", 99}) || a.liveGameFPS() {
		t.Fatalf("historical data interfered with live target")
	}
}
