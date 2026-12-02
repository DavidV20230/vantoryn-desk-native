//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrustedPresentMonOnlyPinnedImageRuns(t *testing.T) {
	good, err := filepath.Abs(filepath.Join("..", "..", "third_party", bundledPresentMonName))
	if err != nil {
		t.Fatal(err)
	}
	f, verified, err := openTrustedPresentMon(good)
	if err != nil {
		t.Fatalf("checked release image: %v", err)
	}
	defer f.Close()
	// This Intel build exits 1 for --help; output distinguishes it from a launch failure.
	if out, err := exec.Command(verified, "--help").CombinedOutput(); !strings.Contains(string(out), "PresentMon 2.6.0") || !strings.Contains(string(out), "--no_track_input") {
		t.Fatalf("verified binary failed to run while protected against write/replace: %v, %s", err, out)
	}
	for _, path := range []string{".\\PresentMon.exe", "\\\\example.invalid\\PresentMon.exe", filepath.Join(t.TempDir(), bundledPresentMonName)} {
		if f, _, err := openTrustedPresentMon(path); err == nil {
			f.Close()
			t.Fatalf("accepted unverified path: %s", path)
		}
	}
	tampered := filepath.Join(t.TempDir(), bundledPresentMonName)
	corrupt := make([]byte, bundledPresentMonSize)
	if err := os.WriteFile(tampered, corrupt, 0600); err != nil {
		t.Fatal(err)
	}
	if f, _, err := openTrustedPresentMon(tampered); err == nil {
		f.Close()
		t.Fatal("accepted same-size tampered executable")
	}
}
