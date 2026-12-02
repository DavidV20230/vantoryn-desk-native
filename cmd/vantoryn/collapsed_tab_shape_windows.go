//go:build windows

package main

import (
	"encoding/binary"
	"unsafe"
)

// All tabs keep their 38px dock slot. Their painted and hit-tested footprint
// is the same authored pixel shape; the space outside it is real desktop.
type collapsedTabArtwork struct {
	outline             [edgeTabH]uint64
	outer, face, glints []byte
	light               uintptr
	glyph               collapsedGlyphSlot
}

var collapsedTabPacks = map[string]struct {
	path []int
	// Distinct corner accents in the theme's own palette (Windows BGR).
	light   uintptr
	details []int
}{
	"manga":  {[]int{0, 23, 5, 17, 9, 16, 11, 8, 17, 4, 25, 4, 31, 8, 33, 15, 38, 14, 38, 20, 33, 25, 29, 29, 25, 33, 16, 35, 9, 31, 8, 27, 2, 28, 0, 26}, 0xfd96dc, []int{5, 24, 9, 22, 28, 13, 32, 11, 34, 11}},
	"neon":   {[]int{0, 11, 10, 11, 15, 3, 34, 3, 38, 7, 38, 26, 32, 26, 23, 35, 4, 35, 0, 29}, 0xffd67d, []int{3, 15, 8, 15, 11, 11, 27, 28, 31, 28, 34, 24}},
	"linen":  {[]int{4, 2, 31, 2, 35, 6, 35, 36, 31, 37, 19, 31, 8, 37, 4, 35}, 0xc9d9e5, []int{10, 7, 14, 7, 26, 7, 30, 7, 8, 27, 8, 24}},
	"mochi":  {[]int{1, 16, 3, 11, 7, 11, 8, 6, 12, 4, 17, 7, 23, 7, 28, 4, 33, 7, 34, 11, 37, 14, 38, 22, 35, 30, 28, 34, 10, 34, 3, 30, 0, 24}, 0xb9a3fa, []int{6, 24, 8, 25, 29, 25, 31, 24, 11, 9, 27, 9}},
	"prism":  {[]int{19, 0, 29, 6, 36, 16, 38, 21, 31, 30, 20, 38, 9, 31, 0, 19, 7, 9}, 0xf0faf7, []int{18, 6, 22, 8, 29, 13, 7, 20, 11, 24, 20, 32}},
	"tea":    {[]int{1, 8, 6, 6, 32, 6, 37, 8, 38, 12, 35, 24, 29, 30, 25, 31, 28, 34, 26, 36, 12, 36, 10, 34, 13, 31, 9, 30, 3, 24, 0, 12}, 0xa6d7ef, []int{6, 12, 10, 12, 14, 12, 24, 12, 28, 12, 32, 12, 17, 33, 21, 33}},
	"ticket": {[]int{2, 4, 36, 4, 38, 6, 38, 14, 33, 17, 33, 21, 38, 24, 38, 32, 36, 34, 2, 34, 0, 32, 0, 24, 5, 21, 5, 17, 0, 14, 0, 6}, 0xbad8ff, []int{8, 9, 13, 9, 18, 9, 23, 9, 28, 9, 8, 29, 13, 29, 18, 29, 23, 29, 28, 29}},
	"pixel":  {[]int{3, 2, 29, 2, 29, 5, 35, 5, 35, 8, 37, 8, 37, 27, 33, 27, 33, 32, 28, 32, 28, 36, 3, 36, 3, 32, 0, 32, 0, 8, 3, 8}, 0xa8fbdb, []int{6, 8, 6, 12, 4, 10, 8, 10, 28, 26, 30, 24, 18, 31, 22, 31}},
	"ink":    {[]int{0, 10, 6, 5, 33, 5, 38, 10, 38, 27, 31, 31, 21, 31, 11, 38, 11, 31, 4, 31, 0, 27}, 0xdfeeff, []int{5, 12, 8, 10, 29, 10, 32, 12, 10, 28, 25, 27}},
	"sakura": {[]int{1, 16, 4, 12, 9, 11, 9, 7, 13, 3, 18, 5, 22, 3, 27, 6, 28, 11, 34, 12, 37, 17, 36, 22, 33, 24, 33, 29, 29, 34, 23, 32, 19, 36, 14, 33, 8, 34, 4, 30, 4, 25, 1, 22}, 0xc6a5fb, []int{11, 9, 16, 8, 24, 8, 29, 14, 29, 27, 24, 29, 11, 29, 7, 18}},
	"mecha":  {[]int{11, 2, 28, 2, 32, 9, 36, 9, 38, 14, 38, 24, 33, 25, 29, 34, 24, 37, 14, 37, 9, 34, 5, 25, 0, 24, 0, 14, 3, 9, 6, 9}, 0xb2f6f8, []int{13, 7, 17, 7, 21, 7, 25, 7, 4, 17, 6, 19, 31, 19, 33, 17, 18, 32}},
	"print":  {[]int{0, 12, 8, 4, 33, 4, 38, 9, 38, 15, 33, 16, 34, 21, 38, 20, 38, 26, 30, 34, 5, 34, 0, 29, 0, 22, 5, 21, 4, 16, 0, 17}, 0x79ddff, []int{8, 10, 11, 7, 14, 7, 27, 30, 30, 27, 32, 27, 30, 9, 7, 29}},
	// A stepped barn eave, notched silo and long grass base read at 38px.
	"tankobon":   {[]int{0, 13, 5, 13, 5, 10, 9, 10, 9, 7, 13, 7, 13, 4, 17, 4, 17, 2, 21, 2, 21, 4, 25, 4, 25, 7, 29, 7, 29, 10, 32, 10, 32, 6, 37, 6, 37, 11, 38, 11, 38, 28, 34, 28, 34, 33, 38, 33, 38, 37, 0, 37, 0, 33, 4, 33, 4, 24, 2, 24, 2, 16, 0, 16}, 0xb6ecff, []int{3, 15, 6, 13, 10, 10, 14, 7, 18, 5, 22, 7, 26, 10, 30, 13, 34, 8}},
	"pageflip":   {[]int{2, 3, 26, 3, 36, 13, 36, 31, 31, 36, 9, 36, 2, 31}, 0xbeebff, []int{26, 8, 26, 11, 28, 13, 31, 13, 8, 10, 8, 14, 28, 31, 26, 33}},
	"ending":     {[]int{2, 9, 31, 2, 36, 5, 37, 11, 29, 13, 37, 13, 37, 31, 34, 36, 4, 36, 1, 32, 1, 16, 4, 15}, 0xb4dfff, []int{5, 11, 8, 10, 11, 9, 18, 8, 21, 7, 24, 6, 29, 5, 31, 7, 8, 31, 31, 31}},
	"arcade":     {[]int{4, 3, 34, 3, 37, 7, 37, 23, 32, 23, 32, 28, 38, 28, 38, 36, 0, 36, 0, 28, 6, 28, 6, 23, 1, 23, 1, 7}, 0x94f8db, []int{7, 7, 10, 7, 13, 7, 28, 17, 30, 17, 32, 17, 6, 32, 30, 32}},
	"blockcraft": {[]int{19, 0, 37, 10, 37, 28, 20, 38, 1, 28, 1, 10}, 0x89d985, []int{9, 11, 12, 10, 15, 8, 18, 7, 23, 8, 27, 10, 30, 12, 8, 26, 30, 27}},
	"music":      {[]int{13, 2, 25, 2, 31, 5, 29, 8, 32, 11, 35, 9, 38, 15, 38, 24, 35, 30, 30, 35, 24, 38, 14, 38, 7, 35, 3, 30, 0, 23, 0, 15, 3, 8, 8, 4}, 0xffb8e8, []int{8, 11, 11, 8, 16, 6, 25, 31, 29, 28, 31, 24, 6, 26, 27, 8}},
	"shop":       {[]int{2, 11, 10, 11, 11, 5, 15, 2, 23, 2, 27, 5, 28, 11, 36, 11, 38, 33, 34, 37, 4, 37, 0, 33}, 0xc7d3ff, []int{15, 6, 18, 5, 21, 5, 24, 6, 7, 15, 30, 15, 9, 32, 28, 32}},
	"rain":       {[]int{19, 0, 25, 7, 29, 14, 34, 19, 37, 25, 36, 31, 29, 36, 23, 38, 13, 38, 5, 35, 1, 30, 1, 24, 5, 18, 10, 12, 14, 5}, 0xfcd7a1, []int{8, 20, 10, 17, 12, 14, 14, 12, 7, 25, 9, 29, 14, 33, 18, 34}},
}

var collapsedTabArt = buildCollapsedTabArtwork()

// Independent material swatches give the ranch badge three distinct layers:
// stair-step terracotta roof, cream siding, and a mint grass verge. All
// painted pixels belong to the same native window mask, including the tips.
var ranchTabRoof, ranchTabSiding, ranchTabVerge = buildRanchTabMaterials()

func buildRanchTabMaterials() ([]byte, []byte, []byte) {
	r := collapsedTabArt["tankobon"].outline
	var roof, siding, verge [edgeTabH]uint64
	for y := 0; y < edgeTabH; y++ {
		switch {
		case y >= 33:
			verge[y] = r[y]
		case y == 32:
			verge[y] = r[y] & ((3 << 6) | (3 << 30))
		case y < 13:
			roof[y] = r[y]
		case y <= 29:
			if y >= 15 {
				siding[y] = r[y] & ((3 << 4) | (3 << 31))
			}
		}
	}
	return packTabRegion(roof), packTabRegion(siding), packTabRegion(verge)
}

func buildCollapsedTabArtwork() map[string]collapsedTabArtwork {
	m := make(map[string]collapsedTabArtwork, len(collapsedTabPacks))
	coverage := buildCollapsedGlyphCoverage()
	for key, source := range collapsedTabPacks {
		var edge, inner, glyphBounds, marks [edgeTabH]uint64
		for y := 0; y < edgeTabH; y++ {
			for x := 0; x < edgeTabW; x++ {
				if tabPolygonPixel(source.path, x, y) {
					edge[y] |= 1 << x
				}
			}
		}
		for y := 1; y < edgeTabH-1; y++ {
			band := edge[y-1] & edge[y] & edge[y+1]
			glyphBounds[y] = band & (band << 1) & (band >> 1)
		}
		for y := 2; y < edgeTabH-2; y++ {
			row := edge[y]
			inner[y] = row & (row << 1) & (row >> 1) & (row << 2) & (row >> 2) & edge[y-2] & edge[y+2] & ((edge[y-1] & edge[y+1]) << 1) & ((edge[y-1] & edge[y+1]) >> 1)
		}
		for i := 0; i < len(source.details); i += 2 {
			x, y := source.details[i], source.details[i+1]
			for j := 0; j < 2; j++ {
				marks[y+j] |= (3 << x) & edge[y+j]
			}
		}
		glyph := fitCollapsedGlyphSlot(key, glyphBounds, coverage)
		if glyph.size == 0 {
			// Very asymmetric silhouettes can trade a frame pixel for
			// the still-mandatory one-pixel breathing room around the mark.
			glyph = fitCollapsedGlyphSlot(key, edge, coverage)
		}
		for y, mask := range glyph.clear {
			inner[y] |= mask
			marks[y] &^= mask
		}
		m[key] = collapsedTabArtwork{outline: edge, outer: packTabRegion(edge), face: packTabRegion(inner), glints: packTabRegion(marks), light: source.light, glyph: glyph}
	}
	return m
}

// Test the center of the pixel with integer even/odd intersections. The
// discrete mask drives both GetWindowRgn and the non-client mouse fallback.
func tabPolygonPixel(path []int, x, y int) bool {
	px, py := x*2+1, y*2+1
	on := false
	for i, j := 0, len(path)-2; i < len(path); j, i = i, i+2 {
		x0, y0, x1, y1 := 2*path[j], 2*path[j+1], 2*path[i], 2*path[i+1]
		if y0 > y1 {
			x0, y0, x1, y1 = x1, y1, x0, y0
		}
		if py >= y0 && py < y1 && (px-x0)*(y1-y0) < (x1-x0)*(py-y0) {
			on = !on
		}
	}
	return on
}

func packTabRegion(mask [edgeTabH]uint64) []byte {
	// RGNDATAHEADER followed by perfectly sorted, non-overlapping scan runs.
	buf := make([]byte, 32, 32+edgeTabH*16*2)
	set := func(out []byte, v int) { binary.LittleEndian.PutUint32(out, uint32(v)) }
	left, top, right, bottom := edgeTabW, edgeTabH, 0, 0
	count := 0
	for y, row := range mask {
		for x := 0; x < edgeTabW; {
			if row&(1<<x) == 0 {
				x++
				continue
			}
			start := x
			for x < edgeTabW && row&(1<<x) != 0 {
				x++
			}
			var rect [16]byte
			set(rect[0:], start)
			set(rect[4:], y)
			set(rect[8:], x)
			set(rect[12:], y+1)
			buf = append(buf, rect[:]...)
			left, top, right, bottom = min(left, start), min(top, y), max(right, x), max(bottom, y+1)
			count++
		}
	}
	if count == 0 {
		return nil
	}
	set(buf[0:], 32)
	set(buf[4:], 1)
	set(buf[8:], count)
	set(buf[12:], count*16)
	set(buf[16:], left)
	set(buf[20:], top)
	set(buf[24:], right)
	set(buf[28:], bottom)
	return buf
}

var pExtCreateTabRegion = gdi32.NewProc("ExtCreateRegion")
var pFillTabRegion = gdi32.NewProc("FillRgn")

func tabArtwork(theme string) collapsedTabArtwork {
	if a, ok := collapsedTabArt[theme]; ok {
		return a
	}
	return collapsedTabArt["ink"]
}

func tabRegion(data []byte) uintptr {
	if len(data) == 0 {
		return 0
	}
	r, _, _ := pExtCreateTabRegion.Call(0, uintptr(len(data)), uintptr(unsafe.Pointer(&data[0])))
	return r
}

func (a *Application) installCollapsedTabRegion(hwnd uintptr, theme string) bool {
	if r := tabRegion(tabArtwork(theme).outer); r != 0 {
		if ok, _, _ := pSetWindowRgn.Call(hwnd, r, 1); ok != 0 {
			return true
		}
		pDeleteObject.Call(r)
	}
	return false
}

func (a *Application) applyWidgetWindowShape(hwnd uintptr, id string, w, h int) {
	if _, collapsed := a.dockStatus(id); collapsed && w == edgeTabW && h == edgeTabH {
		if a.installCollapsedTabRegion(hwnd, studioStyle) {
			return
		}
	}
	setRounded(hwnd, w, h)
}

func collapsedTabHit(theme string, x, y int) bool {
	a := tabArtwork(theme)
	return x >= 0 && x < edgeTabW && y >= 0 && y < edgeTabH && a.outline[y]&(1<<x) != 0
}

func paintTabMask(p *Canvas, data []byte, col uintptr) {
	reg := tabRegion(data)
	if reg == 0 {
		return
	}
	defer pDeleteObject.Call(reg)
	b, _, _ := pCreateSolidBrush.Call(col)
	if b == 0 {
		return
	}
	defer pDeleteObject.Call(b)
	pFillTabRegion.Call(p.HDC, reg, b)
}

func drawCollapsedTabShell(p *Canvas, theme string, fx studioInput) {
	a := tabArtwork(theme)
	themeAccent := selectedFrames[theme].accent
	accent := mixComic(themeAccent, toolAccent(p.tool), 80)
	if fx.hot {
		accent = mixComic(accent, comicPaper, 95)
	}
	if fx.release >= 0 {
		accent = mixComic(accent, a.light, 135)
	}
	face := mixComic(comicBase, accent, 31)
	if fx.down {
		face = mixComic(comicBlueHi, comicBase, 75)
	}
	paintTabMask(p, a.outer, accent)
	paintTabMask(p, a.face, face)
	if theme == "tankobon" {
		roof := dRGB(224, 112, 122)
		siding := dRGB(198, 152, 91)
		verge := dRGB(106, 189, 148)
		if fx.hot {
			roof = mixComic(roof, comicPaper, 54)
			verge = mixComic(verge, comicPaper, 45)
		}
		paintTabMask(p, ranchTabRoof, roof)
		paintTabMask(p, ranchTabSiding, siding)
		paintTabMask(p, ranchTabVerge, verge)
	}
	paintTabMask(p, a.glints, mixComic(accent, a.light, 170))
}
