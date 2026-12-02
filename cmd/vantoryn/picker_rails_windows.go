//go:build windows

package main

func drawPickerRail(p *Canvas, g pickerGeometry, right bool) {
	x, w := g.LeftX, g.LeftW
	if right {
		x, w = g.RightX, g.RightW
	}
	r := pickerRect{x, g.PanelTop, w, g.PanelBottom - g.PanelTop}
	if g.Theme == "prism" {
		p.rounded(r.X+2, r.Y+3, r.W-2, r.H-3, 5, comicInk)
		p.rounded(r.X, r.Y, r.W-2, r.H-3, 5, comicTrim)
		p.rounded(r.X+2, r.Y+2, r.W-6, r.H-7, 3, sidebar)
		return
	}
	comicPanel(p, r.X, r.Y, r.W, r.H, sidebar, comicTrim)
}

func drawPickerRailTrack(p *Canvas, g pickerGeometry, y, h, pos, thumb int, thumbColor uintptr) {
	s := func(v int) int { return pickerS(g, v) }
	x := g.LeftX + g.LeftW
	p.rounded(x-s(5), y, s(3), h, s(2), cardAlt)
	p.rounded(x-s(6), y+pos, s(5), thumb, s(3), thumbColor)
}

func pickerRailButton(p *Canvas, g pickerGeometry, r pickerRect, label, _ string, disabled, active bool) {
	if disabled {
		pickerDisabledButton(p, g, r.X, r.Y, r.W, r.H, label)
		return
	}
	pickerButton(p, g, r.X, r.Y, r.W, r.H, label, active)
}
