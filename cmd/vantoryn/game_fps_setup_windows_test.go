//go:build windows

package main

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestFPSSetupDoesNotCaptureInputOrWriteOutput(t *testing.T) {
	got := fpsSetupArgs(123, "QA-unique")
	want := []string{"--process_id", "123", "--session_name", "QA-unique", "--no_csv", "--no_console_stats", "--no_track_input", "--timed", "1", "--terminate_after_timed"}
	if !slices.Equal(got, want) || fpsSetupArgs(0, "") != nil {
		t.Fatalf("unexpected args: %v", got)
	}
}
func TestFPSSetupOnlyAsksForChangesWhenDenied(t *testing.T) {
	a := Application{fpsSetup: fpsPermitted}
	if a.fpsSetupNotice() != "" || a.presentMonPermissionDenied() {
		t.Fatal("authorized account should not see a prompt")
	}
	a.fpsSetup = fpsBlocked
	if a.fpsSetupNotice() == "" || !a.presentMonPermissionDenied() {
		t.Fatal("denial must open a setup path")
	}
	a.fpsSetup = fpsCheckUnavailable
	if a.fpsSetupNotice() == "" || a.presentMonPermissionDenied() {
		t.Fatal("unknown is not denied")
	}
	a.fpsSetup = fpsPermitted
	a.perfErr = errPresentMonPermission
	if !a.presentMonPermissionDenied() || a.fpsSetupNotice() == "" {
		t.Fatal("actual permission failure should override successful preflight")
	}
	a.fpsSetup = fpsChecking
	ch := make(chan fpsSetupState, 1)
	ch <- fpsPermitted
	a.fpsSetupResult, a.fpsSetupCancel = ch, func() {}
	a.pollFPSSetup()
	if a.fpsSetup != fpsPermitted || a.presentMonPermissionDenied() || errors.Is(a.perfErr, errPresentMonPermission) {
		t.Fatal("successful recheck did not enable auto capture")
	}
}
func TestFPSSetupGenuineHelperIfBundled(t *testing.T) {
	if os.Getenv("VANTORYN_QA_SETUP") != "1" {
		t.Skip("optional real OS check")
	}
	if !hasPresentMonBundle() {
		t.Fatal("genuine helper missing")
	}
	s := runFPSSetup(context.Background())
	if s != fpsBlocked && s != fpsPermitted {
		t.Fatalf("actual helper probe must reach Windows, got %v", s)
	}
	t.Logf("actual Windows probe result: %v (2=permitted, 3=blocked)", s)
}
