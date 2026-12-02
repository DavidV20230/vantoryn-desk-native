package main

import "testing"

func TestPickerKeyboardTargetsMatchMouseGeometry(t *testing.T) {
	for _, size := range []struct{ w, h, scale int }{{675, 400, 75}, {900, 510, 100}, {1350, 765, 150}} {
		g := pickerLayout(size.w, size.h, float64(size.scale), 17)
		targets := g.focusTargets(17, 0, 0)
		for i := range pickerModes {
			if targets[i].Kind != "mode" || targets[i].Rect != g.modeRect(i, 0) {
				t.Fatalf("mode %d focus differs from click geometry at %+v", i, size)
			}
		}
		for i := range pickerZoomPresets {
			if targets[i+4].Kind != "preset" || targets[i+4].Rect != g.presetRect(i, 0) {
				t.Fatalf("preset %d focus differs from click geometry at %+v", i, size)
			}
		}
		localeFound := false
		for _, t := range targets {
			if t.Kind == "locale" && t.Rect == g.languageButtonRect() {
				localeFound = true
			}
		}
		if !localeFound {
			t.Fatal("Missing language keyboard target")
		}
		lastCard := pickerFocusTarget{}
		for _, target := range targets {
			if target.Kind == "card" && target.Index == 16 {
				lastCard = target
				break
			}
		}
		x, y, w, h := g.at(16, 0)
		if lastCard.Kind != "card" || lastCard.Index != 16 || lastCard.Rect != (pickerRect{x, y, w, h}) {
			t.Fatalf("last card focus differs from click geometry at %+v: %+v", size, lastCard)
		}
		if targets[len(targets)-5].Kind != "shutdown" || targets[len(targets)-5].Rect != g.shutdownRect() || targets[len(targets)-4].Kind != "grid-toggle" || targets[len(targets)-2].Kind != "opacity" || targets[len(targets)-1].Kind != "launch" {
			t.Fatalf("footer keyboard order changed at %+v", size)
		}
	}
}
