//go:build windows && amd64

package main

import (
	"errors"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestFPSReadoutReportsFailedCaptureAndAcceptsGenuineRecovery(t *testing.T) {
	const pid = 77
	now := time.Now()
	done := make(chan struct{})
	close(done)
	a := &Application{handles: map[string]uintptr{"gaming": 1}, store: &state.Store{Config: state.Defaults()},
		gameTargetPID: pid, fpsGeneration: 3, gameTargetSince: now, pmLastTry: now}
	a.pmFPSWorker = &pmServiceWorker{pid: pid, hwnd: 1, generation: 3, done: done, result: errors.New("start tracking status 1")}
	a.pmFPS = fpsSnapshot{Active: true, FPS: 60, Updated: now}
	a.stepPMService() // real widget service/poll entry point
	if a.pmFPSWorker != nil || a.pmFPS.Active || !a.pmRetry.wait(pid, 3, now) {
		t.Fatal("failed capture should discard its reading and defer new service starts")
	}

	a.store = nil // fixed target for compact state fixture without a real HWND
	if a.gameFPSPending() || a.gameLiteFPSValue() == gamingFPSReadout(60) {
		t.Fatal("stale numeric or indefinite spinner after worker failed")
	}
	a.store = &state.Store{Config: state.Defaults()}
	a.pmFPSWorker = &pmServiceWorker{pid: pid, hwnd: 1, generation: 3, done: make(chan struct{}), events: make(chan pmServiceResult, 1)}
	a.pmFPSWorker.events <- pmServiceResult{data: fpsSnapshot{Active: true, FPS: 84, Updated: time.Now(), Frames: 12}, frameQPC: 42}
	a.stepPMService()
	if a.pmRetry.failed(pid, 3) || !a.pmFPS.Active || a.pmFPS.FPS != 84 {
		t.Fatal("real recovery did not reset failure state")
	}
	a.store = nil
	if got := a.gameLiteFPSValue(); got != gamingFPSReadout(84) {
		t.Fatalf("compact readout did not recover: %s", got)
	}
}
