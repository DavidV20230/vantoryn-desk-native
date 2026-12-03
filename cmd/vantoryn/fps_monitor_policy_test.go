package main

import (
	"testing"
	"time"
)

func TestFPSMonitorPrefersLocalForegroundOrLocalZOrder(t *testing.T) {
	type window struct {
		pid     uint32
		monitor uintptr
		visible bool
	}
	const left, right = 10, 20
	windows := map[uintptr]window{
		1: {101, left, true},   // game
		2: {202, right, true},  // Chrome playing YouTube
		3: {303, right, true},  // lower in Z order
		4: {404, right, false}, // minimized, cloaked, or our own UI
	}
	order := []uintptr{4, 1, 2, 3}
	pick := func(monitor, foreground uintptr) uint32 {
		i := 0
		target, _ := pickFPSMonitorWindow(foreground, func() uintptr {
			if i == len(order) {
				return 0
			}
			hwnd := order[i]
			i++
			return hwnd
		}, func(hwnd uintptr) (uint32, bool) {
			w := windows[hwnd]
			return w.pid, w.visible && w.monitor == monitor
		})
		return target
	}
	for _, c := range []struct {
		monitor, foreground uintptr
		pid                 uint32
	}{
		{left, 2, 101}, {right, 1, 202}, {right, 3, 303}, {right, 4, 202},
		{left, 4, 101}, {right, 0, 202}, {30, 1, 0},
	} {
		if got := pick(c.monitor, c.foreground); got != c.pid {
			t.Fatalf("widget monitor %d, foreground %d: got %d, want %d", c.monitor, c.foreground, got, c.pid)
		}
	}
}

func TestFPSMonitorSettlesAcquisitionAndDropout(t *testing.T) {
	start := time.Unix(1700000000, 0)
	var s fpsMonitorSelection
	if !s.move(20) || s.move(20) || s.settle(0, 202, start) ||
		s.settle(0, 202, start.Add(449*time.Millisecond)) ||
		!s.settle(0, 202, start.Add(450*time.Millisecond)) {
		t.Fatal("invalid initial acquisition")
	}
	now := start.Add(time.Second)
	if s.settle(202, 303, now) || s.settle(202, 202, now.Add(200*time.Millisecond)) ||
		s.settle(202, 303, now.Add(600*time.Millisecond)) ||
		s.settle(202, 303, now.Add(time.Second)) ||
		!s.settle(202, 303, now.Add(1050*time.Millisecond)) {
		t.Fatal("temporary focus jump was not debounced")
	}
	now = now.Add(2 * time.Second)
	if s.settle(303, 0, now) || s.settle(303, 0, now.Add(699*time.Millisecond)) ||
		!s.settle(303, 0, now.Add(700*time.Millisecond)) {
		t.Fatal("dropout was not debounced")
	}
	s.settle(303, 101, now.Add(time.Second))
	if !s.move(10) || s.monitor != 10 || !s.pendingSince.IsZero() ||
		s.settle(0, 101, now.Add(2*time.Second)) {
		t.Fatal("display move retained prior display selection or timer")
	}
}

func TestFPSKnownRendererFallbackDoesNotReuseOldPID(t *testing.T) {
	names := map[uint32]string{101: "r5apex_dx12.exe", 202: "EADesktop.exe", 303: "r5apex.exe"}
	lookup := func(pid uint32) string { return names[pid] }
	for pid, want := range map[uint32]string{0: "", 101: "r5apex_dx12.exe", 202: "", 303: "r5apex.exe", 404: ""} {
		if got := fpsKnownRendererFallback(pid, lookup); got != want {
			t.Fatalf("PID %d: got %q, want %q", pid, got, want)
		}
	}
	delete(names, 101)
	if got := fpsKnownRendererFallback(101, lookup); got != "" {
		t.Fatalf("stale PID returned %q", got)
	}
}
