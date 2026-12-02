//go:build windows

package main

import (
	"fmt"
	"math"
)

// Each built-in theme has an illustration, not just a tiling pattern.
// The same composition is used in the header and the background preview.
type sceneStyle struct {
	label  string
	shades [4]uintptr
}

func sceneFor(key string) sceneStyle {
	switch key {
	case "blockcraft":
		return sceneStyle{"BLOCKLANDS", [4]uintptr{0x282c14, 0x43532a, 0x6ca179, 0x74c1f0}}
	case "music":
		return sceneStyle{"MIDNIGHT RECORDS", [4]uintptr{0x291315, 0x4e2238, 0x967192, 0x80abf2}}
	case "shop":
		return sceneStyle{"CITY BOUTIQUE", [4]uintptr{0x2a1e2a, 0x46345a, 0x7467b6, 0x9fbff9}}
	case "rain":
		return sceneStyle{"WINDOW REVERIE", [4]uintptr{0x31271f, 0x5d452c, 0xb29e77, 0xc4e4f7}}
	case "pageflip":
		return sceneStyle{"MANGA / REDLINE", [4]uintptr{0x251b29, 0x3b2c63, 0x627bb7, 0xdcedf8}}
	case "ending":
		return sceneStyle{"AFTER THE CREDITS", [4]uintptr{0x3f2347, 0x694062, 0xac73bb, 0xbaaeff}}
	case "arcade":
		return sceneStyle{"INSERT COIN", [4]uintptr{0x351d26, 0x704b90, 0xca8ae1, 0xa1e5fd}}
	case "tankobon":
		return sceneStyle{"RAINBOW RANCH", [4]uintptr{0x403d20, 0x60764d, 0xaedaaa, 0xbaf5ff}}
	case "orbit":
		return sceneStyle{"ORBIT ATLAS", [4]uintptr{0x190e12, 0x493127, 0xb58970, 0xf0e6a9}}
	case "tone":
		return sceneStyle{"INK / 01", [4]uintptr{0x202025, 0x39343e, 0x8c929b, 0x9b81b8}}
	case "circuit":
		return sceneStyle{"AFTER HOURS", [4]uintptr{0x261c16, 0x704a2e, 0xefd18a, 0xa77bdf}}
	case "linen":
		return sceneStyle{"PAPER ATELIER", [4]uintptr{0x262624, 0x4f4742, 0xaba6b0, 0xd7c4b0}}
	case "cloud":
		return sceneStyle{"SWEET ORBIT", [4]uintptr{0x2c2030, 0x5e3a60, 0xb78cb9, 0xc3d6fb}}
	case "pixels":
		return sceneStyle{"CARTRIDGE 01", [4]uintptr{0x292b1d, 0x57533c, 0xadbc6b, 0xc6ab8d}}
	case "night":
		return sceneStyle{"MIDNIGHT INK", [4]uintptr{0x2e2018, 0x523c33, 0xd58c9c, 0xe9d8a0}}
	case "sakura":
		return sceneStyle{"LAST LIGHT", [4]uintptr{0x2d2034, 0x654452, 0xaf729f, 0xcfbbf6}}
	case "grid":
		return sceneStyle{"HANGAR 07", [4]uintptr{0x292626, 0x444a53, 0x7cadd6, 0xe3d5b2}}
	case "paper":
		return sceneStyle{"NEON SHOWDOWN", [4]uintptr{0x2a1523, 0x784063, 0xe28eb2, 0x92fab9}}
	case "facets":
		return sceneStyle{"GLASS STUDY", [4]uintptr{0x36271e, 0x594036, 0xe4be88, 0xcd9db7}}
	case "tatami":
		return sceneStyle{"TEA CEREMONY", [4]uintptr{0x242326, 0x554751, 0xbbc7dd, 0x93b594}}
	case "marquee":
		return sceneStyle{"NIGHT SHOW", [4]uintptr{0x291d2b, 0x47304d, 0x83acf1, 0x809bd9}}
	}
	return sceneStyle{}
}

func themeSceneKey(theme string) string {
	for _, v := range studioThemes {
		if v.key == theme {
			return v.backdrop
		}
	}
	return ""
}

func renderStudioMotif(p *Canvas, r pickerRect, key string, alpha, unit int) {
	style := sceneFor(key)
	if style.label == "" || r.W < 22 || r.H < 16 || alpha <= 0 {
		return
	}
	old, _, _ := pSaveDC.Call(p.HDC)
	if old != 0 {
		pIntersectClipRect.Call(p.HDC, signed(r.X), signed(r.Y), signed(r.X+r.W), signed(r.Y+r.H))
		defer pRestoreDC.Call(p.HDC, signed(-1))
	}
	X := func(x int) int { return r.X + r.W*x/120 }
	Y := func(y int) int { return r.Y + r.H*y/76 }
	C := func(n int) uintptr { return mixComic(backdrop, style.shades[n], alpha) }
	rect := func(x, y, w, h, n int) { p.fill(X(x), Y(y), max(1, X(x+w)-X(x)), max(1, Y(y+h)-Y(y)), C(n)) }
	stroke := func(n int) int {
		if n >= 2 {
			return max(2, unit*2)
		}
		return unit
	}
	l := func(x, y, x2, y2, n int) { p.line(X(x), Y(y), X(x2), Y(y2), C(n), stroke(n)) }
	dot := func(x, y, b, n int) { p.circle(X(x), Y(y), max(1, min(r.H*b/75, r.W*b/110)), C(n)) }
	poly := func(n int, q ...int) {
		var pt [18]POINT
		for i := 0; i < len(q)/2; i++ {
			pt[i] = POINT{int32(X(q[i*2])), int32(Y(q[i*2+1]))}
		}
		p.comicPoly(pt[:len(q)/2], C(n))
	}
	ring := func(x, y, a, b, n int) {
		pt := func(t float64) (int, int) {
			return r.X + int(math.Round(float64(r.W)*(float64(x)+float64(a)*math.Cos(t))/120)), r.Y + int(math.Round(float64(r.H)*(float64(y)+float64(b)*math.Sin(t))/76))
		}
		steps := 36
		for i := 0; i < steps; i++ {
			x0, y0 := pt(float64(i) * 2 * math.Pi / float64(steps))
			x1, y1 := pt(float64(i+1) * 2 * math.Pi / float64(steps))
			p.line(x0, y0, x1, y1, C(n), stroke(n))
		}
	}
	rect(0, 0, 120, 76, 0)
	switch key {
	case "pageflip":
		poly(1, 10, 20, 37, 9, 64, 15, 83, 9, 113, 19, 110, 66, 82, 58, 65, 66, 39, 61, 11, 67)
		poly(3, 13, 21, 39, 12, 62, 19, 62, 61, 38, 57, 13, 63)
		poly(2, 65, 21, 85, 13, 109, 20, 106, 62, 84, 54, 65, 60)
		for j := 0; j < 2; j++ {
			for i := 0; i < 2; i++ {
				x := 17 + 22*i
				y := 23 + 16*j
				rect(x, y, 18, 12, 1)
				rect(x+1, y+1, 16, 10, 3)
				l(x+3, y+8, x+12, y+2, 2)
			}
		}
		poly(3, 65, 19, 94, 9, 107, 7, 94, 24, 93, 43, 82, 52, 65, 61)
		poly(1, 92, 45, 94, 24, 106, 10, 103, 29, 104, 40)
		l(63, 22, 63, 60, 1)
		l(74, 39, 87, 32, 2)
		l(74, 43, 87, 36, 2)
		l(87, 20, 94, 16, 2)
		l(78, 26, 90, 20, 2)
	case "ending":
		dot(81, 29, 17, 3)
		poly(2, 0, 43, 32, 33, 56, 45, 80, 40, 120, 53, 120, 76, 0, 76)
		poly(1, 0, 52, 38, 43, 65, 61, 99, 50, 120, 56, 120, 76, 0, 76)
		for i := 0; i < 7; i++ {
			x := i * 19
			rect(x, 56-(i%3)*3, 12, 13+(i%3)*3, 0)
			rect(x+3, 61, 3, 2, 3)
		}
		for i := 0; i < 7; i++ {
			l(9, i*3+8, 25-(i%3)*4, i*3+8, 3)
		}
		dot(47, 21, 2, 3)
		dot(103, 15, 2, 3)
		dot(63, 11, 1, 3)
	case "arcade":
		poly(1, 11, 12, 109, 12, 113, 60, 104, 66, 14, 66, 7, 60)
		rect(16, 17, 88, 43, 0)
		for i := 0; i < 5; i++ {
			rect(26+i*13, 26+(i%2)*8, 8, 4, 2)
			rect(24+i*13, 30+(i%2)*8, 3, 3, 2)
			rect(33+i*13, 30+(i%2)*8, 3, 3, 2)
		}
		rect(48, 49, 19, 4, 3)
		rect(55, 45, 6, 5, 3)
		rect(57, 38, 2, 4, 3)
		rect(15, 68, 14, 3, 2)
		rect(93, 68, 11, 3, 3)
	case "tankobon":
		// Inked original manga page: establishing shot, close-up, then a
		// diagonal gutter into the reaction / movement panel.
		rect(4, 4, 41, 30, 1)
		rect(6, 6, 37, 26, 3)
		for i := 8; i < 39; i += 6 {
			rect(i, 21-(i/3)%9, 5, 13+(i/3)%9, 2)
		}
		l(7, 27, 43, 27, 1)
		l(9, 19, 38, 8, 2)
		for i := 9; i < 39; i += 6 {
			l(i, 29, i, 31, 1)
		}
		poly(1, 49, 4, 115, 4, 115, 35, 45, 40)
		poly(3, 51, 6, 113, 6, 113, 33, 48, 37)
		poly(1, 53, 6, 78, 6, 66, 21, 86, 13, 95, 7, 113, 6, 113, 12, 98, 12, 80, 19, 59, 30, 48, 30)
		poly(2, 59, 26, 74, 19, 89, 19, 99, 24, 84, 30, 68, 31)
		l(60, 25, 74, 20, 1)
		l(74, 20, 91, 20, 1)
		l(91, 20, 101, 24, 1)
		dot(80, 24, 5, 1)
		dot(78, 22, 2, 3)
		poly(1, 4, 39, 44, 39, 115, 36, 115, 72, 4, 72)
		poly(3, 6, 41, 43, 41, 113, 38, 113, 70, 6, 70)
		for i := 0; i < 11; i++ {
			l(7+i*10, 69, 60+(i-5)*3, 56, 2)
		}
		poly(1, 34, 55, 45, 43, 54, 49, 64, 43, 71, 48, 95, 44, 89, 55, 98, 60, 76, 61, 70, 69, 62, 65, 51, 70, 46, 62, 28, 63)
		poly(3, 39, 55, 46, 47, 53, 52, 64, 47, 71, 51, 89, 47, 85, 55, 91, 58, 75, 58, 69, 65, 62, 61, 53, 66, 50, 59, 35, 60)
		l(52, 56, 60, 55, 1)
		l(64, 55, 73, 54, 1)
		l(77, 54, 81, 53, 1)
		for j := 0; j < 4; j++ {
			for i := 0; i < 4; i++ {
				dot(11+i*3+j%2, 44+j*3, 1, 2)
			}
		}
	case "tatami": // Brush-painted enso, haze, ceramic bowl and a warm paper margin.
		poly(1, 0, 58, 24, 51, 43, 58, 65, 50, 88, 56, 120, 44, 120, 76, 0, 76)
		ring(66, 34, 29, 27, 2)
		ring(66, 34, 24, 22, 1)
		poly(0, 35, 21, 38, 14, 49, 20, 43, 24)
		poly(2, 42, 48, 90, 48, 82, 60, 52, 60)
		poly(1, 52, 54, 81, 54, 77, 62, 57, 62)
		l(52, 47, 79, 47, 3)
		l(60, 38, 56, 32, 2)
		l(56, 32, 63, 26, 2)
		l(74, 39, 70, 33, 3)
		l(70, 33, 76, 27, 3)
		rect(11, 13, 3, 36, 2)
		rect(15, 14, 1, 25, 1)
		rect(13, 55, 6, 5, 3)
	case "facets": // A cut crystal refracts three separate beams.
		poly(1, 0, 57, 49, 23, 77, 14, 120, 27, 120, 47, 77, 32, 54, 37, 0, 68)
		poly(2, 46, 37, 66, 10, 89, 27, 74, 65)
		poly(1, 46, 37, 69, 34, 74, 65)
		poly(3, 69, 34, 66, 10, 89, 27)
		l(69, 34, 120, 12, 2)
		l(69, 34, 120, 41, 3)
		l(74, 64, 117, 70, 2)
		dot(16, 45, 2, 3)
		dot(104, 14, 1, 3)
	case "marquee": // A projector beam falls across a torn film strip.
		poly(1, 39, 29, 120, 0, 120, 76, 38, 51)
		poly(2, 52, 29, 98, 22, 107, 51, 59, 58)
		poly(0, 57, 33, 96, 27, 101, 47, 62, 54)
		for i := 0; i < 6; i++ {
			rect(57+i*7, 27-i, 3, 3, 3)
			rect(63+i*7, 53-i, 3, 3, 1)
		}
		rect(9, 34, 30, 18, 2)
		dot(15, 27, 8, 1)
		dot(29, 25, 8, 2)
		dot(28, 25, 3, 0)
		poly(2, 35, 36, 45, 31, 45, 52, 35, 47)
	case "tone": // Ink-heavy sequential comic cuts, not a repeated dot wallpaper.
		poly(1, 0, 60, 29, 0, 58, 0, 29, 76, 0, 76)
		poly(2, 87, 0, 120, 0, 120, 32, 70, 49)
		poly(0, 98, 0, 104, 0, 87, 36, 81, 39)
		for i := 0; i < 5; i++ {
			l(11+i*20, 74, 48+i*6, 30, 1)
		}
		poly(3, 45, 22, 56, 31, 67, 23, 63, 37, 77, 44, 61, 47, 58, 62, 50, 51, 34, 54, 40, 43, 31, 34, 45, 35)
		poly(0, 48, 31, 56, 37, 63, 32, 60, 41, 68, 45, 58, 46, 56, 54, 51, 47, 41, 49, 45, 42, 39, 37, 49, 38)
	case "circuit": // Arcade racer, speed markers and hand-drawn player HUD.
		for i := 0; i < 7; i++ {
			rect(8+i*5, 9, 3, 3, 3)
		}
		rect(88, 9, 22, 5, 1)
		rect(88, 9, 17, 2, 3)
		dot(76, 29, 15, 1)
		l(8, 41, 114, 41, 2)
		for i := 0; i < 5; i++ {
			l(i*29-12, 76, 76, 41, 1)
		}
		l(0, 50, 120, 50, 1)
		l(0, 60, 120, 60, 2)
		l(0, 74, 120, 74, 1)
		poly(3, 42, 62, 48, 54, 62, 54, 69, 62, 67, 68, 43, 68)
		rect(49, 56, 13, 4, 0)
		rect(43, 64, 7, 2, 2)
		rect(61, 64, 7, 2, 2)
		rect(51, 69, 11, 2, 2)
		l(31, 65, 39, 64, 3)
		l(72, 64, 82, 65, 3)
		l(19, 24, 43, 24, 3)
		rect(22, 20, 6, 2, 2)
	case "linen": // Folded stationery and thread-bound notes.
		poly(1, 22, 20, 81, 6, 106, 51, 50, 69)
		poly(2, 32, 14, 83, 14, 95, 30, 95, 65, 32, 65)
		poly(1, 83, 14, 95, 30, 83, 30)
		rect(39, 23, 21, 4, 3)
		for i := 0; i < 4; i++ {
			l(40, 34+6*i, 76+i*2, 34+6*i, 1)
			dot(33, 31+7*i, 1, 3)
		}
		l(12, 62, 41, 40, 3)
		l(14, 63, 43, 43, 1)
	case "cloud": // Cream, berry and lilac confections in a small orbital scene.
		ring(70, 41, 47, 21, 1)
		ring(70, 41, 42, 16, 3)
		dot(42, 39, 16, 2)
		dot(39, 36, 11, 1)
		dot(36, 32, 4, 3)
		dot(82, 50, 20, 1)
		dot(82, 47, 15, 2)
		dot(76, 41, 4, 3)
		dot(83, 54, 2, 0)
		dot(92, 51, 2, 0)
		l(86, 56, 90, 55, 0)
		dot(103, 20, 8, 3)
		dot(18, 55, 4, 2)
		dot(68, 13, 3, 3)
	case "pixels": // Stepped ridges, a cartridge trail and a treasure marker.
		rect(84, 13, 10, 4, 2)
		rect(87, 10, 4, 10, 2)
		for i, n := range [...]int{13, 20, 30, 25, 39, 32, 21, 25, 35, 22, 15, 12} {
			rect(i*10, 76-n, 10, n, 1)
		}
		for i, n := range [...]int{9, 13, 18, 15, 21, 17, 11, 15, 22, 17, 13, 5} {
			rect(i*10, 76-n, 10, n, 2)
		}
		for i := 0; i < 4; i++ {
			rect(9+i*13, 20-i*3, 6, 2, 3)
		}
		rect(64, 34, 9, 6, 3)
		rect(66, 32, 5, 10, 3)
		rect(67, 36, 3, 3, 0)
	case "night": // Eclipse and stylized ink waves.
		dot(77, 28, 24, 3)
		dot(81, 25, 21, 0)
		for i := 0; i < 3; i++ {
			l(11, 73-i*7, 44, 53-i*4, 1)
			l(44, 53-i*4, 68, 56-i*3, 1)
			l(68, 56-i*3, 107, 47-i*2, 2)
		}
		dot(19, 24, 1, 3)
		dot(49, 11, 1, 2)
		dot(97, 9, 1, 3)
	case "sakura": // A single branch and irregular loose petals.
		l(3, 70, 28, 49, 2)
		l(28, 49, 52, 41, 2)
		l(52, 41, 108, 8, 2)
		l(48, 42, 52, 24, 1)
		l(61, 36, 79, 42, 1)
		for _, q := range [][2]int{{40, 41}, {52, 24}, {70, 27}, {80, 21}, {101, 12}, {89, 42}, {61, 54}, {28, 63}, {108, 34}} {
			x, y := q[0], q[1]
			poly(3, x-4, y, x, y-4, x+4, y-3, x+3, y+1, x, y+3)
			dot(x, y, 1, 2)
		}
	case "grid": // Robot helmet on its recharge cradle.
		poly(1, 8, 65, 31, 46, 42, 44, 42, 56, 78, 56, 78, 44, 90, 48, 112, 65, 92, 68, 26, 68)
		poly(2, 37, 27, 47, 14, 73, 14, 85, 28, 81, 44, 73, 53, 49, 53, 39, 43)
		poly(3, 57, 9, 63, 9, 65, 28, 55, 28)
		poly(0, 41, 29, 57, 34, 62, 34, 81, 29, 78, 40, 65, 44, 54, 44, 43, 39)
		l(44, 33, 56, 37, 3)
		l(65, 37, 78, 33, 3)
		rect(55, 47, 11, 3, 1)
		rect(35, 30, 4, 11, 3)
		rect(82, 30, 4, 11, 3)
		l(13, 61, 24, 52, 2)
		l(96, 52, 108, 61, 2)
	/*
		poly(1, 12, 66, 35, 11, 85, 11, 108, 66)
		poly(0, 22, 64, 41, 17, 79, 17, 98, 64)
		rect(58, 20, 5, 43, 3)
		l(32, 49, 85, 49, 1)
		l(39, 24, 83, 24, 2)
		for i := 0; i < 7; i++ {
			l(18+i*13, 69, 22+i*13, 64, 2)
		}
		rect(13, 14, 12, 4, 2)
		rect(95, 14, 12, 4, 3)*/
	case "paper": // Two offset printed inks with registration dots.
		poly(1, 16, 14, 82, 9, 105, 56, 40, 65)
		poly(2, 27, 23, 81, 17, 94, 52, 42, 56)
		poly(3, 32, 29, 86, 23, 100, 57, 47, 61)
		for j := 0; j < 4; j++ {
			for i := 0; i < 7; i++ {
				dot(53+i*5+j, 36+j*4, 1, 1)
			}
		}
		l(13, 12, 23, 12, 2)
		l(18, 7, 18, 17, 2)
		l(106, 64, 115, 64, 3)
		l(110, 60, 110, 69, 3)
	}
}

func drawContainedStudioScene(p *Canvas, frame pickerRect, key string, alpha int, fill uintptr) {
	p.fill(frame.X, frame.Y, frame.W, frame.H, fill)
	if drawEncodedStudioSceneVariant(p, frame, key, alpha, true) {
		return
	}
	drawStudioScene(p, frame, key, alpha)
}

func sceneMastheadNumber(index int) string {
	return fmt.Sprintf(uiPick("主題 %02d", "主题 %02d", "THEME %02d", "テーマ %02d"), index)
}

func sceneMastheadFits(w int, s func(int) int, key string) bool {
	return w >= s(645) && sceneFor(key).label != ""
}
func drawSceneMasthead(p *Canvas, w int, s func(int) int, key string) {
	style := sceneFor(key)
	if !sceneMastheadFits(w, s, key) {
		return
	}
	x := w - s(390)
	r := pickerRect{x, s(9), s(76), s(43)}
	drawContainedStudioScene(p, r, key, 218, backdrop)
	p.fitLabel(style.label, pickerRect{r.X + r.W + s(7), s(11), s(100), s(20)}, max(9, s(11)), 8, comicPaper, true, DT_LEFT)
	for i, v := range studioThemes {
		if v.backdrop == key {
			p.fitLabel(sceneMastheadNumber(i+1), pickerRect{r.X + r.W + s(7), s(31), s(100), s(13)}, max(8, s(9)), 8, mixComic(comicPaper, style.shades[3], 85), false, DT_LEFT)
			break
		}
	}
}
