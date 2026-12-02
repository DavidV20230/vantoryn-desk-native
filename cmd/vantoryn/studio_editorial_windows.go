//go:build windows

package main

// Editorial plates are rendered offline at the device's scale. The artwork
// and lettering are original; the functional labels remain in the UI layer.
func renderStudioScene(p *Canvas, r pickerRect, key string, alpha, unit int) {
	p.fill(r.X, r.Y, r.W, r.H, backdrop)
	if drawEncodedStudioScene(p, r, key, alpha) {
		return
	}
	style := sceneFor(key)
	if style.label == "" || r.W < 22 || r.H < 16 || alpha <= 0 {
		return
	}
	fx, fy, fw, fh := fitImageContain(120, 76, r.W, r.H)
	r = pickerRect{r.X + fx, r.Y + fy, fw, fh}
	save, _, _ := pSaveDC.Call(p.HDC)
	if save != 0 {
		pIntersectClipRect.Call(p.HDC, signed(r.X), signed(r.Y), signed(r.X+r.W), signed(r.Y+r.H))
		defer pRestoreDC.Call(p.HDC, signed(-1))
	}
	x := func(v int) int { return r.X + r.W*v/120 }
	y := func(v int) int { return r.Y + r.H*v/76 }
	c := func(v uintptr) uintptr { return mixComic(backdrop, v, alpha) }
	base, deep, mid, mark := style.shades[0], style.shades[1], style.shades[2], style.shades[3]
	shell := func(a, b, w, h int) pickerRect {
		return pickerRect{x(a), y(b), max(1, x(a+w)-x(a)), max(1, y(b+h)-y(b))}
	}
	fill := func(a, b, w, h int, k uintptr) { z := shell(a, b, w, h); p.fill(z.X, z.Y, z.W, z.H, c(k)) }
	line := func(a, b, d, e int, k uintptr) {
		p.line(x(a), y(b), x(d), y(e), c(k), max(unit, min(r.W, r.H)/110))
	}
	poly := func(k uintptr, a ...int) {
		var pt [12]POINT
		for i := 0; i < len(a)/2; i++ {
			pt[i] = POINT{int32(x(a[2*i])), int32(y(a[2*i+1]))}
		}
		p.comicPoly(pt[:len(a)/2], c(k))
	}
	ring := func(a, b, rx, ry int, k uintptr) {
		for i := 0; i < 20; i++ {
			points := [20][2]int{{100, 0}, {95, 31}, {81, 59}, {59, 81}, {31, 95}, {0, 100}, {-31, 95}, {-59, 81}, {-81, 59}, {-95, 31}, {-100, 0}, {-95, -31}, {-81, -59}, {-59, -81}, {-31, -95}, {0, -100}, {31, -95}, {59, -81}, {81, -59}, {95, -31}}
			m, n := points[i], points[(i+1)%20]
			line(a+rx*m[0]/100, b+ry*m[1]/100, a+rx*n[0]/100, b+ry*n[1]/100, k)
		}
	}
	typeLine := func(s string, a, b, w, h, size int, k uintptr, bold bool) {
		z := shell(a, b, w, h)
		f := max(1, r.H*size/76)
		if f < 7*unit || f > 170 {
			return
		}
		p.text(s, z.X, z.Y, z.W, z.H, f, c(k), bold, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	motif := func(a, b, w, h int) { renderStudioMotif(p, shell(a, b, w, h), key, alpha, unit) }
	forge := func(a, b, w, h int) {
		fill(a, b, w, h, deep)
		motif(a+2, b+2, w-4, h-4)
	}
	cross := func(a, b int, k uintptr) { line(a-3, b, a+3, b, k); line(a, b-3, a, b+3, k) }
	fill(0, 0, 120, 76, base)
	switch key {
	case "orbit": // Fallback for the bundled ringed atlas illustration.
		for _, star := range [][2]int{{13, 6}, {21, 23}, {33, 12}, {58, 26}, {73, 15}, {97, 8}, {109, 26}, {113, 39}, {45, 68}, {59, 62}, {16, 56}, {101, 68}} {
			fill(star[0], star[1], 1, 1, mid)
		}
		ring(87, 39, 32, 11, mid)
		p.circle(x(87), y(39), max(2, min(r.W*19/120, r.H*19/76)), c(mid))
		ring(87, 39, 25, 8, mark)
		p.circle(x(29), y(24), max(1, min(r.W*9/120, r.H*9/76)), c(deep))
		p.circle(x(48), y(54), max(1, min(r.W*6/120, r.H*6/76)), c(mid))
	case "tone": // Oversized lettering and one off-register ink panel.
		fill(7, 7, 106, 62, mark)
		fill(7, 7, 36, 62, deep)
		typeLine("INK", 10, 11, 33, 20, 15, mark, true)
		typeLine("01", 11, 44, 26, 15, 9, mid, false)
		motif(43, 12, 65, 49)
		line(43, 63, 108, 63, deep)
	case "circuit": // Arcade HUD, route map and focal car lane.
		fill(0, 0, 120, 13, deep)
		fill(8, 5, 24, 2, mark)
		typeLine("TIME ATTACK", 38, 2, 76, 10, 7, mark, true)
		motif(4, 15, 94, 55)
		fill(101, 15, 14, 55, deep)
		line(104, 62, 111, 48, mark)
		line(111, 48, 104, 45, mark)
		line(104, 45, 108, 30, mark)
		for i := 0; i < 4; i++ {
			fill(102, 18+i*4, 9-i, 1, mid)
		}
	case "linen": // Desk stationery with fine index and linen spine.
		fill(11, 10, 97, 57, mid)
		fill(14, 11, 91, 54, mark)
		for i := 0; i < 13; i++ {
			line(18, 14+i*4, 103, 14+i*4, mixComic(mark, mid, 88))
		}
		fill(16, 11, 9, 54, deep)
		motif(27, 15, 57, 43)
		typeLine("NOTES", 86, 19, 17, 8, 6, deep, true)
		line(86, 35, 101, 35, deep)
		line(86, 41, 100, 41, deep)
	case "cloud": // Illustrated confectionery package sticker system.
		fill(0, 0, 120, 12, deep)
		for i := 0; i < 6; i++ {
			fill(i*22, 0, 10, 12, mid)
		}
		motif(18, 15, 83, 49)
		ring(20, 50, 10, 10, mark)
		ring(101, 26, 9, 9, mark)
		typeLine("BERRY CLUB", 49, 61, 58, 10, 8, mark, true)
	case "facets": // Optical sample sheet.
		poly(deep, 15, 0, 120, 0, 101, 76, 0, 76)
		motif(15, 10, 96, 56)
		for i := 0; i < 5; i++ {
			line(5+i*4, 68, 8+i*4, 72, mid)
		}
		cross(107, 10, mark)
		typeLine("02 / OPTICS", 74, 62, 42, 11, 6, mark, false)
	case "tatami": // Ink and warm paper instead of a green screen.
		fill(13, 7, 94, 63, 0xc9dde9)
		fill(13, 7, 4, 63, deep)
		fill(32, 12, 72, 50, base)
		motif(32, 12, 72, 50)
		typeLine("茶", 20, 15, 12, 17, 12, deep, true)
		fill(22, 56, 5, 5, 0x62528a)
		line(32, 65, 103, 65, deep)
	case "marquee": // Numbered perforated cinema ticket, not a generic banner.
		fill(8, 10, 104, 55, deep)
		fill(11, 13, 98, 49, mid)
		motif(13, 15, 68, 44)
		for i := 0; i < 10; i++ {
			fill(86, 15+i*4, 1, 2, deep)
		}
		typeLine("ADMIT", 89, 20, 19, 9, 7, deep, true)
		typeLine("014", 89, 31, 19, 10, 8, deep, true)
		for i := 0; i < 5; i++ {
			fill(89+i*3, 49, 1, 7, deep)
		}
	case "pixels": // Handheld faceplate, readable unfiltered pixel display.
		fill(11, 5, 98, 65, deep)
		fill(14, 8, 91, 58, mid)
		forge(20, 12, 72, 43)
		fill(93, 43, 9, 3, base)
		fill(96, 40, 3, 9, base)
		fill(96, 20, 5, 5, mark)
		fill(89, 57, 11, 2, base)
		typeLine("POCKET", 24, 55, 63, 8, 7, deep, true)
	case "night": // Album sleeve: dark crescent and catalog spine.
		fill(4, 4, 112, 68, deep)
		motif(32, 4, 84, 68)
		line(30, 8, 30, 67, mid)
		typeLine("NO.", 7, 14, 22, 12, 8, mark, true)
		typeLine("09", 7, 27, 22, 19, 15, mark, true)
		fill(8, 59, 14, 1, mid)
		cross(106, 12, mark)
	case "sakura": // Postcard with a stamp and uncoated margin.
		fill(9, 10, 104, 56, mid)
		fill(11, 12, 100, 52, mark)
		motif(14, 15, 75, 46)
		fill(92, 16, 14, 13, deep)
		ring(97, 25, 6, 5, mid)
		for i := 0; i < 3; i++ {
			line(92, 40+i*5, 106, 40+i*5, deep)
		}
	case "grid": // Mech service panel with black/safety striped bays.
		fill(7, 8, 106, 60, deep)
		motif(31, 10, 73, 55)
		for i := 0; i < 8; i++ {
			line(9, 15+i*6, 21, 9+i*6, mark)
		}
		for i := 0; i < 4; i++ {
			fill(106, 17+i*8, 4, 3, mid)
		}
		typeLine("07", 12, 48, 20, 17, 14, mark, true)
	case "paper": // Offset registration, newsprint and large type.
		fill(8, 7, 105, 62, mark)
		motif(43, 12, 66, 50)
		typeLine("RISO", 10, 14, 36, 22, 14, deep, true)
		for i := 0; i < 6; i++ {
			line(12, 39+i*3, 34-(i%2)*6, 39+i*3, mid)
		}
		cross(105, 63, deep)
	case "tankobon": // Quiet book-cover margin, composed ink and gutters.
		fill(16, 3, 91, 70, mark)
		fill(16, 3, 6, 70, deep)
		typeLine("VANTORYN  /  VOL. 1", 24, 4, 80, 12, 8, deep, true)
		motif(24, 17, 79, 48)
		line(24, 67, 103, 67, mid)
	case "pageflip": // Two leaves over a clothbound book, quiet cloth margin.
		fill(3, 58, 114, 12, deep)
		motif(7, 2, 106, 68)
		fill(10, 69, 19, 2, mid)
		fill(91, 69, 15, 2, mark)
	case "ending": // Letterbox one sunset frame with a deliberate credit rail.
		fill(0, 5, 120, 66, deep)
		motif(0, 12, 120, 50)
		typeLine("AFTER THE CREDITS", 12, 62, 105, 11, 7, mark, true)
	case "arcade": // Cabinet art: screen, coin plate, controls.
		poly(deep, 13, 3, 107, 3, 116, 13, 110, 65, 105, 72, 13, 72, 4, 63, 5, 14)
		motif(16, 11, 88, 49)
		fill(31, 60, 10, 5, mark)
		fill(83, 61, 6, 5, mid)
		fill(69, 62, 4, 4, mark)
		fill(96, 60, 4, 4, mark)
		typeLine("1P", 10, 51, 12, 10, 7, mark, true)
	default:
		motif(0, 0, 120, 76)
	}
}
