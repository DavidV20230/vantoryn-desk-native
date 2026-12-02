package main

import "testing"

func TestFourEdgeCollapse(t *testing.T) {
	a := dockBounds{Left: 0, Top: 0, Right: 1920, Bottom: 1000}
	for _, tt := range []struct {
		side string
		x, y int
	}{{"left", 0, 30}, {"right", 1872, 30}, {"top", 100, 0}, {"bottom", 100, 970}} {
		x, y := dockTabPosition(tt.side, a, 100, 30, 48, 30)
		if x != tt.x || y != tt.y {
			t.Errorf("%s %d/%d", tt.side, x, y)
		}
	}
	if got := nearestDockSide(a, 100, 1, 400, 300, 12); got != "top" {
		t.Fatal(got)
	}
	if got := nearestDockSide(a, 5, 100, 400, 300, 12); got != "left" {
		t.Fatal(got)
	}
	if got := nearestDockSide(a, 150, 100, 400, 300, 12); got != "" {
		t.Fatal(got)
	}
}
func TestExpandPlacement(t *testing.T) {
	a := dockBounds{0, 0, 1920, 1080}
	x, y := dockExpandedPosition("bottom", a, 150, 800, 450, 400)
	if x != 150 || y != 680 {
		t.Fatal(x, y)
	}
}

func TestCompactAutomaticallyChoosesNearestEdge(t *testing.T) {
	area := dockBounds{0, 0, 1920, 1080}
	cases := []struct {
		x, y, w, h int
		want       string
	}{
		{100, 300, 300, 120, "left"}, {1400, 300, 300, 120, "right"},
		{800, 30, 300, 120, "top"}, {800, 920, 300, 120, "bottom"},
	}
	for _, tc := range cases {
		if got := nearestEdgeForCompact(area, tc.x, tc.y, tc.w, tc.h); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
}

func TestDockTabsUseDistinctSlots(t *testing.T) {
	area := dockBounds{-1920, 90, 0, 1150}
	var used []dockBounds
	for i := 0; i < 12; i++ {
		x, y := dockTabOpenSlot("top", area, -1020, 90, 38, 38, used)
		if y != area.Top || x < area.Left || x+38 > area.Right {
			t.Fatalf("slot outside the monitor, x=%d y=%d", x, y)
		}
		for _, r := range used {
			if x < r.Right+4 && x+38+4 > r.Left {
				t.Fatalf("tab %d overlaps existing slot %+v", i, r)
			}
		}
		used = append(used, dockBounds{x, y, x + 38, y + 38})
	}
}

func TestWidgetTitleDropCompactTopKeepsTheReadout(t *testing.T) {
	// Secondary monitor with a top taskbar; snap to work area, not desktop Y=0.
	area := dockBounds{-1920, 40, 0, 1080}
	cases := []struct {
		name, id                         string
		w, h, startX, startY, endX, endY int
		compact, auto                    bool
		wantSide                         string
		align                            bool
	}{
		{"gaming-strip", "gaming", 350, 128, -1400, 270, -1350, 47, true, true, "top", true},
		{"gaming-strip-crosses-edge", "gaming", 350, 128, -1400, 270, -1350, 34, true, true, "top", true},
		{"gaming-strip-without-snap", "gaming", 350, 128, -1400, 270, -1350, 47, true, false, "", false},
		{"gaming-strip-not-at-edge", "gaming", 350, 128, -1400, 270, -1350, 53, true, true, "", false},
		{"gaming-strip-parallel", "gaming", 350, 128, -1400, 47, -1350, 47, true, true, "", false},
		{"gaming-strip-away-from-top", "gaming", 350, 128, -1400, 42, -1350, 47, true, true, "", false},
		{"gaming-strip-side-unchanged", "gaming", 350, 128, -1400, 270, -1916, 270, true, true, "", false},
		{"gaming-strip-bottom-unchanged", "gaming", 350, 128, -1400, 270, -1400, 950, true, true, "", false},
		{"gaming-detail-original-icon", "gaming", 450, 500, -1400, 270, -1350, 47, false, true, "top", false},
		{"system-small", "system", 266, 204, -1400, 270, -1350, 47, false, true, "top", true},
		{"stocks-small", "stocks", 310, 220, -1400, 270, -1350, 47, false, true, "top", true},
		{"crypto-small", "crypto", 308, 218, -1400, 270, -1350, 47, false, true, "top", true},
		{"clock-compact", "clock", 240, 128, -1400, 270, -1350, 47, true, true, "top", true},
		{"workbench-top-icon", "workbench", 400, 420, -1400, 270, -1350, 47, false, true, "top", false},
		{"workbench-short-top-icon", "workbench", 340, 210, -1400, 270, -1350, 47, false, true, "top", false},
		{"workbench-top-opt-out", "workbench", 400, 420, -1400, 270, -1350, 47, false, false, "", false},
		{"workbench-interior-drop", "workbench", 400, 420, -1400, 270, -1350, 53, false, true, "", false},
		{"picker-excluded", "_picker", 700, 400, -1400, 270, -1350, 47, false, true, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			end := dockBounds{tc.endX, tc.endY, tc.endX + tc.w, tc.endY + tc.h}
			side, align := widgetTitleDrop(tc.id, tc.compact, tc.auto, area, tc.startX, tc.startY, end, tc.w, tc.h)
			if side != tc.wantSide || align != tc.align {
				t.Fatalf("got side=%q align=%v, want %q %v", side, align, tc.wantSide, tc.align)
			}
		})
	}
}
