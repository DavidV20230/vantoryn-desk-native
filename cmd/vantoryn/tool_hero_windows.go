//go:build windows

package main

// Compact views share the data layout and hit boxes, but have an individual
// working surface. These are backgrounds, never values or fake samples.
func drawCompactToolSurface(p *Canvas, id string) {
	w, h := p.W, p.H
	if w < 150 || h < 143 {
		return
	}
	height := h - 103
	if height < 35 {
		return
	}
	r := pickerRect{12, 52, w - 24, height}
	c := mixComic(backdrop, toolAccent(p.tool), 27)
	edge := mixComic(c, toolAccent(p.tool), 60)
	shade := mixComic(c, edge, 104)
	y := r.Y
	drawPlate := func(r pickerRect, face uintptr) {
		// Compact readouts must not suddenly paint an opaque slab over
		// the active image when the detail window crosses its size cutoff.
		if !p.roundedPanel(r.X, r.Y, r.W, r.H, min(12, r.H/3), face) {
			materialPlate(p, r, face)
		}
	}
	switch id {
	case "clock":
		drawPlate(r, c)
		for i := 0; i < 11; i++ {
			x := r.X + 12 + i*(r.W-24)/10
			p.fill(x, y+r.H-7, 1, 3+i%3, edge)
		}
	case "focus":
		drawPlate(pickerRect{r.X + 8, y, r.W - 16, r.H}, c)
		drawToolPattern(p, toolFocus, pickerRect{w - 85, y + 12, 48, max(12, r.H-24)}, shade, false)
		p.line(r.X+19, y+9, r.X+19, y+r.H-9, edge, 1)
	case "calendar":
		drawPlate(r, c)
		p.fill(r.X, y+24, r.W, 2, edge)
		col := (w - 24) / 7
		row := (h - 122) / 7
		if row > 2 && col > 0 {
			for i := 0; i < 8; i++ {
				p.line(r.X+i*col, 77, r.X+i*col, min(y+r.H, 77+7*row), shade, 1)
			}
		}
	case "news":
		drawPlate(r, c)
		p.line(r.X, y+2, r.X+r.W, y+2, edge, 2)
		p.line(r.X+r.W-8, y+9, r.X+r.W-8, y+r.H-4, shade, 1)
	case "todo":
		drawPlate(r, c)
		p.fill(r.X, y+8, 2, r.H-16, edge)
		for i := 0; i < 3; i++ {
			p.fill(r.X+2, y+12+i*8, 2, 3, edge)
		}
	case "weather":
		drawPlate(r, c)
		drawToolPattern(p, toolWeather, pickerRect{w - 93, y + 8, 70, max(14, r.H-20)}, shade, false)
	case "gaming":
		drawPlate(r, c)
		drawToolPattern(p, toolGaming, pickerRect{w - 94, y + 9, 73, min(26, r.H-10)}, shade, false)
	case "dnd":
		drawPlate(r, c)
		drawToolPattern(p, toolDnd, pickerRect{w - 73, y + 14, 40, min(25, r.H-14)}, shade, false)
	case "stocks", "crypto":
		drawPlate(pickerRect{r.X, y, r.W, max(24, r.H+3)}, c)
		// Separate the quote strip from the graph without fake grid data.
		p.line(r.X+5, y+22, r.X+r.W-5, y+22, shade, 1)
	case "cleaner":
		drawPlate(r, c)
		drawToolPattern(p, toolCleaner, pickerRect{w - 92, y + 8, 73, min(25, r.H-11)}, shade, false)
	}
}
