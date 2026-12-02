//go:build windows

package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// This proves actual pixels, not just painted area: compare each clipped
// HWND render to the ordinary, unclipped glyph source, and check a one-pixel
// gap under its entire alpha mask (including antialiased fringe).
func TestEveryCollapsedGlyphKeepsFrameClearance(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	prior := studioStyle
	defer installStudioPalette(prior)
	const w, h = 40, 40
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("no test DC")
	}
	defer pDeleteDC.Call(dc)
	var ptr unsafe.Pointer
	bmi := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	bm, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bm == 0 || ptr == nil {
		t.Fatal("no test DIB")
	}
	defer pDeleteObject.Call(bm)
	old, _, _ := pSelectObject.Call(dc, bm)
	defer pSelectObject.Call(dc, old)
	pixels := unsafe.Slice((*uint32)(ptr), w*h)
	p := &Canvas{HDC: dc, W: w, H: h}
	c := state.Defaults()
	var ids []string
	for id := range iconNames {
		ids = append(ids, id)
	}
	for _, option := range websiteIconOptions {
		id, err := c.AddWebsiteWithIcon("Test site", "https://example.com/"+option.id, option.id)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	var frame, ref [w * h]uint32
	chip := pickerRect{0, 0, edgeTabW, edgeTabH}
	p.motionClip = chip
	p.motionHeader = h + 1
	paper := dRGB(114, 133, 160)
	ranchExamples := []string{"clock", "system", "weather", "note", "workbench", "book"}
	var ranchRendered [6][w * h]uint32
	for _, theme := range studioThemes {
		installStudioPalette(theme.key)
		slot := tabArtwork(theme.key).glyph
		if slot.size < 16 {
			t.Fatalf("%s has no icon slot", theme.key)
		}
		for _, id := range ids {
			glyph := configuredToolIconID(c, id)
			mask := loadIconMask(iconNames[glyph])
			if mask == nil {
				t.Fatalf("%s no glyph", id)
			}
			top := (slot.size - 16) * (slot.size + 15) / 2
			p.tool = widgetDesign(id)
			for stateID := 0; stateID < 3; stateID++ {
				p.motion = nil
				fx := studioInput{release: -1}
				if stateID > 0 {
					p.motion = &comicMotion{hot: chip}
					fx.hot = true
					if stateID == 2 {
						p.motion.held = chip
						fx.down = true
					}
				}
				p.fill(0, 0, w, h, paper)
				drawCollapsedTabShell(p, theme.key, fx)
				gdiIconFlush.Call()
				copy(frame[:], pixels)
				face := frame[(slot.y+slot.size/2)*w+slot.x+slot.size/2] & 0xffffff
				var iconPixels int
				for y := 0; y < slot.size; y++ {
					for x := 0; x < slot.size; x++ {
						if mask.GrayAt(x, y+top).Y == 0 {
							continue
						}
						iconPixels++
						for dy := -1; dy <= 1; dy++ {
							for dx := -1; dx <= 1; dx++ {
								ax, ay := slot.x+x+dx, slot.y+y+dy
								if !collapsedTabHit(theme.key, ax, ay) || frame[ay*w+ax]&0xffffff != face {
									t.Fatalf("%s %s state %d glyph and frame touch at %d,%d (size=%d origin=%d,%d)", theme.key, id, stateID, ax, ay, slot.size, slot.x, slot.y)
								}
							}
						}
					}
				}
				if iconPixels < 25 {
					t.Fatalf("%s %s glyph illegible (%d pixels)", theme.key, id, iconPixels)
				}
				var batch pickerIconBatch
				drawToolGlyph(p, &batch, glyph, slot.x, slot.y, slot.size, comicPaper)
				gdiIconFlush.Call()
				copy(ref[:], pixels)
				batch.close()
				p.fill(0, 0, w, h, paper)
				drawCollapsedIcon(p, c, id)
				gdiIconFlush.Call()
				changed := 0
				for i, actual := range pixels {
					if actual&0xffffff != ref[i]&0xffffff {
						t.Fatalf("%s %s state %d lost or changed glyph at %d,%d", theme.key, id, stateID, i%w, i/w)
					}
					if actual&0xffffff != frame[i]&0xffffff {
						changed++
					}
				}
				if changed < 25 {
					t.Fatalf("%s %s state %d missing expected visible glyph", theme.key, id, stateID)
				}
				if theme.key == "tankobon" && stateID == 0 {
					for i, example := range ranchExamples {
						if id == example {
							copy(ranchRendered[i][:], pixels)
						}
					}
				}
			}
		}
	}
	if out := os.Getenv("VANTORYN_FRAME_GALLERY"); out != "" {
		// Transparent native pixels, 4x nearest-neighbor. Add user labels in
		// the delivery sheet, without synthesizing any of the icon itself.
		sheet := image.NewRGBA(image.Rect(0, 0, len(ranchExamples)*160, 160))
		for i, pixels := range ranchRendered {
			for y := 0; y < edgeTabH; y++ {
				for x := 0; x < edgeTabW; x++ {
					if !collapsedTabHit("tankobon", x, y) {
						continue
					}
					v := pixels[y*w+x]
					c := color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255}
					for dy := 0; dy < 4; dy++ {
						for dx := 0; dx < 4; dx++ {
							sheet.SetRGBA(i*160+4*x+dx, 4*y+dy, c)
						}
					}
				}
			}
		}
		saveRailPNG(t, filepath.Join(out, "RanchIconsNative.png"), sheet)
	}
}
