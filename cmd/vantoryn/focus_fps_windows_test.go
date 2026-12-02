//go:build windows && amd64

package main

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestFPSReadoutBridgesBriefDropoutsAndRequiresFreshResumeFrames(t *testing.T) {
	now := time.Now()
	s := &pmServiceWorker{pid: 7, hwnd: 1, resume: make(chan uint64, 1)}
	a := &Application{gameTargetPID: 7, handles: map[string]uintptr{"gaming": 1}, pmFPSWorker: s}
	event := func(q, epoch uint64) pmServiceResult {
		return pmServiceResult{data: fpsSnapshot{FPS: 93, Active: true, Updated: now}, epoch: epoch, frameQPC: q}
	}
	a.acceptStableServiceFPS(s, event(1, 0), now)
	if a.pmFPS.Active {
		t.Fatal("one first sample caused a numeric flash")
	}
	a.acceptStableServiceFPS(s, event(2, 0), now)
	if got := a.gameLiteFPSValue(); got != "93" {
		t.Fatalf("stable data not displayed: %s", got)
	}
	for _, gap := range []time.Duration{200 * time.Millisecond, 600 * time.Millisecond, 900 * time.Millisecond} {
		a.acceptStableServiceFPS(s, pmServiceResult{}, now.Add(gap))
		if a.gameLiteFPSValue() != "93" {
			t.Fatal("brief dropout replaced the reading")
		}
	}
	a.noteFPSForeground(7, now)
	a.noteFPSForeground(999, now)
	a.noteFPSForeground(7, now)
	if !a.pmFPS.Active || s.epoch != 0 {
		t.Fatal("instant same-target Alt+Tab wiped healthy FPS")
	}
	a.noteFPSForeground(999, now)
	a.pmFPS.Updated = now.Add(-serviceFPSHold - time.Millisecond)
	a.noteFPSForeground(7, now)
	if a.pmFPS.Active || s.epoch == 0 {
		t.Fatal("resume did not clear prior capture epoch")
	}
	a.acceptStableServiceFPS(s, event(3, 0), now)
	a.acceptStableServiceFPS(s, event(4, 0), now)
	if a.pmFPS.Active {
		t.Fatal("queued background samples leaked after resume")
	}
	a.acceptStableServiceFPS(s, event(s.epoch+1, s.epoch), now)
	a.acceptStableServiceFPS(s, event(s.epoch+1, s.epoch), now)
	if a.pmFPS.Active {
		t.Fatal("duplicate frame counted as a new sample")
	}
	a.acceptStableServiceFPS(s, event(s.epoch+2, s.epoch), now)
	if got := a.gameLiteFPSValue(); got != "93" {
		t.Fatalf("resume did not establish a fresh reading: %s", got)
	}
	a.pmFPS.Updated = now.Add(-serviceFPSHold - time.Second)
	if a.livePMServiceFPS().Active {
		t.Fatal("expired sample remained live")
	}
	a.resetEndedGameTelemetry()
	if a.liveFPSSnapshot().Active {
		t.Fatal("closed game still had an FPS value")
	}
}

func TestLiveFramesRecoverAcrossFocusBoundary(t *testing.T) {
	v := os.Getenv("VANTORYN_FOCUS_QA_GAME_PID")
	if v == "" {
		t.Skip("running game required")
	}
	n, e := strconv.ParseUint(v, 10, 32)
	if e != nil || n == 0 {
		t.Fatal("invalid game PID")
	}
	pid := uint32(n)
	ctx, cancel := context.WithTimeout(context.Background(), 14*time.Second)
	w := &pmServiceWorker{pid: pid, hwnd: 1, resume: make(chan uint64, 1), events: make(chan pmServiceResult, 1)}
	errq := make(chan error, 1)
	go func() { errq <- pmonFPSWorker(ctx, pid, w.events, w.resume) }()
	defer func() { cancel(); <-errq }()
	a := &Application{gameTargetPID: pid, handles: map[string]uintptr{"gaming": 1}, pmFPSWorker: w}
	phase := 0
	var incoming, eligible int
	var last pmServiceResult
	for phase < 2 {
		select {
		case <-ctx.Done():
			t.Fatalf("sample recovery timed out at stage %d, samples %d, eligible %d, epoch %d vs %d, frameQPC %d", phase, incoming, eligible, w.epoch, last.epoch, last.frameQPC)
		case update := <-w.events:
			incoming++
			if update.data.Active {
				eligible++
			}
			last = update
			a.acceptStableServiceFPS(w, update, time.Now())
			if !a.livePMServiceFPS().Active {
				continue
			}
			t.Logf("phase %d: %s FPS from actual game frames (epoch %d)", phase, a.gameLiteFPSValue(), w.epoch)
			if phase == 0 {
				// Drive the app's focus boundary with explicit owners; don't pull focus
				// from the user's desktop. PresentMon still reads the real game.
				a.noteFPSForeground(pid, time.Now())
				a.noteFPSForeground(999, time.Now())
				a.noteFPSForeground(pid, time.Now())
				if !a.livePMServiceFPS().Active || w.epoch != 0 {
					t.Fatal("fast focus hop wiped healthy real frames")
				}
				// Emulate a measured interval without real Presents. The next
				// phase must now prove a post-resume frame for the same target.
				a.noteFPSForeground(999, time.Now())
				a.pmFPS.Updated = time.Now().Add(-serviceFPSHold - time.Millisecond)
				a.noteFPSForeground(pid, time.Now())
				if a.livePMServiceFPS().Active || w.epoch == 0 {
					t.Fatal("stale reading leaked into new epoch")
				}
			}
			phase++
		}
	}
}
