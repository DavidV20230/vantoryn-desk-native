//go:build windows

package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestGameFocusRequiresRealForegroundTarget(t *testing.T) {
	cases := []struct {
		on            bool
		panel, window uintptr
		target, pid   uint32
		want          bool
	}{
		{true, 10, 20, 9, 9, true}, {false, 10, 20, 9, 9, false},
		{true, 0, 20, 9, 9, false}, {true, 10, 0, 9, 9, false},
		{true, 10, 20, 9, 8, false}, {true, 10, 20, 0, 0, false},
	}
	for _, c := range cases {
		if got := gameFocusWanted(c.on, c.panel, c.window, c.target, c.pid); got != c.want {
			t.Errorf("%+v got %t", c, got)
		}
	}
}

func TestGameFocusPausesAndResumesApplicationWork(t *testing.T) {
	cfg := state.Defaults()
	if cfg.DeskGameFocus {
		t.Fatal("must be opt-in")
	}
	wasCanceled := false
	now := time.Now()
	anim := &comicMotion{}
	anim.studio.pending = pickerRect{1, 2, 3, 4}
	a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "cfg.json"), Config: cfg}, comic: map[uintptr]*comicMotion{0: anim}}
	a.streamSymbol, a.streamCancel = "BTC:CRYPTO", func() { wasCanceled = true }
	a.lastCryptoFetch, a.lastStockTapeFetch, a.lastFetch = now, now, now
	a.setGameFocus(true)
	if !a.gameFocusActive || !wasCanceled || a.streamCancel != nil || a.streamSymbol != "" || anim.studio.pending.W != 0 {
		t.Fatal("market stream and animation were not paused")
	}
	a.lastFetch = now
	a.setGameFocus(true)
	if a.lastFetch != now {
		t.Fatal("active mode should not repeatedly reset work")
	}
	a.setGameFocus(false)
	if a.gameFocusActive || !a.lastFetch.IsZero() || !a.lastStockTapeFetch.IsZero() || !a.lastCryptoFetch.IsZero() {
		t.Fatal("normal polling was not made eligible again")
	}
	w := cfg.Widgets["workbench"].Width
	button := workbenchFocusControl(w)
	for _, want := range []bool{true, false} {
		prior := a.store.Snapshot()
		a.clickWorkbench(0, w, button.X+2, button.Y+2, prior)
		saved, err := state.ReadJSON(a.store.Path)
		if err != nil || saved.DeskGameFocus != want || prior.DeskEco != saved.DeskEco || prior.StudioStill != saved.StudioStill || prior.GameAutoTarget != saved.GameAutoTarget || prior.AutoTempCleanupOptIn != saved.AutoTempCleanupOptIn {
			t.Fatalf("failed to save isolated preference %t, err=%v", want, err)
		}
	}
}
