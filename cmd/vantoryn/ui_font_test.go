package main

import "testing"

func TestFontButtonRightRailGeometryAcrossPresets(t *testing.T) {
	for _, pct := range pickerZoomPresets {
		for _, sz := range [][2]int{{660, 400}, {800, 460}, {900 * pct / 100, 510 * pct / 100}, {1920, 1000}} {
			g := pickerLayout(sz[0], sz[1], float64(pct), 17)
			font := g.fontSizeButtonRect()
			lang := g.languageButtonRect()
			if font.X != lang.X || font.Y <= lang.Y+lang.H {
				t.Fatalf("%dx%d @ %d: font button is not below language: %+v vs %+v", sz[0], sz[1], pct, font, lang)
			}
			rects := []pickerRect{g.mimiCardRect(), g.studioPhotoRect(), lang, g.guideButtonRect(), font, g.launchRect()}
			for i, r := range rects {
				if r.W == 0 {
					continue
				}
				if r.X < g.RightX || r.Y < g.PanelTop || r.X+r.W > g.RightX+g.RightW || r.Y+r.H > g.PanelBottom {
					t.Fatalf("%dx%d @ %d: right rail spills: %+v", sz[0], sz[1], pct, r)
				}
				for _, q := range rects[:i] {
					if q.W > 0 && rectsIntersect(r, q) {
						t.Fatalf("overlap @ %v, %d: %+v, %+v", sz, pct, r, q)
					}
				}
			}
			count := 0
			for _, f := range g.focusTargets(17, 0, 0) {
				if f.Kind == "font-size" && f.Rect == font {
					count++
				}
			}
			if count != 1 {
				t.Fatalf("font accessibility bounds not shared at %v", sz)
			}
		}
	}
}
