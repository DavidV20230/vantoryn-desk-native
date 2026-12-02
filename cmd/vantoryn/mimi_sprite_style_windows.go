//go:build windows

package main

import (
	"bytes"
	"image/png"
	"sync"
	"time"
)

// A small copy of the canonical later four-paw pose guarantees that even a
// cold picker or a desktop pet whose atlas is still loading never shows
// the retired half-body portrait.
//
var mimiFourPawPNG []byte

var mimiFourPawOnce sync.Once
var mimiFourPawStage []byte

func mimiFourPawNeutral() []byte {
	mimiFourPawOnce.Do(func() {
		if im, err := png.Decode(bytes.NewReader(mimiFourPawPNG)); err == nil && im.Bounds().Dx() == 232 && im.Bounds().Dy() == 271 {
			timing := mimiSpriteTiming{TileWidth: 232, TileHeight: 271, Columns: 1, BaselineY: 265, AnchorX: 116}
			mimiFourPawStage = fitMimiSprite(im, timing, 0)
		}
	})
	return mimiFourPawStage
}

func paintFourPawCatStage(dst []byte) bool {
	src := mimiFourPawNeutral()
	if len(dst) < petSize*petSize*4 || len(src) != petSize*petSize*4 {
		return false
	}
	copy(dst, src)
	return true
}

// Portraits are reframed around the already approved full-body cat. Empty
// top padding from the transformation sheet is not scaled into the card.
var mimiFourPawCrop = pickerRect{53, 87, 117, 135}

func paintTourFourPawMimi(dst []byte, elapsed time.Duration, walking bool, direction int) bool {
	if !walking {
		return mimiGuideFramed(dst, mimiFourPawNeutral())
	}
	// A caller without a reused buffer (test/capture) can still render the same steps.
	var stage [petSize * petSize * 4]byte
	return paintTourFourPawTravel(dst, stage[:], elapsed, direction, 90)
}

func paintTourFourPawTravel(dst, stage []byte, elapsed time.Duration, direction, distance int) bool {
	t := max(0., min(1., float64(elapsed)/float64(guideTravel)))
	if !mimiBlackWalkSprite(stage, t, max(33, distance), direction) {
		return false
	}
	return mimiGuideFramed(dst, stage)
}

func mimiGuideFramed(dst, src []byte) bool {
	if len(dst) < petSize*petSize*4 || len(src) != petSize*petSize*4 {
		return false
	}
	clear(dst[:petSize*petSize*4])
	// Match the neutral portrait's scale, but leave room for its tail and
	// leading paws. Preserve the same baseline in idle and travel.
	mimiNearestSprite(dst, petSize, petSize, pickerRect{-43, -103, 317, 318}, src, pickerRect{0, 0, petSize, petSize})
	return true
}
func mimiNearestSprite(dst []byte, width, height int, target pickerRect, src []byte, source pickerRect) {
	if target.W <= 0 || target.H <= 0 || source.W <= 0 || source.H <= 0 || len(src) < petSize*petSize*4 || len(dst) < width*height*4 {
		return
	}
	for y := max(0, target.Y); y < min(height, target.Y+target.H); y++ {
		sy := source.Y + (y-target.Y)*source.H/target.H
		if sy < 0 || sy >= petSize {
			continue
		}
		for x := max(0, target.X); x < min(width, target.X+target.W); x++ {
			sx := source.X + (x-target.X)*source.W/target.W
			if sx < 0 || sx >= petSize {
				continue
			}
			at := 4 * (sy*petSize + sx)
			to := 4 * (y*width + x)
			copy(dst[to:to+4], src[at:at+4])
		}
	}
}

type mimiSpriteColor struct{ r, g, b int }
type mimiDye struct{ from, to mimiSpriteColor }

// Key colors are grouped into hand-chosen light/shadow steps. The bright
// rose-gold hair, mauve ribbon/cuffs, peach blush and gold-green eyes echo
// the original art rather than adding a fuzzy outline or full-frame blur.
var mimiGirlDyes = []mimiDye{
	{mimiSpriteColor{31, 7, 24}, mimiSpriteColor{27, 14, 38}}, {mimiSpriteColor{41, 11, 30}, mimiSpriteColor{44, 20, 51}}, {mimiSpriteColor{57, 19, 41}, mimiSpriteColor{59, 23, 62}}, {mimiSpriteColor{76, 27, 52}, mimiSpriteColor{78, 28, 78}},
	{mimiSpriteColor{88, 29, 56}, mimiSpriteColor{94, 33, 92}}, {mimiSpriteColor{112, 40, 75}, mimiSpriteColor{119, 43, 116}}, {mimiSpriteColor{128, 38, 85}, mimiSpriteColor{143, 42, 122}}, {mimiSpriteColor{142, 47, 106}, mimiSpriteColor{157, 50, 137}},
	{mimiSpriteColor{163, 53, 104}, mimiSpriteColor{183, 62, 152}}, {mimiSpriteColor{185, 68, 125}, mimiSpriteColor{203, 83, 172}}, {mimiSpriteColor{209, 91, 101}, mimiSpriteColor{228, 99, 152}}, {mimiSpriteColor{226, 111, 139}, mimiSpriteColor{242, 134, 183}},
	{mimiSpriteColor{252, 159, 84}, mimiSpriteColor{255, 172, 139}}, {mimiSpriteColor{238, 119, 74}, mimiSpriteColor{249, 137, 115}}, {mimiSpriteColor{251, 192, 124}, mimiSpriteColor{255, 205, 162}}, {mimiSpriteColor{241, 188, 101}, mimiSpriteColor{255, 203, 112}},
	{mimiSpriteColor{243, 192, 170}, mimiSpriteColor{255, 193, 184}}, {mimiSpriteColor{233, 162, 127}, mimiSpriteColor{243, 158, 152}}, {mimiSpriteColor{252, 242, 217}, mimiSpriteColor{255, 242, 229}}, {mimiSpriteColor{248, 222, 201}, mimiSpriteColor{255, 220, 209}},
	{mimiSpriteColor{113, 73, 68}, mimiSpriteColor{115, 69, 92}}, {mimiSpriteColor{89, 59, 54}, mimiSpriteColor{83, 51, 77}}, {mimiSpriteColor{149, 103, 89}, mimiSpriteColor{153, 90, 115}}, {mimiSpriteColor{175, 130, 109}, mimiSpriteColor{186, 119, 141}},
	{mimiSpriteColor{237, 176, 217}, mimiSpriteColor{250, 186, 228}}, {mimiSpriteColor{198, 144, 188}, mimiSpriteColor{218, 152, 218}}, {mimiSpriteColor{222, 192, 224}, mimiSpriteColor{232, 197, 251}},
	{mimiSpriteColor{204, 158, 21}, mimiSpriteColor{220, 174, 40}}, {mimiSpriteColor{249, 197, 34}, mimiSpriteColor{255, 209, 55}}, {mimiSpriteColor{252, 222, 72}, mimiSpriteColor{255, 228, 81}},
	{mimiSpriteColor{146, 159, 59}, mimiSpriteColor{159, 175, 88}}, {mimiSpriteColor{199, 202, 56}, mimiSpriteColor{215, 216, 84}}, {mimiSpriteColor{236, 227, 91}, mimiSpriteColor{247, 235, 105}},
	{mimiSpriteColor{94, 101, 64}, mimiSpriteColor{105, 113, 79}}, {mimiSpriteColor{158, 129, 69}, mimiSpriteColor{175, 130, 75}}, {mimiSpriteColor{195, 148, 70}, mimiSpriteColor{205, 143, 89}},
	{mimiSpriteColor{231, 223, 212}, mimiSpriteColor{244, 224, 230}}, {mimiSpriteColor{174, 180, 181}, mimiSpriteColor{190, 178, 216}}, {mimiSpriteColor{100, 107, 120}, mimiSpriteColor{107, 99, 151}},
	{mimiSpriteColor{32, 31, 39}, mimiSpriteColor{30, 25, 48}}, {mimiSpriteColor{28, 42, 62}, mimiSpriteColor{32, 40, 65}}, {mimiSpriteColor{65, 83, 115}, mimiSpriteColor{73, 84, 136}},
}

var mimiDyeOnce sync.Once
var mimiDyeLookup [32 * 32 * 32]mimiSpriteColor

func prepareMimiGirlDye() {
	mimiDyeOnce.Do(func() {
		sq := func(i int) int { return i * i }
		for ri := 0; ri < 32; ri++ {
			for gi := 0; gi < 32; gi++ {
				for bi := 0; bi < 32; bi++ {
					r, g, b := ri*8+4, gi*8+4, bi*8+4
					best := 1 << 29
					for _, d := range mimiGirlDyes {
						e := 3*sq(r-d.from.r) + 4*sq(g-d.from.g) + 3*sq(b-d.from.b)
						if e < best {
							best = e
							mimiDyeLookup[ri<<10|gi<<5|bi] = d.to
						}
					}
				}
			}
		}
	})
}

func styleMimiGirlPixels(px []byte, opaque bool) {
	prepareMimiGirlDye()
	for i := 0; i+3 < len(px); i += 4 {
		a := int(px[i+3])
		if opaque && a <= 18 {
			px[i], px[i+1], px[i+2], px[i+3] = 0, 0, 0, 0
			continue
		}
		if a < 24 || !opaque && a < 220 {
			continue
		}
		rgb := func(p byte) int { return min(255, (int(p)*255+a/2)/a) }
		d := mimiDyeLookup[(rgb(px[i+2])/8)<<10|(rgb(px[i+1])/8)<<5|rgb(px[i])/8]
		if a >= 249 {
			a = 255
		}
		px[i], px[i+1], px[i+2], px[i+3] = byte((d.b*a+127)/255), byte((d.g*a+127)/255), byte((d.r*a+127)/255), byte(a)
	}
	mimiGirlCheeks(px)
}

func mimiGirlCheeks(px []byte) {
	if len(px) != petSize*petSize*4 {
		return
	}
	// Find the broad skin band below the eyes even on posed frames. We only
	// accent already-colored skin, so no blush can float off the silhouette.
	skin := func(x, y int) bool {
		i := 4 * (y*petSize + x)
		return px[i+3] == 255 && px[i+2] == 255 && px[i+1] == 193 && px[i] == 184
	}
	type row struct{ x, w int }
	var band [petSize]row
	for y := 96; y <= 165; y++ {
		for x := 54; x < 172; {
			if !skin(x, y) {
				x++
				continue
			}
			first := x
			for x < 172 && skin(x, y) {
				x++
			}
			if w := x - first; w > band[y].w {
				band[y] = row{first, w}
			}
		}
	}
	best, y0 := 0, 0
	for y := 98; y <= 162; y++ {
		v := band[y]
		if v.w < 19 || v.w > 56 || band[y-1].w < 16 || band[y+1].w < 14 {
			continue
		}
		score := v.w*4 - 2*absMimi(y-123) + min(band[y-1].w, band[y+1].w)
		if score > best {
			best, y0 = score, y
		}
	}
	if y0 == 0 {
		return
	}
	v := band[y0]
	mimiGirlRibbon(px, v.x+v.w/2, y0)
	for _, x0 := range []int{v.x + v.w/5, v.x + v.w*4/5} {
		for _, r := range [][2]int{{x0 - 2, y0}, {x0 - 1, y0}, {x0, y0 - 1}, {x0 + 1, y0 - 1}} {
			if !skin(r[0], r[1]) {
				continue
			}
			i := 4 * (r[1]*petSize + r[0])
			px[i], px[i+1], px[i+2] = 172, 158, 247
		}
	}
}

func mimiGirlRibbon(px []byte, faceX, faceY int) {
	const scale = 2
	pattern := [6]string{
		".oo...oo.",
		"ohpo.ohpo",
		"ohppoppho",
		".opokoop.",
		"..op.op..",
		"..o...o..",
	}
	hair := func(x, y int) bool {
		j := (y*petSize + x) * 4
		r, g, b, a := int(px[j+2]), int(px[j+1]), int(px[j]), int(px[j+3])
		return a >= 242 && r >= 35 && b >= 40 && g < 115 && b > g+21
	}
	// Snap to the artwork grid and find a dense lock of hair above the eyes.
	// If a tightly occluded pose has no such lock, don't draw through it.
	tx, ty := (faceX-16)&^1, (faceY-36)&^1
	best, xx, yy := 0, 0, 0
	for y := max(40, ty-10); y <= min(122, ty+12); y += 2 {
		for x := max(56, tx-15); x <= min(157, tx+22); x += 2 {
			support := 0
			for _, d := range [...]struct{ x, y int }{{0, 0}, {-7, -3}, {7, -3}, {-5, 2}, {5, 2}, {-5, -3}, {5, -3}, {0, -4}, {-7, 1}, {7, 1}} {
				if hair(x+d.x, y+d.y) {
					support++
				}
			}
			if support < 8 {
				continue
			}
			v := 100 + 12*support - 2*absMimi(x-tx) - 3*absMimi(y-ty)
			if v > best {
				best, xx, yy = v, x, y
			}
		}
	}
	if best == 0 {
		return
	}
	for y, row := range pattern {
		for x, v := range row {
			var c mimiSpriteColor
			switch v {
			case 'o':
				c = mimiSpriteColor{76, 22, 74}
			case 'p':
				c = mimiSpriteColor{238, 107, 160}
			case 'h':
				c = mimiSpriteColor{255, 192, 216}
			case 'k':
				c = mimiSpriteColor{255, 227, 173}
			default:
				continue
			}
			for oy := 0; oy < scale; oy++ {
				for ox := 0; ox < scale; ox++ {
					sx, sy := xx+(x-4)*scale+ox, yy+(y-2)*scale+oy
					if !hair(sx, sy) {
						continue
					}
					i := 4 * (sy*petSize + sx)
					a := int(px[i+3])
					px[i], px[i+1], px[i+2] = byte((c.b*a+127)/255), byte((c.g*a+127)/255), byte((c.r*a+127)/255)
				}
			}
		}
	}
}

// These ranges are the existing character-visible frames of the atlas.
// Outside them the silhouette is the black cat or a transition-only flash.
func mimiAtlasGirlFrame(idx int) bool { return idx >= 48 && idx <= 101 }
