package main

import (
	"errors"
	"strings"
	"testing"
)

func TestPresentMonCaptureTargetsSelectedProcess(t *testing.T) {
	got := presentMonCaptureArgs("capture.csv", 4242, "VantorynDesk_test")
	wantPrefix := []string{"--output_file", "capture.csv", "--no_console_stats", "--session_name"}
	if len(got) != 10 {
		t.Fatalf("args: %v", got)
	}
	for i := range wantPrefix {
		if got[i] != wantPrefix[i] {
			t.Fatalf("arg %d: got %q want %q", i, got[i], wantPrefix[i])
		}
	}
	if got[4] != "VantorynDesk_test" {
		t.Fatal("missing unique session name")
	}
	want := []string{"--process_id", "4242", "--terminate_on_proc_exit", "--no_track_input", "--v1_metrics"}
	for i := range want {
		if got[i+5] != want[i] {
			t.Fatalf("arg %d: got %q want %q", i+5, got[i+5], want[i])
		}
	}
}

func TestPresentMonNoUntargetedCapture(t *testing.T) {
	if args := presentMonCaptureArgs("capture.csv", 0, "VantorynDesk_test"); args != nil {
		t.Fatalf("global capture args: %v", args)
	}
}

func TestPresentMonSessionsAreUnique(t *testing.T) {
	a, b := presentMonCaptureSessionName(), presentMonCaptureSessionName()
	if !strings.HasPrefix(a, "VantorynDesk_") || a == b {
		t.Fatalf("invalid owned sessions: %q %q", a, b)
	}
}

func TestPresentMonCapturePermissionErrorIsActionable(t *testing.T) {
	err := presentMonCaptureError(errors.New("exit status 6"), "error: failed to start trace session: access denied.")
	if err == nil || !strings.Contains(err.Error(), "ETW 擷取權限不足") {
		t.Fatalf("unexpected capture error: %v", err)
	}
}
