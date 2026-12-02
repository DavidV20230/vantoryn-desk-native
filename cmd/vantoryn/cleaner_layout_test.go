package main

import "testing"

func TestCleanerRowsDoNotCoverSummary(t *testing.T) {
	for _, size := range []struct{ w, h int }{{210, 290}, {370, 290}, {370, 400}, {600, 600}} {
		g := makeCleanerGeometry(size.w, size.h)
		info := pickerRect{28, 148, size.w - 56, 24}
		bar := pickerRect{26, g.BarY, size.w - 52, 8}
		for _, pair := range [][2]pickerRect{{info, g.Scan}, {info, g.Confirm}, {g.Summary, bar}, {bar, g.Scan}, {bar, g.Confirm}, {g.Scan, g.Automatic}, {g.Confirm, g.Automatic}, {g.Scan, g.Confirm}} {
			if rectsIntersect(pair[0], pair[1]) {
				t.Fatalf("cleaner controls overlap at %+v: %+v %+v", size, pair[0], pair[1])
			}
		}
		if g.Automatic.Y+g.Automatic.H > size.h || g.Scan.X < 0 || g.Confirm.X+g.Confirm.W > size.w {
			t.Fatalf("cleaner action outside window at %+v: %+v", size, g)
		}
	}
}
