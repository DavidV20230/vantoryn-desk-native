//go:build windows && amd64

package main

import (
	"context"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServiceFPSDoesNotSwitchOnSingleAuxiliaryBurst(t *testing.T) {
	freq, now := uint64(1200000), uint64(6000000)
	steady := make([]pmServiceFrame, 0, 240)
	for n := uint64(0); n < 66; n++ {
		steady = append(steady, pmServiceFrame{1, now - n*20000})
	}
	burst := append([]pmServiceFrame{}, steady...)
	for n := uint64(0); n < 91; n++ {
		burst = append(burst, pmServiceFrame{2, now - n*5600})
	}
	var f serviceFPSFilter
	at := time.Now()
	f.measure(steady, now, freq, at)
	v := f.measure(burst, now, freq, at.Add(200*time.Millisecond))
	if !v.Active || math.Abs(v.FPS-60) > 0.01 || f.chain != 1 {
		t.Fatalf("auxiliary chain corrupted reading: %v", v)
	}
	short := []pmServiceFrame{{3, now}, {3, now - 1000}, {3, now - 2000}}
	if serviceFPSStats(short, now, freq, at).Active {
		t.Fatal("accepted sub-200ms burst")
	}
}
func TestCaptureSpinnerStopsWhenWaitingExpires(t *testing.T) {
	a := &Application{gameTargetPID: 42, fpsSetup: fpsChecking, gameTargetSince: time.Now()}
	if !a.gameFPSPending() {
		t.Fatal("missing pending indicator")
	}
	a.gameTargetSince = time.Now().Add(-5 * time.Second)
	if a.gameFPSPending() {
		t.Fatal("spinner outlived its real request")
	}
}
func TestOtherGameAutoAndLive(t *testing.T) {
	want := os.Getenv("VANTORYN_OTHER_GAME_AUTO")
	if want == "" {
		t.Skip("explicit live check")
	}
	candidates := automaticBackgroundTarget(runningWindowTargets(), knownGameRenderProcesses())
	f := foregroundTarget(uint32(os.Getpid()))
	if f.PID != 0 {
		candidates = f
	}
	if !strings.EqualFold(candidates.Exe, want) {
		t.Fatalf("unrecognized target %q vs %q", candidates.Exe, want)
	}
	t.Logf("automatic candidate: %s (%d)", candidates.Exe, candidates.PID)
}

func TestMuseDashMeasuredCadence(t *testing.T) {
	if os.Getenv("VANTORYN_OTHER_GAME_AUTO") != "MuseDash.exe" {
		t.Skip("explicit live check")
	}
	a := automaticBackgroundTarget(runningWindowTargets(), knownGameRenderProcesses())
	if f := foregroundTarget(uint32(os.Getpid())); strings.EqualFold(f.Exe, "MuseDash.exe") {
		a = f
	}
	if !strings.EqualFold(a.Exe, "MuseDash.exe") {
		t.Fatalf("unrecognized target %q", a.Exe)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	done := make(chan error, 1)
	out := make(chan pmServiceResult, 1)
	go func() { done <- pmonFPSWorker(ctx, a.PID, out) }()
	defer func() { cancel(); <-done }()
	samples := 0
	low, high := math.Inf(1), 0.0
	var start, end time.Time
	for samples < 12 {
		select {
		case <-ctx.Done():
			t.Fatalf("received only %d fresh frame measurements", samples)
		case v := <-out:
			if !v.data.Active {
				continue
			}
			if samples < 4 {
				samples++
				continue
			}
			if start.IsZero() {
				start = v.data.Updated
			}
			end = v.data.Updated
			low = min(low, v.data.FPS)
			high = max(high, v.data.FPS)
			samples++
		}
	}
	t.Logf("Muse Dash live: %d observed estimates in %s, %.1f–%.1f FPS, sampling %.0f ms", samples-4, end.Sub(start), low, high, float64(end.Sub(start).Milliseconds())/float64(samples-5))
}

func TestExitedProcessClearsLiveFPSAndLatency(t *testing.T) {
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	child := exec.Command(shell, "/D", "/C", "exit", "0")
	if err := child.Run(); err != nil {
		t.Fatal(err)
	}
	pid := uint32(child.Process.Pid)
	now := time.Now()
	a := &Application{gameTargetPID: pid, handles: map[string]uintptr{"gaming": 1},
		pmFPS: fpsSnapshot{FPS: 180, Active: true, Updated: now}, pmFPSWorker: &pmServiceWorker{pid: pid, hwnd: 1}}
	a.gameTelemetry.probe = gameProbe{pid: pid, elapsed: 29 * time.Millisecond, at: now}
	if !a.clearEndedGamePID() {
		t.Fatal("completed process not recognized as exited")
	}
	if a.liveFPSSnapshot().Active || a.gameTargetPID != 0 || a.gameNetworkValue() != "—" {
		t.Fatal("ended session leaked readings")
	}
}
