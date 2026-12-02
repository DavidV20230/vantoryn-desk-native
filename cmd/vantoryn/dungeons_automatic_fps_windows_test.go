//go:build windows && amd64

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// Opt-in integration QA. Do not give the app a target PID: use the same
// discovery and collector steps the compact widget runs every second.
func TestDungeonsAutomaticCompactFPS(t *testing.T) {
	if os.Getenv("VANTORYN_VERIFY_DUNGEONS_AUTO") != "1" {
		t.Skip("run explicitly with Minecraft Dungeons II open on the test desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer cleanupIntegratedCollector()
	fg, _, _ := getForegroundWindow.Call()
	area := workArea(fg)
	widget := makeWindow("STATIC", "Vantoryn FPS QA", int(area.Left)+20, int(area.Top)+20, 350, 128, gameOverlayNoActivate, WS_POPUP, 0)
	if widget == 0 {
		t.Fatal("could not allocate test widget on the game's display")
	}
	defer pDestroyWindow.Call(widget)

	cfg := state.Defaults()
	a := &Application{
		store:   &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: cfg},
		handles: map[string]uintptr{"gaming": widget},
	}
	defer func() {
		a.stopOwnedPresentMon()
		if w := a.pmFPSWorker; w != nil {
			w.cancel()
			<-w.done
		}
	}()
	deadline := time.Now().Add(20 * time.Second)
	var gameSeen bool
	for time.Now().Before(deadline) {
		a.pollFPSSetup()
		a.beginFPSSetup(false)
		a.autoDetectGameTarget()
		a.stepPMService()
		if strings.Contains(strings.ToLower(a.gameTargetExe), "dungeons") {
			gameSeen = true
			v := a.liveFPSSnapshot()
			t.Logf("tick pid=%d manualStop=%d worker=%t fps=%+v raw=%+v", a.gameTargetPID, a.gameCaptureManualStopPID, a.pmFPSWorker != nil, v, a.pmFPS)
			if v.Active && v.Frames > 1 {
				display := a.gameLiteMetricValues()[0]
				number, err := strconv.ParseFloat(display, 64)
				if err != nil || number < v.FPS-0.51 || number > v.FPS+0.51 {
					t.Fatalf("wrong compact readout: %q for %.2f", display, v.FPS)
				}
				t.Logf("automatically selected %s (PID %d), %.2f FPS from %d frames; compact field %s; source %s", a.gameTargetExe, a.gameTargetPID, v.FPS, v.Frames, display, v.Source)
				delete(a.handles, "gaming")
				a.stepPMService()
				if a.liveFPSSnapshot().Active {
					t.Fatal("closed widget left stale FPS")
				}
				return
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("no live auto-detected Dungeons FPS; game seen: %t; selected process %s; game PID %d; direct setup status %v", gameSeen, a.gameTargetExe, a.gameTargetPID, a.fpsSetup)
}
