package main

import "testing"

func TestFPSForegroundAllowsEligibleDesktopAppsAndGames(t *testing.T) {
	for _, test := range []struct {
		exe, title string
		w, h       int
		ok         bool
	}{
		{"chrome.exe", "Browser tab", 800, 560, true},
		{"MSedge.EXE", "Video", 420, 260, true},
		{"EXCEL.EXE", "Book 1", 365, 220, true},
		{"Minecraft.Windows.exe", "Minecraft", 1280, 720, true},
		{"MyDesktopApp.exe", "Visible app", 180, 100, true},
		{"explorer.exe", "Program Manager", 1920, 1080, false},
		{"dwm.exe", "Desktop compositor", 1920, 1080, false},
		{"SystemSettings.exe", "Settings", 880, 560, false},
		{"chrome.exe", " ", 800, 640, false},
		{"chrome.exe", "popup", 130, 70, false},
		{"", "unknown", 1550, 900, false},
	} {
		if wanted := foregroundFPSCandidate(test.exe, test.title, test.w, test.h); wanted != test.ok {
			t.Errorf("%s: eligible=%t, want %t", test.exe, wanted, test.ok)
		}
	}
}

func TestFPSReadoutUsesStableAppName(t *testing.T) {
	if label := fpsAppLabel(`C:\Apps\Google\Chrome.EXE`); label != "Google Chrome" {
		t.Fatalf("browser label should use app name: %q", label)
	}
	if got := fpsAppLabel("MyDesktopApp.EXE"); got != "MyDesktopApp" {
		t.Fatalf("unknown app label = %q", got)
	}
}

func TestFPSChromeCaptureDoesNotMixAmbiguousOwners(t *testing.T) {
	if got := uniquelyOwnedFPSChild(15, []uint32{15, 25, 0, 25}); got != 25 {
		t.Fatalf("verified GPU child = %d", got)
	}
	if got := uniquelyOwnedFPSChild(15, []uint32{25, 27}); got != 15 {
		t.Fatalf("ambiguous child = %d", got)
	}
	if got := uniquelyOwnedFPSChild(15, nil); got != 15 {
		t.Fatalf("single known owner = %d", got)
	}
}
