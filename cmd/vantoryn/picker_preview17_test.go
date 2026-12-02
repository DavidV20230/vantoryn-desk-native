package main

import (
	"math"
	"testing"
)

func rectsIntersect(a, b pickerRect) bool {
	return a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.H && a.Y+a.H > b.Y
}

func TestPreview17NoCountOrModeOverlap(t *testing.T) {
	for _, tc := range []struct {
		w, h int
		zoom float64
	}{
		{675, 400, 75}, {720, 405, 150}, {900, 510, 100},
		{988, 536, 125}, {988, 536, 150}, {1440, 795, 150},
	} {
		g := pickerLayout(tc.w, tc.h, tc.zoom, 17)
		s := func(x int) int { return int(math.Round(float64(x) * g.Zoom)) }
		count := pickerRect{g.LeftX + s(14), g.leftY(25, 0), s(58), s(38)}
		for i := 0; i < 4; i++ {
			if rectsIntersect(count, g.modeRect(i, 0)) {
				t.Fatalf("count overlaps mode %d at %+v", i, tc)
			}
		}
		if g.ContentHeight > g.GridBottom-g.GridTop && g.MaxScroll == 0 {
			t.Fatalf("unreachable tool row at %+v: %+v", tc, g)
		}
		if g.Cols != 4 || g.CenterX <= g.LeftX+g.LeftW || g.RightX <= g.CenterX+g.CenterW {
			t.Fatalf("picker columns overlap at %+v: %+v", tc, g)
		}
		if g.CenterW < s(435) && g.OpacityY-s(21) < g.GridBottom {
			t.Fatalf("opacity label overlays last tool card at %+v: %+v", tc, g)
		}
		if g.MaxScroll == 0 {
			x, y, w, h := g.at(16, 0)
			if x+w > g.CenterX+g.CenterW || y+h > g.GridBottom {
				t.Fatalf("last card clipped at %+v", tc)
			}
		}
	}
}

func TestPreview17ScaleRespectsActualWindow(t *testing.T) {
	if pickerFittedZoom(720, 405, 150) >= 1.5 {
		t.Fatal("must not render 150 percent sized buttons inside an 80 percent sized window")
	}
	if pickerFittedZoom(1350, 765, 150) != 1.5 {
		t.Fatal("full-size window should use genuine 150% controls")
	}
	if pickerFittedZoom(900, 510, 100) != 1 {
		t.Fatal("100 percent size window should use 100 percent controls")
	}
}

func TestPickerScaleStatusReportsAdaptedSize(t *testing.T) {
	if got := pickerScaleStatus(pickerFittedZoom(720, 405, 150), 150); got != "小工具 · 顯示 79%" {
		t.Fatalf("adapted scale: %q", got)
	}
	if got := pickerScaleStatus(pickerFittedZoom(1350, 765, 150), 150); got != "小工具" {
		t.Fatalf("full scale: %q", got)
	}
}

func TestWidePickerModeCardsKeepFollowingControlsReachable(t *testing.T) {
	g := pickerLayout(1240, 680, 150, 17)
	if !g.ModeExpanded {
		t.Fatal("wide owner-reference layout needs full-width mode cards")
	}
	for i := 0; i < len(pickerModes)-1; i++ {
		if rectsIntersect(g.modeRect(i, 0), g.modeRect(i+1, 0)) {
			t.Fatalf("mode cards %d and %d overlap", i, i+1)
		}
	}
	lastMode := g.modeRect(len(pickerModes)-1, 0)
	firstPreset := g.presetRect(0, 0)
	if lastMode.Y+lastMode.H >= firstPreset.Y {
		t.Fatalf("mode cards cover zoom presets: %+v %+v", lastMode, firstPreset)
	}
	lastPreset := g.presetRect(3, 0)
	if lastPreset.Y+lastPreset.H >= g.resetRect(0).Y {
		t.Fatal("zoom presets cover appearance controls")
	}
	reset := g.resetRect(g.LeftMaxScroll)
	if reset.Y < g.LeftContentTop || reset.Y+reset.H > g.LeftContentBottom {
		t.Fatalf("reset action unreachable after scrolling: %+v", reset)
	}
	compact := pickerLayout(720, 405, 150, 17)
	if compact.ModeExpanded || compact.modeRect(0, 0).Y != compact.modeRect(1, 0).Y {
		t.Fatal("narrow selector must retain its two-column mode controls")
	}
}
