//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStandaloneEngineCoverageWithoutKnownTitle(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "IndieGame.exe")
	accepts := func(name, p string) bool { return safeAutoGameWindow(name, p, "Indie title", 800, 600, 3840, 2160) }
	if accepts("IndieGame.exe", exe) {
		t.Fatal("ordinary unknown desktop app was treated as game")
	}
	if err := os.WriteFile(filepath.Join(dir, "UnityPlayer.dll"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if accepts("IndieGame.exe", exe) {
		t.Fatal("foreign DLL alone is not enough")
	}
	if err := os.Mkdir(filepath.Join(dir, "IndieGame_Data"), 0700); err != nil {
		t.Fatal(err)
	}
	if !accepts("IndieGame.exe", exe) {
		t.Fatal("standalone Unity game not found")
	}
	if !accepts("DifferentTitle-Win64-Shipping.exe", filepath.Join(dir, "DifferentTitle-Win64-Shipping.exe")) {
		t.Fatal("standalone Unreal title not found")
	}
	if accepts("Launcher-Win64-Shipping.exe", "") || accepts("UnrealEditor-Win64-Shipping.exe", "") {
		t.Fatal("accepted launcher or editor")
	}
	if safeAutoGameWindow("unknown.exe", "C:/Work/unknown.exe", "Editor", 1920, 1080, 1920, 1080) {
		t.Fatal("full screen desktop tool was treated as game")
	}
}
