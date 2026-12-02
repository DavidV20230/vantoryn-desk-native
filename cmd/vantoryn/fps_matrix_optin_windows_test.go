//go:build windows && amd64

package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestC202OtherGameCompactFPS(t *testing.T) {
	pattern := os.Getenv("VANTORYN_FPS_OTHER_GAME")
	if pattern == "" {
		t.Skip("requires live fixture")
	}
	target := regexp.MustCompile("(?i)" + pattern)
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

	a := &Application{
		store:   &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: state.Defaults()},
		handles: map[string]uintptr{"gaming": widget},
	}
	defer func() {
		a.stopOwnedPresentMon()
		if w := a.pmFPSWorker; w != nil {
			w.cancel()
			<-w.done
		}
	}()
	deadline := time.Now().Add(30 * time.Second)
	var picked bool
	var count, minShown, maxShown int
	var last time.Time
	var source string
	started := time.Now()
	for time.Now().Before(deadline) {
		a.pollFPSSetup()
		a.beginFPSSetup(false)
		a.clearEndedGamePID()
		a.autoDetectGameTarget()
		a.observeFPSForeground()
		a.stepPMService()
		if target.MatchString(a.gameTargetExe) {
			if !picked {
				picked = true
				t.Logf("AUTO exe=%s pid=%d after=%s", a.gameTargetExe, a.gameTargetPID, time.Since(started).Round(time.Millisecond))
			}
			v := a.liveFPSSnapshot()
			if v.Active && v.Frames > 1 && v.Updated.After(last) {
				label := a.gameLiteMetricValues()[0]
				n, e := strconv.Atoi(label)
				if e != nil || math.Abs(float64(n)-v.FPS) > 0.51 {
					t.Fatalf("readout %q mismatches live %.2f", label, v.FPS)
				}
				last = v.Updated
				source = v.Source
				if count == 0 || n < minShown {
					minShown = n
				}
				if n > maxShown {
					maxShown = n
				}
				count++
				t.Logf("SAMPLE #%d frames=%d real=%.2f compact=%s source=%s", count, v.Frames, v.FPS, label, v.Source)
				if count == 5 {
					delete(a.handles, "gaming")
					a.stepPMService()
					if a.liveFPSSnapshot().Active {
						t.Fatal("closing left FPS active")
					}
					t.Logf("PASS compact range=%d..%d source=%s, closes cleanly", minShown, maxShown, source)
					return
				}
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("auto picked=%t exe=%s pid=%d samples=%d ETW=%v", picked, a.gameTargetExe, a.gameTargetPID, count, a.fpsSetup)
}
