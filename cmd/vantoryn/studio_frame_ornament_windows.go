//go:build windows

package main

import (
	"math"
	"unsafe"
)

// The outer-frame effects are pairs of thin rails, separate from selector
// tiles. They are composed only in windows which call comicBegin; the
// appearance gallery stays still. Keep each rail in the decoration margin.
var frameAnchors = map[string][2]int{
	"manga": {0, 3}, "neon": {4, 1}, "linen": {2, 1}, "mochi": {0, 5},
	"prism": {1, 2}, "tea": {0, 4}, "ticket": {1, 3}, "pixel": {4, 3},
	"ink": {0, 2}, "sakura": {1, 5}, "mecha": {4, 5}, "print": {0, 1},
	"tankobon": {2, 3}, "pageflip": {4, 0}, "ending": {3, 0}, "arcade": {0, 3},
	"blockcraft": {2, 4}, "music": {1, 2}, "shop": {3, 5}, "rain": {4, 3},
}

func (p *Canvas) trackFrameOrnaments(id string) {
	if id == "" || p.motion == nil || !p.motion.studio.on || p.W < 135 || p.H < 76 {
		return
	}
	pair, ok := frameAnchors[studioStyle]
	if !ok {
		return
	}
	w, h := p.W, p.H
	span := min(230, max(36, w/3))
	side := min(155, max(26, h/3))
	zones := [...]pickerRect{{13, 2, span, 8}, {w - span - 13, 2, span, 8}, {13, h - 10, span, 8}, {w - span - 13, h - 10, span, 8}, {2, (h - side) / 2, 8, side}, {w - 10, (h - side) / 2, 8, side}}
	p.motion.studio.lanes = append(p.motion.studio.lanes, studioLane{
		upper: zones[pair[0]], lower: zones[pair[1]], seed: studioButtonSeed(id, 0, 0), role: studioFrame, face: comicBase,
	})
}

const frameSpriteWidth, frameSpriteDepth, frameSpriteSteps = 168, 8, 64

// Only the currently shown theme owns a pair of tiny immutable source
// atlases (1.32 MiB total). Neither paints nor drags rebuild a frame-shaped
// bitmap, allocate GDI brushes, or redraw the window content on each tick.
var activeFrameAtlas struct {
	key  string
	h, v studioBuffer
}

func openFrameAtlas(dc uintptr, w, h int) (studioBuffer, []uint32) {
	mem, _, _ := pCreateCompatibleDC.Call(dc)
	if mem == 0 {
		return studioBuffer{}, nil
	}
	bmi := bitmapInfo{Size: 40, Width: int32(w), Height: int32(-h), Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	bitmap, _, _ := pWallpaperDIB.Call(mem, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bitmap == 0 || ptr == nil {
		if bitmap != 0 {
			pDeleteObject.Call(bitmap)
		}
		pDeleteDC.Call(mem)
		return studioBuffer{}, nil
	}
	old, _, _ := pSelectObject.Call(mem, bitmap)
	if old == 0 || old == ^uintptr(0) {
		pDeleteObject.Call(bitmap)
		pDeleteDC.Call(mem)
		return studioBuffer{}, nil
	}
	return studioBuffer{mem, bitmap, old}, unsafe.Slice((*uint32)(ptr), w*h)
}

func prepareFrameAtlas(dc uintptr, key string) {
	a := &activeFrameAtlas
	if a.key == key {
		return
	}
	a.h.clear()
	a.v.clear()
	a.key = key
	const columns = frameSpriteSteps * 2 * frameSpriteDepth
	h, wide := openFrameAtlas(dc, frameSpriteWidth, columns)
	v, tall := openFrameAtlas(dc, columns, frameSpriteWidth)
	if wide == nil || tall == nil {
		h.clear()
		v.clear()
		return
	}
	for row := 0; row < 2; row++ {
		for i := 0; i < frameSpriteSteps; i++ {
			at := (row*frameSpriteSteps + i) * frameSpriteDepth
			s := frameSignature(key, float64(i)/float64(frameSpriteSteps), row)
			for y := 0; y < frameSpriteDepth; y++ {
				for x := 0; x < frameSpriteWidth; x++ {
					c := uint32(s[y*frameSpriteWidth+x])
					wide[(at+y)*frameSpriteWidth+x] = c
					tall[x*columns+at+y] = c
				}
			}
		}
	}
	a.h, a.v = h, v
}

func drawFrameOrnament(dc uintptr, r pickerRect, theme string, _ studioLane, phase float64, row int) {
	if r.W < 2 || r.H < 2 {
		return
	}
	prepareFrameAtlas(dc, theme)
	a := &activeFrameAtlas
	if a.h.dc == 0 {
		return
	}
	step := int(math.Floor(frameLoop(phase) * frameSpriteSteps))
	offset := uintptr((step + row*frameSpriteSteps) * frameSpriteDepth)
	src, x, y, w, h := a.h.dc, uintptr(0), offset, uintptr(frameSpriteWidth), uintptr(frameSpriteDepth)
	if r.H > r.W {
		src, x, y, w, h = a.v.dc, offset, 0, frameSpriteDepth, frameSpriteWidth
	}
	// AC_SRC_OVER + per-pixel source alpha, with premultiplied BGRA in DIB.
	pPanelAlphaBlend.Call(dc, signed(r.X), signed(r.Y), uintptr(r.W), uintptr(r.H), src, x, y, w, h, 0x01ff0000)
}

type frameInk uint32
type frameSprite [frameSpriteWidth * frameSpriteDepth]frameInk

func frameLoop(n float64) float64 { return n - math.Floor(n) }
func frameWave(n float64) float64 { return .5 - .5*math.Cos(n*2*math.Pi) }

func fInk(rgb uint32, alpha uint8) frameInk {
	a := uint32(alpha)
	return frameInk(a<<24 | ((rgb>>16)&255)*a/255<<16 | ((rgb>>8)&255)*a/255<<8 | (rgb&255)*a/255)
}

func (s *frameSprite) dot(x, y int, c frameInk) {
	if x >= 0 && x < frameSpriteWidth && y >= 0 && y < frameSpriteDepth {
		s[y*frameSpriteWidth+x] = c
	}
}
func (s *frameSprite) box(x, y, w, h int, c frameInk) {
	for j := max(0, y); j < min(y+h, frameSpriteDepth); j++ {
		for i := max(0, x); i < min(x+w, frameSpriteWidth); i++ {
			s[j*frameSpriteWidth+i] = c
		}
	}
}
func (s *frameSprite) line(x, y, x1, y1 int, c frameInk) {
	dx, dy := absInt(x1-x), -absInt(y1-y)
	sx, sy := 1, 1
	if x > x1 {
		sx = -1
	}
	if y > y1 {
		sy = -1
	}
	e := dx + dy
	for {
		s.dot(x, y, c)
		if x == x1 && y == y1 {
			return
		}
		b := 2 * e
		if b >= dy {
			e += dy
			x += sx
		}
		if b <= dx {
			e += dx
			y += sy
		}
	}
}
func (s *frameSprite) star(x, y, n int, c frameInk) {
	s.line(x-n, y, x+n, y, c)
	s.line(x, y-n, x, y+n, c)
	s.box(x-1, y-1, 3, 3, c)
}
func (s *frameSprite) silhouette(x, y int, c frameInk, glyph ...string) {
	for j, row := range glyph {
		for i, ch := range row {
			if ch != '.' && ch != ' ' {
				s.dot(x+i, y+j, c)
			}
		}
	}
}

// These are different animated objects, not a palette swap of the same
// flashing line. Each case independently defines its silhouette, movement,
// and timing. At 8 px tall the large horizontal spacing is intentional.
func frameSignature(key string, t float64, row int) frameSprite {
	var s frameSprite
	p := frameWave(t)
	switch key {
	case "manga": // Oblong orbit, ringed planet and traveling moon.
		halo, moon, star := fInk(0x8a9cff, 140), fInk(0xb3d1ff, 245), fInk(0xf7e6a4, 255)
		for u := 0; u < 168; u++ {
			i := float64(u) / 168 * 2 * math.Pi
			if u%2 == 0 {
				s.dot(u, 3+int(math.Sin(i)*3), halo)
				s.dot(u, 4+int(math.Sin(i+math.Pi)*3), halo)
			}
		}
		at := 23 + row*92
		s.silhouette(at, 0, moon, "...####...", "..######..", ".########.", ".########.", ".########.", "..######..", "...####...")
		s.line(at-10, 6, at+19, 2, star)
		x := 7 + int(t*151)
		s.star(x, 3+int(2*math.Sin(t*2*math.Pi)), 2, star)
	case "neon": // Circuit trace from pads to center die, two racing chips.
		trace, core, pulse := fInk(0x1765a7, 185), fInk(0x41ffff, 250), fInk(0xeca3ff, 255)
		for i := 0; i < 4; i++ {
			x := i * 42
			s.line(x, 6, x+13, 6, trace)
			s.line(x+13, 6, x+30, 1, trace)
			s.line(x+30, 1, x+41, 1, trace)
			s.box(x+2, 4, 3, 3, core)
			s.box(x+37, 0, 3, 2, core)
		}
		for i := 0; i < 2; i++ {
			x := int(frameLoop(t+float64(i)*.5) * 164)
			y := 6 - min(5, max(0, (x%42-13)*5/17))
			s.box(x, y-1, 5, 3, pulse)
		}
	case "linen": // A needle weaving through dashed cloth.
		thread, end := fInk(0xc8be99, 185), fInk(0xffedd3, 250)
		x := 7 + int(t*151)
		for i := 0; i < 12; i++ {
			if i*13 < x {
				s.line(i*13+4, 4+i%2, i*13+10, 2+i%2, thread)
			} else {
				s.dot(i*13+7, 4, thread)
			}
		}
		s.line(x-3, 5, x+10, 1, end)
		s.dot(x+7, 2, thread)
	case "mochi": // A trail of staggered cat pawprints.
		pad, toe := fInk(0xfaa8dc, 230), fInk(0xffe2f1, 250)
		for i := 0; i < 5; i++ {
			d := frameLoop(t + float64(i)*.16)
			if d > .78 {
				continue
			}
			x, y := 8+i*33, (i+row)%2
			s.silhouette(x, y, toe, "##.##.##", "##.##.##")
			s.silhouette(x, y+2, pad, "..####..", ".######.", ".######.", "..####..")
			if d < .16 {
				s.dot(x+9, y+2, toe)
			}
		}
	case "prism": // Slanted glass facets split an incoming beam.
		glass, beam := fInk(0x95eaff, 180), fInk(0xf6f3ff, 255)
		shards := [3]frameInk{fInk(0x71e2f9, 245), fInk(0xdfa5ff, 245), fInk(0xffb2d0, 245)}
		x := 23 + int(p*115)
		s.line(x-35, 5, x-7, 5, beam)
		s.line(x-7, 5, x+4, 0, glass)
		s.line(x+4, 0, x+11, 6, glass)
		s.line(x+11, 6, x-7, 5, glass)
		for i, c := range shards {
			s.line(x+6, 4, x+14+row*3+15*i, i*3, c)
			s.dot(x+27+i*15, i*3, c)
		}
	case "tea": // Teacup/saucer with rising, curling vapor.
		cup, steam := fInk(0xffd798, 253), fInk(0x9fe8cd, 195)
		for i := 0; i < 2; i++ {
			x := 41 + 70*i
			s.silhouette(x, 3, cup, "########.##", ".#....#.#.#", "..####...#.", "............", "##########..")
			for j := 0; j < 3; j++ {
				f := frameLoop(t + float64(i)*.4 + float64(j)*.2)
				y := 4 - int(f*6)
				h := int(math.Sin(f*math.Pi*2) * 2)
				s.line(x+3+j*3+h, y, x+6+j*3+h, y-1, steam)
			}
		}
	case "ticket": // Perforated film moves through an illuminated gate.
		strip, film, lit := fInk(0xa7754e, 205), fInk(0xffc37a, 210), fInk(0xfff0cd, 254)
		s.line(0, 0, 167, 0, strip)
		s.line(0, 7, 167, 7, strip)
		for j := -1; j < 9; j++ {
			x := j*24 + int(t*24)
			c := film
			if x >= 56 && x <= 107 {
				c = lit
			}
			s.box(x, 1, 4, 1, c)
			s.box(x, 6, 4, 1, c)
			s.line(x+5, 3, x+15, 3, c)
			s.dot(x+5, 4, c)
			s.dot(x+15, 4, c)
		}
		s.line(60, 1, 60, 6, lit)
		s.line(104, 1, 104, 6, lit)
	case "pixel": // Pixel invaders advance, alternate legs and fire.
		invader, shot := fInk(0x99ff9f, 250), fInk(0xffe89d, 255)
		moving := int(p*21) - 10
		for j := 0; j < 5; j++ {
			x := 17 + j*32 + moving
			s.silhouette(x, 1, invader, "..#.....#..", "...#####...", "..#######..", ".##.###.##.", "###########")
			if int(t*7)%2 == 0 {
				s.silhouette(x, 6, invader, ".#.......#.", "..##...##..")
			} else {
				s.silhouette(x, 6, invader, "..#.....#..", ".#.......#.")
			}
		}
		s.dot(74+moving+(int(t*5)%3)*32, 7-int(frameLoop(t*3)*6), shot)
	case "ink": // Nib makes an asymmetric brushstroke and leaves ink droplets.
		body, edge := fInk(0x8f78ca, 180), fInk(0xe0c8ff, 248)
		at := 18 + int(t*123)
		s.line(6, 5, at, 3, body)
		s.line(12, 6, at, 4, body)
		s.line(26, 7, at, 4, edge)
		s.line(max(40, at-45), 2, at, 3, edge)
		s.silhouette(at, 0, edge, "#...", "##..", "####", ".###", "..##")
		for i := 0; i < 4; i++ {
			x := at - i*24 - 4
			s.dot(x+5, i, edge)
			s.dot(x-3, 7-i%2, body)
		}
	case "sakura": // Rotating petals crossing a branch.
		petal, twig, center := fInk(0xffa8c9, 238), fInk(0xbf78a3, 162), fInk(0xffe4df, 250)
		s.line(5, 7, 63, 4, twig)
		s.line(63, 4, 91, 0, twig)
		s.line(63, 4, 93, 7, twig)
		for i := 0; i < 5; i++ {
			f := frameLoop(t + float64(i)*.196)
			x := 3 + int(f*163)
			y := 1 + int(2*frameWave(f*2.14))
			s.silhouette(x, y, petal, ".##..", "####.", ".####", "..##.")
			s.dot(x+2, y+2, center)
		}
	case "mecha": // Piston jaws lock together around a reactor.
		shell, warning, charge := fInk(0x9bc6dc, 245), fInk(0xffb269, 248), fInk(0x68feff, 255)
		in := int(p * 23)
		for i := 0; i < 2; i++ {
			x := 7 + in + i*(113-2*in)
			s.box(x+9, 1, 23, 6, shell)
			s.box(x+5, 2, 7, 4, shell)
			for j := 0; j < 5; j++ {
				s.line(x+7+j*4, 5, x+11+j*4, 2, warning)
			}
		}
		if p > .55 {
			s.box(69-int(p*2), 2, 30+int(p*4), 4, charge)
		} else {
			s.dot(82, 4, charge)
		}
	case "print": // VS: opposing orange/cyan slashes meet and recoil.
		first, second, burst := fInk(0xff8059, 255), fInk(0x62e7ff, 255), fInk(0xfff4d2, 255)
		l := 14 + int(p*67)
		r := 153 - int(p*67)
		for i := 0; i < 3; i++ {
			s.line(l-24-i*5, 7-i*2, l-i*2, 0+i*2, first)
			s.line(r+i*2, 0+i*2, r+24+i*5, 7-i*2, second)
			s.line(l-14-i*5, 7-i*2, l-i*2, 7-i*2, first)
			s.line(r+i*2, 7-i*2, r+14+i*5, 7-i*2, second)
		}
		if p > .82 {
			s.star(84, 3, 2, burst)
			s.dot(77, 1, burst)
			s.dot(91, 5, burst)
		}
	case "tankobon": // Jelly blobs squash on alternate landings.
		gel := [3]frameInk{fInk(0x9ef4bd, 250), fInk(0xf6a9d6, 244), fInk(0x9adaff, 244)}
		shine := fInk(0xffffe5, 255)
		for i, c := range gel {
			x, b := 22+i*53, frameLoop(t+float64(i)*.26)
			j := int(3 * math.Sin(b*math.Pi))
			if j < 1 {
				s.silhouette(x-3, 5, c, ".############.", "##############", "##############")
			} else {
				s.silhouette(x, 4-j, c, "..######..", ".########.", "##########", "##########", ".########.")
				s.dot(x+3, 5-j, shine)
				s.dot(x+6, 5-j, shine)
			}
		}
	case "pageflip": // Folding page edge with colored turning tip.
		paper, folding, rule := fInk(0xffedb5, 244), fInk(0xfd8c86, 245), fInk(0xae7a9d, 150)
		as := 15 + int(p*117)
		s.line(2, 7, as+18, 7, paper)
		s.line(as-12, 3, as+6, 3, rule)
		s.line(as+5, 0, as+18, 7, folding)
		s.line(as+5, 0, as+6, 6, paper)
		s.line(as+6, 6, as+18, 7, paper)
		s.line(as+22, 1, as+31, 1, rule)
		s.line(as+33, 4, as+45, 4, rule)
	case "ending": // End-credit titles scroll vertically under curtain tabs.
		gold, dim := fInk(0xffd4af, 243), fInk(0x9969a5, 182)
		s.box(3, 0, 23, 2, dim)
		s.box(142, 6, 23, 2, dim)
		for i := 0; i < 4; i++ {
			y := int(frameLoop(float64(i)*.25-t) * 8)
			w := [4]int{83, 42, 64, 24}[i]
			s.line((168-w)/2, y, (168+w)/2, y, gold)
		}
		s.dot(40, 4, gold)
		s.dot(128, 4, gold)
	case "arcade": // A maze chaser eats pellets carried down the rail.
		maze, pellet, player, ghost := fInk(0x8c6bfb, 178), fInk(0xffe6ad, 231), fInk(0xff9f49, 255), fInk(0x8cf8fa, 255)
		x := int(t * 158)
		s.line(1, 0, 166, 0, maze)
		s.line(1, 7, 166, 7, maze)
		for i := 0; i < 17; i++ {
			if i*10+3 > x {
				s.box(i*10+3, 3, 2, 2, pellet)
			}
		}
		if int(t*16)%2 == 0 {
			s.silhouette(x, 1, player, ".####.", "#####.", "####..", "####..", "#####.", ".####.")
		} else {
			s.silhouette(x, 1, player, ".####.", "######", "######", "######", "######", ".####.")
		}
		if x > 23 {
			s.silhouette(x-18, 1, ghost, ".####.", "######", "#.##.#", "######", "######", "##..##")
		}
	case "blockcraft": // Green-topped voxel terrain assembles in columns.
		earth, grass, grit := fInk(0xc08e55, 240), fInk(0x91e874, 255), fInk(0xffdd98, 250)
		count := 4 + int(p*14)
		for i := 0; i < count; i++ {
			x := 4 + i*9
			y := 1 + (i/3+row)%3
			s.box(x, y, 8, 8-y, earth)
			s.box(x, y, 8, 2, grass)
			s.dot(x+i%5+1, y+3, grit)
		}
	case "music": // Frequency bands and independent dominant beat.
		lav, rose, hot := fInk(0xbb8eff, 232), fInk(0xff9bda, 219), fInk(0xffeadc, 250)
		for i := 0; i < 21; i++ {
			x := 3 + i*8
			b := 1 + int(frameWave(t*2+float64(i)*.067)*float64(7-absInt(i-10)/3))
			s.box(x, 8-b, 4, b, lav)
			s.line(x, 8-b, x+3, 8-b, rose)
			if b > 5 {
				s.line(x, 6-b, x+3, 6-b, hot)
			}
		}
	case "shop": // Barcode scans left to right; receipt notches below it.
		light, receipt, laser := fInk(0x9eeed7, 230), fInk(0xffdfae, 246), fInk(0xffa883, 250)
		head := 12 + int(t*140)
		for i := 0; i < 20; i++ {
			x := 7 + i*8
			c := receipt
			if x < head {
				c = light
			}
			s.box(x, 0, 2+i%4, 5+i%2, c)
			s.dot(x+i%3, 7, receipt)
		}
		s.line(head-5, 7, head+4, 0, laser)
	case "rain": // Diagonal falling rain on one edge, ripple ellipse on another.
		drop, foam := fInk(0x7dcbef, 210), fInk(0xd8faff, 248)
		if row == 0 {
			for i := 0; i < 8; i++ {
				f := frameLoop(t*2 + float64(i)*.143)
				x, y := 8+i*21-int(f*11), int(f*14)-4
				s.line(x+6, y-4, x, y+3, drop)
				s.dot(x, y+3, foam)
			}
		} else {
			for i := 0; i < 3; i++ {
				f := frameLoop(t + float64(i)*.34)
				x, spread := 31+i*52, 2+int(f*21)
				s.line(x-spread, 4, x-spread/2, 2, drop)
				s.line(x-spread/2, 2, x+spread/2, 2, drop)
				s.line(x+spread/2, 2, x+spread, 4, drop)
				s.line(x-spread, 4, x-spread/2, 6, foam)
				s.line(x-spread/2, 6, x+spread/2, 6, foam)
				s.line(x+spread/2, 6, x+spread, 4, foam)
			}
		}
	}
	return s
}
