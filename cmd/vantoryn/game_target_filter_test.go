package main

import "testing"

func TestAutoGameCandidate(t *testing.T) {
	for _, tc := range []struct {
		exe  string
		w, h int
		want bool
	}{
		{"MyGame.exe", 1920, 1080, true}, {"MyGame.exe", 600, 400, false},
		{"chrome.exe", 1920, 1080, false}, {"Codex.exe", 1920, 1080, false}, {"", 1920, 1080, false},
	} {
		if got := autoGameCandidate(tc.exe, tc.w, tc.h, 1920, 1040); got != tc.want {
			t.Errorf("%s %dx%d: got %v want %v", tc.exe, tc.w, tc.h, got, tc.want)
		}
	}
}

func TestWindowedGameLibraryAndWindowsShellExcluded(t *testing.T) {
	if !autoGameCandidatePath("Game.exe", `C:\Steam\steamapps\common\Game\Game.exe`, 960, 600, 1920, 1040) {
		t.Fatal("windowed Steam game was missed")
	}
	if autoGameCandidatePath("TextInputHost.exe", `C:\Windows\SystemApps\TextInputHost.exe`, 1920, 1080, 1920, 1040) {
		t.Fatal("Windows text input was mistaken for a game")
	}
}
func TestWindowedMinecraftAndUnrelatedJava(t *testing.T) {
	for _, test := range []struct {
		exe, path, title string
		want             bool
	}{
		{"javaw.exe", `C:\Game\jre\bin\javaw.exe`, "Minecraft 1.20.1", true},
		{"javaw.exe", `C:\Program Files\Java\bin\javaw.exe`, "Desktop utility", false},
		{"MinecraftLauncher.exe", `D:\XboxGames\Minecraft\Content\MinecraftLauncher.exe`, "Minecraft Launcher", false},
		{"Game.exe", `D:\XboxGames\Game\Content\Game.exe`, "Game", true},
	} {
		if got := autoGameWindow(test.exe, test.path, test.title, 960, 600, 1920, 1040); got != test.want {
			t.Errorf("%s %s: got %t want %t", test.exe, test.title, got, test.want)
		}
	}
}

func TestAutoFPSOnlyStartsForRecognizedGameOnce(t *testing.T) {
	if !safeAutoGameWindow("javaw.exe", "C:/Java/javaw.exe", "Minecraft 1.20.1", 850, 600, 1920, 1080) ||
		!safeAutoGameWindow("GenshinImpact.exe", "D:/Games/GenshinImpact.exe", "Genshin Impact", 850, 600, 1920, 1080) ||
		!safeAutoGameWindow("Game.exe", "D:/Steam/steamapps/common/Game/Game.exe", "Game", 850, 600, 1920, 1080) ||
		safeAutoGameWindow("tool.exe", "D:/Work/tool.exe", "Work", 1920, 1080, 1920, 1080) ||
		safeAutoGameWindow("chrome.exe", "D:/Steam/steamapps/common/Test/chrome.exe", "Browser", 1920, 1080, 1920, 1080) {
		t.Fatal("automatic recognition must accept real game signatures but not ordinary apps")
	}
	if !shouldAutoCaptureGame(42, 0, 0, false) || shouldAutoCaptureGame(42, 42, 0, false) ||
		shouldAutoCaptureGame(42, 0, 42, false) || shouldAutoCaptureGame(0, 0, 0, false) ||
		shouldAutoCaptureGame(53, 0, 0, true) || !shouldAutoCaptureGame(53, 42, 0, false) {
		t.Fatal("unexpected attempt or retry")
	}
}
