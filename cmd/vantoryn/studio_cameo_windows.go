//go:build windows

package main

import "strings"

type cameoPose int

const (
	cameoSit cameoPose = iota
	cameoStep
	cameoCurl
	cameoPeek
	cameoProfile
	cameoSeal
)

type cameoStyle int

const (
	cameoWarm cameoStyle = iota
	cameoCool
	cameoNight
	cameoPlum
	cameoInk
	cameoScreen
	cameoPrint
)

type cameoPlacement struct {
	x, y, width int // anchor at the sprite's bottom center; coordinates are in thousandths
	pose        cameoPose
	style       cameoStyle
	flip        bool
}

// Each guest is set on an existing surface (a sill, step, bench or ledge).
// Screen and print scenes use a plausible CRT sprite or ink stamp instead.
var cameoScenes = map[string]cameoPlacement{
	"blockcraft": {887, 736, 26, cameoProfile, cameoCool, true},
	"music":      {248, 638, 28, cameoCurl, cameoPlum, false},
	"shop":       {381, 762, 23, cameoSit, cameoWarm, true},
	"rain":       {707, 829, 23, cameoCurl, cameoWarm, false},
	"arcade":     {550, 743, 29, cameoSit, cameoPlum, true},
	"circuit":    {744, 661, 29, cameoStep, cameoScreen, false},
	"cloud":      {653, 771, 27, cameoStep, cameoWarm, true},
	"ending":     {713, 913, 25, cameoProfile, cameoNight, false},
	"facets":     {662, 857, 28, cameoSit, cameoPlum, false},
	"grid":       {693, 799, 27, cameoSeal, cameoScreen, true},
	"linen":      {708, 716, 31, cameoCurl, cameoWarm, false},
	"marquee":    {790, 487, 29, cameoSeal, cameoPrint, false},
	"night":      {622, 807, 27, cameoStep, cameoNight, true},
	"orbit":      {764, 844, 26, cameoSeal, cameoScreen, false},
	"pageflip":   {408, 910, 19, cameoSeal, cameoInk, false},
	"paper":      {140, 404, 24, cameoSeal, cameoScreen, true},
	"pixels":     {816, 819, 28, cameoProfile, cameoCool, true},
	"sakura":     {613, 769, 28, cameoSit, cameoWarm, true},
	"tankobon":   {652, 858, 22, cameoStep, cameoWarm, true},
	"tatami":     {783, 823, 29, cameoCurl, cameoWarm, true},
	"tone":       {765, 814, 27, cameoPeek, cameoInk, true},
}

// Original hand-placed pixel poses. No pale keyline or generic cutout.
// x: body, s: shaded contour, h: brushed highlight, e: eyes, p: ears, w/b: collar/bow.
var cameoMasks = [...][]string{
	{
		"   x     x ",
		"   xx   xx ",
		"   xpxxxpx ",
		"   hxxxxxx ",
		"   xexxexx ",
		"    xxxxs  ",
		"     wdb  s",
		"    xbbx  s",
		"   hxxxx s ",
		"   xxxxxss ",
		"  ssxsss   ",
	},
	{
		"           ",
		"        x x",
		"  s     xxx",
		" sx   hxxex",
		" sxhhxxxxxs",
		"  xxxxxxxw ",
		"   xxbxxxs ",
		"  sxs sxs  ",
		"  ss    ss ",
	},
	{
		"           ",
		"        x x",
		"       xxpx",
		"  hhhhxxxxe",
		" hxxxxxxsxs",
		" xxxxxxxw  ",
		"  sxxxxxbs ",
		"   sssss   ",
	},
	{
		"           ",
		"   x    x  ",
		"  xpx  xpx ",
		"  hxxxxxxs ",
		"  xexxxexs ",
		"  xxxxxxxs ",
		"   xxwxx  ",
		"    bdb    ",
	},
	{
		"        x  ",
		"       hxx ",
		"      xxxpx",
		"  s   hxxex",
		"  xs  xxxxs",
		"  sx xxwbx ",
		"   sxhxxs  ",
		"    hxxxs  ",
		"    xxsss  ",
	},
	{
		"           ",
		"   x   x   ",
		"  xxx xxx  ",
		"  xxxxxxx  ",
		"  xexxexx  ",
		"  xxxxxxs  ",
		"   xxwxs   ",
		"    bdb    ",
	},
}

type cameoRGB [3]byte

type cameoPalette struct {
	body, shade, light, eye, ear, collar, bow cameoRGB
	strength                                  int
}

var cameoColors = [...]cameoPalette{
	{cameoRGB{49, 38, 36}, cameoRGB{34, 26, 29}, cameoRGB{99, 71, 59}, cameoRGB{221, 174, 100}, cameoRGB{133, 79, 79}, cameoRGB{229, 197, 145}, cameoRGB{181, 124, 62}, 225},
	{cameoRGB{29, 40, 58}, cameoRGB{22, 27, 44}, cameoRGB{65, 89, 111}, cameoRGB{237, 182, 105}, cameoRGB{122, 96, 116}, cameoRGB{199, 222, 219}, cameoRGB{167, 130, 81}, 222},
	{cameoRGB{29, 29, 49}, cameoRGB{19, 23, 40}, cameoRGB{77, 61, 100}, cameoRGB{241, 178, 86}, cameoRGB{102, 67, 94}, cameoRGB{179, 140, 106}, cameoRGB{176, 105, 66}, 211},
	{cameoRGB{44, 26, 49}, cameoRGB{33, 19, 41}, cameoRGB{93, 61, 101}, cameoRGB{229, 177, 125}, cameoRGB{147, 83, 121}, cameoRGB{226, 186, 174}, cameoRGB{181, 115, 108}, 230},
	{cameoRGB{54, 47, 51}, cameoRGB{46, 41, 47}, cameoRGB{95, 87, 91}, cameoRGB{184, 166, 147}, cameoRGB{113, 102, 107}, cameoRGB{183, 175, 163}, cameoRGB{125, 108, 102}, 190},
	{cameoRGB{66, 111, 135}, cameoRGB{46, 78, 107}, cameoRGB{116, 173, 179}, cameoRGB{213, 208, 148}, cameoRGB{122, 155, 165}, cameoRGB{143, 186, 190}, cameoRGB{122, 169, 162}, 176},
	{cameoRGB{90, 54, 45}, cameoRGB{71, 50, 42}, cameoRGB{141, 94, 72}, cameoRGB{218, 165, 106}, cameoRGB{159, 99, 84}, cameoRGB{219, 171, 123}, cameoRGB{175, 111, 70}, 179},
}

func (p cameoPalette) color(mark byte) (cameoRGB, bool) {
	switch mark {
	case 'x':
		return p.body, true
	case 's':
		return p.shade, true
	case 'h':
		return p.light, true
	case 'e':
		return p.eye, true
	case 'p':
		return p.ear, true
	case 'w':
		return p.collar, true
	case 'b', 'd':
		return p.bow, true
	}
	return cameoRGB{}, false
}

func cameoBlend(dst, src byte, strength int) byte {
	return byte((int(dst)*(255-strength) + int(src)*strength + 127) / 255)
}

func applyStudioCameo(b *wallBitmap, key string) {
	q, ok := cameoScenes[strings.TrimSuffix(key, "-thumb")]
	if !ok || b.W < 100 || b.H < 65 || len(b.Pixels) < b.W*b.H*4 {
		return
	}
	w := max(8, b.W*q.width/1000)
	mask, palette := cameoMasks[q.pose], cameoColors[q.style]
	h := max(5, (len(mask)*w+5)/11)
	x, y := b.W*q.x/1000-w/2, b.H*q.y/1000-h
	pixel := func(px, py int, col cameoRGB, strength int) {
		if px < 0 || py < 0 || px >= b.W || py >= b.H {
			return
		}
		i := (py*b.W + px) * 4
		b.Pixels[i] = cameoBlend(b.Pixels[i], col[2], strength)
		b.Pixels[i+1] = cameoBlend(b.Pixels[i+1], col[1], strength)
		b.Pixels[i+2] = cameoBlend(b.Pixels[i+2], col[0], strength)
	}
	// A short tinted contact shadow underneath, never a ring around the cat.
	if q.pose != cameoPeek && q.pose != cameoSeal && q.style != cameoScreen {
		for j := 0; j < max(1, h/9); j++ {
			for i := w/7 + j; i < w-w/9-j; i++ {
				pixel(x+i, y+h-1+j, palette.shade, 57-j*11)
			}
		}
	}
	for dy := 0; dy < h; dy++ {
		row := mask[dy*len(mask)/h]
		for dx := 0; dx < w; dx++ {
			sx := dx * 11 / w
			if q.flip {
				sx = 10 - sx
			}
			if sx >= len(row) {
				continue
			}
			if color, paint := palette.color(row[sx]); paint {
				pixel(x+dx, y+dy, color, palette.strength)
			}
		}
	}
}
