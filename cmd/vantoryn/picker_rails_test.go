package main

import "testing"

func TestAllPickerThemeRailsContainTheirControls(t *testing.T) {
	for _, theme := range studioThemes {
		for _, sz := range [][2]int{{920, 490}, {1350, 765}, {1920, 1000}, {850, 410}} {
			for _, zoom := range []float64{75, 100, 125, 150} {
				g := pickerLayout(sz[0], sz[1], zoom, 16)
				g.Theme = theme.key
				for _, offset := range []int{0, g.LeftMaxScroll / 2, g.LeftMaxScroll} {
					for _, target := range g.focusTargets(16, offset, 0) {
						right := false
						switch target.Kind {
						case "mode", "preset", "startup", "reset", "palette":
						case "mimi", "locale", "background-preview", "launch":
							right = true
						default:
							continue
						}
						r := target.Rect
						if r.W <= 0 || r.H <= 0 {
							t.Fatalf("%s %v %.0f %s invalid %+v", theme.key, sz, zoom, target.Kind, r)
						}
						left, width := g.LeftX, g.LeftW
						if right {
							left, width = g.RightX, g.RightW
						}
						for y := max(g.PanelTop+4, r.Y); y < min(g.PanelBottom-4, r.Y+r.H); y++ {
							edge := left
							if r.X < edge+2 || r.X+r.W > edge+width-4 {
								t.Fatalf("%s %v %.0f %s at y=%d outside rail: %+v", theme.key, sz, zoom, target.Kind, y, r)
							}
						}
					}
				}
			}
		}
	}
}
