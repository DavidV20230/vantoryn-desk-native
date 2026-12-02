package main

import "testing"

func TestGamingCompactControlsStayClearOfMetrics(t *testing.T) {
	for _, size := range []struct{ w, h int }{{390, 420}, {400, 440}, {600, 500}, {460, 650}} {
		g := gamingCompactRects(size.w, size.h)
		if rectsIntersect(g.Auto, g.Target) || rectsIntersect(g.Chart, g.Status) || rectsIntersect(g.Chart, g.Volume) || rectsIntersect(g.Volume, g.Status) || rectsIntersect(g.Volume, g.Output) || rectsIntersect(g.Status, g.Start) || rectsIntersect(g.Start, g.Report) {
			t.Fatalf("gaming controls overlap at %+v: %+v", size, g)
		}
		for _, tile := range g.Metrics {
			for _, control := range []pickerRect{g.Auto, g.Target, g.FPS, g.Ping, g.Chart, g.Volume, g.Status, g.Start, g.Report, g.Output, g.Input} {
				if rectsIntersect(tile, control) {
					t.Fatalf("gaming metric overlaps control at %+v: tile=%+v control=%+v", size, tile, control)
				}
			}
		}
		if rectsIntersect(g.FPS, g.Ping) || rectsIntersect(g.FPS, g.Chart) || rectsIntersect(g.Ping, g.Chart) {
			t.Fatalf("gaming live metrics overlap at %+v", size)
		}
	}
}

func TestGamingCompactFourMetricsFitAndAvoidVolume(t *testing.T) {
	for _, w := range []int{260, 320, 360, 480} {
		volume := gamingLiteVolumeRect(w, 128)
		chart := gamingLiteTrendRect(w, 128)
		if rectsIntersect(volume, chart) || chart.H < 8 {
			t.Fatalf("width %d sparkline collided with audio: %+v", w, chart)
		}
		for i, r := range gamingStatsRects(w) {
			if r.X < 12 || r.X+r.W > w-12 || r.W < 49 || r.Y+r.H > chart.Y {
				t.Fatalf("width %d metric %d collides: %+v, volume %+v", w, i, r, volume)
			}
			if i > 0 {
				prev := gamingStatsRects(w)[i-1]
				if prev.X+prev.W >= r.X {
					t.Fatalf("tiles overlap at width %d: %+v and %+v", w, prev, r)
				}
			}
		}
	}
}

func TestGamingHasOnlyDetailStripAndIcon(t *testing.T) {
	if smallPanel("gaming", 320, 198) || smallPanelButton("gaming", 500, 500).W != 0 {
		t.Fatal("legacy intermediate panel still enabled")
	}
	for _, w := range []int{320, 350, 480} {
		icon := gamingIconButton(w)
		for _, x := range []int{w - 119, w - 83, w - 47} {
			if rectsIntersect(icon, pickerRect{x, 14, 30, 27}) {
				t.Fatalf("icon control overlaps at width %d", w)
			}
		}
	}
}
