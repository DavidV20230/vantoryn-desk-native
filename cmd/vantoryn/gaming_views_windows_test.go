//go:build windows

package main

import (
	"os"
	"runtime"
	"testing"
	"time"
)

func TestGamingNetworkFallbackIsLabelledAndExpires(t *testing.T) {
	a := &Application{}
	s := systemMetrics{NetworkMs: 31, NetworkAt: time.Now()}
	if got, general := a.gamingLatencyReadout(s); got != "31 ms" || !general {
		t.Fatal("general network value not distinguishable")
	}
	s.NetworkAt = time.Now().Add(-time.Minute)
	if got, _ := a.gamingLatencyReadout(s); got != "—" {
		t.Fatal("stale sample remained visible")
	}
}
func TestGamingReadsAudioNamesBeforeMenu(t *testing.T) {
	if os.Getenv("VANTORYN_AUDIO_DEVICE_QA") != "1" {
		t.Skip("interactive user audio endpoints required")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	done, err := initializeWebCOM()
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	a := &Application{}
	a.refreshGamingAudioNames(true)
	t.Logf("direct default-endpoint lookup: output=%v, microphone=%v", a.gameAudioOutputName != "", a.gameAudioInputName != "")
	if a.gameAudioOutputName == "" && a.gameAudioInputName == "" {
		t.Fatal("Windows did not return either endpoint")
	}
}
