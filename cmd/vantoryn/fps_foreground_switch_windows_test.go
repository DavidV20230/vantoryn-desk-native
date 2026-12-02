//go:build windows

package main

import (
	"errors"
	"testing"
	"time"
)

func TestForegroundFPSSwitchDropsEveryPriorSourceAndLabel(t *testing.T) {
	now := time.Now()
	s := fpsSnapshot{Active: true, FPS: 150, Frames: 16, Updated: now}
	a := &Application{
		gameTargetPID: 10, gameTargetTitle: "Old game", gameTargetExe: "game.exe",
		handles:        map[string]uintptr{"gaming": 1},
		performanceFPS: s, pmFPS: s, fpsInput: fpsSampleInput{"old.csv", 10},
		pmFPSWorker: &pmServiceWorker{pid: 10, hwnd: 1},
	}
	a.gameTelemetry.ownedFPS = fpsSampleInput{"old.csv", 10}
	a.changeFPSForegroundTarget(gameTarget{PID: 20, Title: "Google Chrome", Exe: "chrome.exe"})
	if a.gameTargetPID != 20 || a.gameTargetTitle != "Google Chrome" || a.liveFPSSnapshot().Active ||
		a.performanceFPS.Active || a.pmFPS.Active || a.fpsInput.path != "" || a.gameTelemetry.ownedFPS.path != "" {
		t.Fatal("former app data leaked across foreground switch")
	}
	a.changeFPSForegroundTarget(gameTarget{})
	if a.gameTargetPID != 0 || a.gameTargetTitle != "" || a.liveFPSSnapshot().Active {
		t.Fatal("non-capturable foreground retained old target")
	}
}
func TestFPSNoSignalRejectsStaleFutureErroredAndMissingReadings(t *testing.T) {
	now := time.Now()
	for _, v := range []fpsSnapshot{
		{Active: true, FPS: 80, Updated: now.Add(-4 * time.Second)},
		{Active: true, FPS: 80, Updated: now.Add(time.Second)},
		{Active: true, FPS: 80, Updated: now, Err: errors.New("capture failed")},
		{Active: true, FPS: 0, Updated: now},
		{Active: false, FPS: 80, Updated: now},
	} {
		if validForegroundFPS(v, now) {
			t.Fatalf("accepted non-measurement: %+v", v)
		}
	}
	if !validForegroundFPS(fpsSnapshot{Active: true, FPS: 80, Updated: now}, now) {
		t.Fatal("valid actual recording rejected")
	}
}

func TestFPSMonitorReselectingSamePIDRejectsPreviousScopeWorker(t *testing.T) {
	a := &Application{handles: map[string]uintptr{"gaming": 1}, gameTargetPID: 20}
	a.pmFPSWorker = &pmServiceWorker{pid: 20, hwnd: 1}
	a.pmFPS = fpsSnapshot{Active: true, FPS: 60, Updated: time.Now()}
	if !a.livePMServiceFPS().Active {
		t.Fatal("test worker should publish in its original scope")
	}
	a.changeFPSForegroundTarget(gameTarget{PID: 20, Title: "Google Chrome", Exe: "chrome.exe"})
	a.pmFPS = fpsSnapshot{Active: true, FPS: 60, Updated: time.Now()}
	if a.livePMServiceFPS().Active {
		t.Fatal("same PID in the new generation cannot reuse a prior worker")
	}
}
