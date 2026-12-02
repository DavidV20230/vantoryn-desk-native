//go:build windows

package main

import (
	"runtime"
	"testing"
)

func TestNativeGamingOverlayShowsWithoutActivation(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	widget := makeWindow("STATIC", "Overlay QA", 40, 40, 400, 300, WS_EX_TOPMOST|gameOverlayNoActivate, 0x00CF0000, 0)
	if widget == 0 {
		t.Fatal("fixture window could not be created")
	}
	defer pDestroyWindow.Call(widget)
	before, _, _ := getForegroundWindow.Call()
	showWidgetWithoutGameActivation(widget, "gaming", SW_SHOW)
	if !isPinned(widget) {
		t.Fatal("opening the panel removed topmost")
	}
	visible, _, _ := isWindowVisible.Call(widget)
	after, _, _ := getForegroundWindow.Call()
	if visible == 0 || after != before {
		t.Fatal("panel did not show quietly")
	}
}

func TestKnownGameDetectionOn4KAndCustomMinecraftWindow(t *testing.T) {
	if !safeAutoGameWindow("javaw.exe", "C:/runtime/javaw.exe", "Modded - Minecraft 1.20.1", 850, 600, 3840, 2160) ||
		!safeAutoGameWindow("cs2.exe", "D:/games/bin/cs2.exe", "Counter-Strike 2", 820, 580, 3840, 2160) ||
		safeAutoGameWindow("javaw.exe", "C:/runtime/javaw.exe", "Remote desktop utility", 1920, 1080, 1920, 1080) {
		t.Fatal("known small windows should be recognized without admitting unrelated Java programs")
	}
}
