package main

import "testing"

func TestPreviewHitRectangleDoesNotTouchFooters(t *testing.T) {
	for _, test := range []struct {
		w, h int
		zoom float64
	}{{900, 510, 1}, {675, 402, .75}, {1000, 650, 1.25}, {1350, 765, 1.5}} {
		g := pickerLayout(test.w, test.h, test.zoom*100, 17)
		r := g.previewRect()
		if r.X < g.RightX || r.X+r.W > g.RightX+g.RightW || r.Y < g.PanelTop || r.Y+r.H > g.FooterY {
			t.Fatalf("preview outside panel: %+v %+v", r, g)
		}
	}
}
