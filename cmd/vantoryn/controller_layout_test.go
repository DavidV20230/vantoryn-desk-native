package main

import "testing"

func TestControllerValues(t *testing.T) {
	if normalizeJoyAxis(0) != -32768 || normalizeJoyAxis(32768) != 0 || normalizeJoyAxis(65535) != 32767 {
		t.Fatal("Windows joystick axes must be centred without overflow")
	}
	if invertJoyAxis(0) != 32767 || invertJoyAxis(65535) != -32768 {
		t.Fatal("inverted Y axis overflow")
	}
	if activeControllerButtons("XInput", 0x1001) != "↑ · A" || activeControllerButtons("Windows 搖桿", 0x5) != "1 · 3" {
		t.Fatal("pressed buttons should use human-readable labels")
	}
	if windowsRightStickAxes(0x0c) != "U/V" || windowsRightStickAxes(0x03) != "Z/R" || windowsRightStickAxes(0) != "" {
		t.Fatal("right-stick capability mapping")
	}
	if windowsRightStickAxesMode(0x0f, "zr") != "Z/R" || windowsRightStickAxesMode(0x0f, "uv") != "U/V" || windowsRightStickAxesMode(0x03, "uv") != "" {
		t.Fatal("manual right-stick axis mapping")
	}
	if normalizeJoyAxisRange(500, 0, 1000, false) != -1 || normalizeJoyAxisRange(1000, 0, 1000, true) != -32767 {
		t.Fatal("reported device axis range must control the display")
	}
}
