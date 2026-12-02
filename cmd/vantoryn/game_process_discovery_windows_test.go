//go:build windows

package main

import (
	"os"
	"strconv"
	"testing"
)

func TestDungeonsAndApexRendererDiscovery(t *testing.T) {
	dungeons := gameTarget{PID: 14, Exe: "Dungeons-Win64-Shipping.exe", Title: "Minecraft Dungeons II"}
	apex := gameTarget{PID: 18, Exe: "r5apex_dx12.exe", Title: "Apex Legends"}
	launcher := gameTarget{PID: 13, Exe: "Dungeons.exe", Path: `D:\SteamLibrary\steamapps\common\Minecraft Dungeons II\Dungeons.exe`, Title: "Minecraft Dungeons II", Width: 800, Height: 600, AreaWidth: 3840, AreaHeight: 2160}
	rendererWindow := dungeons
	rendererWindow.HWND, rendererWindow.Width, rendererWindow.Height, rendererWindow.AreaWidth, rendererWindow.AreaHeight = 42, 850, 640, 3840, 2160
	if safeAutoGameWindow(launcher.Exe, launcher.Path, launcher.Title, 800, 600, 3840, 2160) {
		t.Fatal("matched launcher instead of renderer")
	}
	if got := automaticBackgroundTarget([]gameTarget{launcher}, []gameTarget{dungeons}); got != dungeons {
		t.Fatalf("Dungeons without accessible HWND: %#v", got)
	}
	if got := automaticBackgroundTarget([]gameTarget{launcher, rendererWindow}, []gameTarget{dungeons}); got != rendererWindow {
		t.Fatalf("must prefer the matching real game window: %#v", got)
	}
	if got := automaticBackgroundTarget(nil, []gameTarget{apex}); got != apex {
		t.Fatalf("Apex DX12: %#v", got)
	}
	if got := automaticBackgroundTarget([]gameTarget{rendererWindow}, []gameTarget{dungeons, apex}); got.PID != 0 {
		t.Fatalf("multiple games without foreground: %#v", got)
	}
	if !safeAutoGameWindow("Dungeons-WinGDK-Shipping.exe", "", "Minecraft Dungeons II", 800, 600, 3840, 2160) {
		t.Fatal("WinGDK renderer rejected")
	}
}

func TestActualDungeonsRendererIfRequested(t *testing.T) {
	pid, err := strconv.Atoi(os.Getenv("VANTORYN_TEST_DUNGEONS_PID"))
	if err != nil || pid <= 0 {
		t.Skip("set VANTORYN_TEST_DUNGEONS_PID to the running real game PID")
	}
	for _, g := range knownGameRenderProcesses() {
		if int(g.PID) == pid && g.Title == "Minecraft Dungeons II" {
			if found := automaticBackgroundTarget(runningWindowTargets(), knownGameRenderProcesses()); found.PID != uint32(pid) {
				t.Fatalf("did not choose actual game PID: %#v", found)
			}
			testApp := Application{gameTargetPID: g.PID, gameTargetExe: g.Exe}
			if !testApp.gameTargetAvailable() {
				t.Fatal("actual PID not accepted for capture")
			}
			t.Logf("actual game render PID %d (%s) selected as automatic target", g.PID, g.Exe)
			return
		}
	}
	t.Fatal("actual game PID was not discovered")
}
