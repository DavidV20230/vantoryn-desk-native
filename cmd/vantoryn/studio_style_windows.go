//go:build windows

package main

import "unsafe"

// Palette order: desktop, sidebar, panel, cards, cards-alt, border;
// header, button, hover, trim, text, selected, highlight, secondary, muted.
var extraStudioPalettes = map[string][15]uintptr{
	"blockcraft": {0x222312, 0x323b23, 0x353c24, 0x3e482d, 0x363e21, 0x7e9e70, 0x2c3019, 0x425638, 0x547c55, 0x95b891, 0xebfdef, 0x62adc8, 0x87cfe7, 0xb1cd79, 0xd0ddc6},
	"music":      {0x2c1517, 0x41252b, 0x3f2228, 0x4b2c38, 0x3b222a, 0x96738e, 0x381b25, 0x653b4b, 0x884965, 0xb583a0, 0xffeef6, 0x729df4, 0x93baff, 0xdccba3, 0xe7d0dc},
	"shop":       {0x211724, 0x30273a, 0x33293c, 0x3b3148, 0x302636, 0x8980b2, 0x2b2133, 0x4c3d66, 0x665486, 0x9c92d2, 0xebf1ff, 0x93a7fb, 0xaad9fd, 0xc4afef, 0xccc8e5},
	"rain":       {0x352a19, 0x473824, 0x4a3926, 0x53432d, 0x423320, 0x9e9072, 0x40331f, 0x6a5740, 0x80694f, 0xbaaa8d, 0xfff8ef, 0xa6d2e4, 0xbbe4f7, 0xd1be9c, 0xe3ddce},
	"pageflip":   {0x211b29, 0x2d2639, 0x34283d, 0x3c2d49, 0x34263c, 0x71669c, 0x2c2138, 0x4b356c, 0x61438e, 0x9c7fc3, 0xf1effd, 0x9ab3f9, 0x8899ff, 0xc8d4f5, 0xd6c6e4},
	"ending":     {0x291b2d, 0x382437, 0x432a3d, 0x4d3045, 0x43283b, 0xa07191, 0x342335, 0x68405b, 0x7d4c6d, 0xca8cae, 0xf4e8fc, 0xa9c6ff, 0xbc99f3, 0xe6c5f5, 0xd9bddb},
	"arcade":     {0x22151e, 0x342230, 0x39253c, 0x4f2e49, 0x402640, 0x9d629b, 0x36223f, 0x6a3361, 0x865277, 0xc485c1, 0xf5e8ff, 0x93e8ff, 0xf47ac8, 0xefb8ff, 0xdcb9de},
	"tankobon":   {0x2f2c13, 0x3d3e1e, 0x3f4322, 0x4c512d, 0x403d20, 0x94ab75, 0x343919, 0x5a6a42, 0x687f52, 0xa9c99d, 0xf3fff4, 0xa1d2ff, 0xace9f8, 0xdaa4d7, 0xdbead5},
	"print":      {0x2a1523, 0x422234, 0x51243a, 0x5d3050, 0x421f32, 0xc06e9c, 0x341929, 0x784063, 0x994b84, 0xc97ba5, 0xfdf2ff, 0x78f4d1, 0x99fdf7, 0xbb8fec, 0xedcae2},
	"prism":      {0x231321, 0x382132, 0x46223d, 0x4a2647, 0x452640, 0x946891, 0x341b35, 0x67375d, 0x825678, 0xc092bd, 0xfff2ff, 0xbac8ff, 0xffa6ef, 0xf5ecb7, 0xd8c5df},
	"tea":        {0x201e22, 0x28252b, 0x302b32, 0x353038, 0x302d31, 0x6a5e68, 0x242126, 0x413746, 0x574955, 0x928594, 0xe2edf4, 0xa9c7e4, 0x8ca2d5, 0x91b09a, 0xc5bfc8},
	"ticket":     {0x201023, 0x352036, 0x452642, 0x4c2b4c, 0x43273b, 0x8a588d, 0x351824, 0x5e335c, 0x744474, 0xb47cab, 0xf6eaff, 0x88d3ff, 0x8f98ff, 0xbfd3ff, 0xd6bfdd},
	"manga": {0x21110d, 0x2e1b14, 0x36211c, 0x452825, 0x3b2628, 0x926958,
		0x372021, 0x603b38, 0x86505d, 0xbb8d86, 0xf8f1e9, 0xceebe5, 0xc69ce7, 0xe5d1a3, 0xd6c9cc},
	"neon": {0x241008, 0x34190f, 0x3b2012, 0x482616, 0x412318, 0x8c6746,
		0x371a12, 0x5e3125, 0x724831, 0xad8852, 0xffefe4, 0xf9f173, 0xf783e0, 0xffdb80, 0xd9c2af},
	"linen": {0x252422, 0x302e2c, 0x383634, 0x41403d, 0x3d3b39, 0x676461,
		0x302f2d, 0x4b4946, 0x57534e, 0x77736c, 0xf0eeeb, 0xc7d8dc, 0x99b8c8, 0xcdd9d3, 0xc4c1ba},
	"mochi": {0x261923, 0x382336, 0x3e2940, 0x49334c, 0x3f2d47, 0x866881,
		0x372638, 0x5c3e62, 0x714c75, 0xba8ab9, 0xfff0ff, 0xbddafc, 0xab90f7, 0xd0edd0, 0xe0c8e5},
	"pixel": {0x181e0e, 0x232d16, 0x283319, 0x2f3d20, 0x293726, 0x566946,
		0x252d16, 0x394b25, 0x4b5d31, 0x88aa6b, 0xeaf4e4, 0x82eba8, 0x83c6f5, 0xb7ffd2, 0xb7cba8},
}

func studioShape(p *Canvas, x, y, w, h, cut int, c uintptr) {
	if w < 2 || h < 2 {
		return
	}
	switch studioStyle {
	case "tankobon", "print", "pageflip", "ending", "arcade", "blockcraft", "music", "shop", "rain":
		cardSilhouette(p, pickerRect{x, y, w, h}, studioStyle, c)
	case "prism", "tea", "ticket":
		extraThemeShape(p, pickerRect{x, y, w, h}, studioStyle, c)
	case "linen":
		p.rounded(x, y, w, h, min(5, h/3), c)
	case "mochi":
		p.rounded(x, y, w, h, min(15, h/2), c)
	case "pixel":
		step := max(1, min(4, min(w, h)/4))
		p.fill(x+step, y, w-2*step, h, c)
		p.fill(x, y+step, w, h-2*step, c)
	case "manga": // Orbit Atlas has a capsule outline, not an ink panel.
		p.rounded(x, y, w, h, min(13, h/3), c)
	default:
		p.comicCut(x, y, w, h, cut, c)
	}
}

// Flat, static textures. No new timer or per-frame raster allocations.
func paintStudioTexture(p *Canvas, key string, x, y, w, h int, tint uintptr) {
	if w < 7 || h < 7 {
		return
	}
	if key != "tone" && key != "circuit" && key != "cloud" && key != "pixels" {
		return
	}
	brush, _, _ := pCreateSolidBrush.Call(tint)
	if brush == 0 {
		return
	}
	defer pDeleteObject.Call(brush)
	fill := func(x, y, w, h int) {
		r := RECT{int32(x), int32(y), int32(x + w), int32(y + h)}
		pFillRect.Call(p.HDC, uintptr(unsafe.Pointer(&r)), brush)
	}
	// Reuse one GDI pen for all paths; high-DPI surfaces don't create hundreds
	// of short-lived pens and brushes each time an animation invalidates.
	if key == "circuit" || key == "cloud" {
		pen, _, _ := pCreatePen.Call(PS_SOLID, 1, tint)
		if pen == 0 {
			return
		}
		defer pDeleteObject.Call(pen)
		op, _, _ := pSelectObject.Call(p.HDC, pen)
		ob, _, _ := pSelectObject.Call(p.HDC, brush)
		defer pSelectObject.Call(p.HDC, op)
		defer pSelectObject.Call(p.HDC, ob)
	}
	line := func(x, y, xx, yy int) {
		pMoveToEx.Call(p.HDC, signed(x), signed(y), 0)
		pLineTo.Call(p.HDC, signed(xx), signed(yy))
	}
	circle := func(x, y, r int) {
		pEllipse.Call(p.HDC, signed(x-r), signed(y-r), signed(x+r), signed(y+r))
	}
	step := max(1, max(w, h)/850)
	switch key {
	case "tone":
		for row := 4; row < h-3; row += 9 * step {
			for col := 4 + (row/9%2)*4; col < w-3; col += 9 * step {
				fill(x+col, y+row, 2, 2)
			}
		}
	case "circuit":
		for yy := 7; yy < h-5; yy += 34 * step {
			for xx := 5 + (yy%3)*16; xx+54 < w; xx += 85 * step {
				line(x+xx, y+yy+4, x+xx+11, y+yy+4)
				line(x+xx+11, y+yy+4, x+xx+17, y+yy)
				line(x+xx+17, y+yy, x+xx+51, y+yy)
				fill(x+xx+51, y+yy-1, 3, 3)
			}
		}
	case "cloud":
		for yy := 8; yy+13 < h; yy += 40 * step {
			for xx := 14 + (yy%3)*16; xx+13 < w; xx += 63 * step {
				circle(x+xx, y+yy+4, 5)
				circle(x+xx+7, y+yy+7, 3)
			}
		}
	case "pixels":
		for yy := 6; yy+7 < h; yy += 29 * step {
			for xx := 7 + (yy%3)*10; xx+7 < w; xx += 52 * step {
				fill(x+xx+2, y+yy, 2, 7)
				fill(x+xx, y+yy+2, 6, 2)
			}
		}
	}
}

func studioTextureKey(theme string) string {
	for _, v := range studioThemes[:studioNewCount] {
		if v.key == theme {
			return v.backdrop
		}
	}
	return ""
}
