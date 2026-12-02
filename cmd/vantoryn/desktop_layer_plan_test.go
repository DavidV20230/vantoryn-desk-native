package main

import "testing"

func TestDesktopLayerPlacementChromeCycle(t *testing.T) {
	const dock, chrome, desktop, peer, chromePIP uintptr = 10, 20, 30, 40, 50
	pip := desktopLayerWindow{hwnd: chromePIP, active: true, topmost: true}
	browser := desktopLayerWindow{hwnd: chrome, active: true}
	floor := desktopLayerWindow{hwnd: desktop, active: true, shell: true}
	widget := desktopLayerWindow{hwnd: dock, active: true}
	otherBottom := desktopLayerWindow{hwnd: peer, active: true}
	bottom := map[uintptr]bool{dock: true, peer: true}

	check := func(z []desktopLayerWindow, wantAfter uintptr, wantBelow bool) {
		t.Helper()
		if after, below, ok := desktopLayerPlacement(z, dock, bottom); !ok || after != wantAfter || below != wantBelow {
			t.Fatalf("got %d %v %v, want %d %v true for %+v", after, below, ok, wantAfter, wantBelow, z)
		}
	}
	check([]desktopLayerWindow{pip, browser, otherBottom, floor, widget}, chrome, true)
	browser.active = false // Chrome minimized; dock now belongs immediately above Explorer.
	check([]desktopLayerWindow{pip, browser, otherBottom, floor, widget}, 0, true)
	check([]desktopLayerWindow{pip, browser, widget, otherBottom, floor}, 0, false)
	browser.active = true // restored Chrome stays in front, dock stays accessible on the desktop.
	check([]desktopLayerWindow{pip, browser, widget, otherBottom, floor}, chrome, false)
}

func TestDesktopLayerPlacementExplorerRestartAndVirtualDesktop(t *testing.T) {
	dock := desktopLayerWindow{hwnd: 1, active: true}
	inactiveExplorer := desktopLayerWindow{hwnd: 2, shell: true}
	inactiveApp := desktopLayerWindow{hwnd: 3}
	if after, below, ok := desktopLayerPlacement([]desktopLayerWindow{inactiveExplorer, inactiveApp, dock}, dock.hwnd, nil); after != 0 || below || ok {
		t.Fatalf("an unavailable desktop should not produce a repair: %d %v %v", after, below, ok)
	}
	activeExplorer := desktopLayerWindow{hwnd: 4, active: true, shell: true}
	if after, below, ok := desktopLayerPlacement([]desktopLayerWindow{inactiveApp, inactiveExplorer, activeExplorer, dock}, dock.hwnd, nil); after != 0 || !below || !ok {
		t.Fatalf("repair should use the active desktop, not cloaked windows: %d %v %v", after, below, ok)
	}
}
