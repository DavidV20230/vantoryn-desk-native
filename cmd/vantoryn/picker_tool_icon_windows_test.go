//go:build windows

package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestPickerToolGlyphHasNoSquareMatte(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldTheme := studioStyle
	defer installStudioPalette(oldTheme)
	const w, h = 760, 405
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("no native device")
	}
	defer pDeleteDC.Call(dc)
	var data unsafe.Pointer
	b := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	bm, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&b)), 0, uintptr(unsafe.Pointer(&data)), 0, 0)
	if bm == 0 || data == nil {
		t.Fatal("no proof bitmap")
	}
	defer pDeleteObject.Call(bm)
	prev, _, _ := pSelectObject.Call(dc, bm)
	defer pSelectObject.Call(dc, prev)
	pix := unsafe.Slice((*uint32)(data), w*h)
	p := &Canvas{HDC: dc, W: w, H: h}
	c := state.Defaults()
	ids := make([]string, 0, len(iconNames)+len(websiteIconOptions))
	for id := range iconNames {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, option := range websiteIconOptions {
		id, err := c.AddWebsiteWithIcon("Local test", "https://example.com/"+option.id, option.id)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	var batch pickerIconBatch
	defer batch.close()
	const probe = 64
	before := make([]uint32, probe*probe)
	snapshot := func() {
		gdiIconFlush.Call()
		for y := 0; y < probe; y++ {
			copy(before[y*probe:(y+1)*probe], pix[y*w:y*w+probe])
		}
	}
	matte := dRGB(59, 197, 213)
	for _, theme := range studioThemes {
		installStudioPalette(theme.key)
		for _, size := range []int{17, 24, 30, 42} {
			chip := pickerRect{12, 12, size, size}
			n := min(28, max(16, size-6))
			k := (size - n) / 2
			for _, hot := range []bool{false, true} {
				for _, on := range []bool{false, true} {
					p.fill(0, 0, probe, probe, matte)
					pickerToolIconShell(p, chip, theme.key, hot, on)
					snapshot()
					for _, id := range ids {
						if on && id == "web_add" {
							continue
						}
						if loadIconMask(iconNames[configuredToolIconID(c, id)]) == nil {
							t.Fatalf("missing glyph for %s", id)
						}
						cfg := c.Widgets[id]
						cfg.Visible = on
						c.Widgets[id] = cfg
						// Reset to the exact same theme-shaped chip.
						p.fill(0, 0, probe, probe, matte)
						drawPickerToolIcon(p, &batch, c, id, chip, theme.key, hot, comicPaper)
						assertIconDiff(t, before, pix, w, probe, chip.X+k, chip.Y+k, n, configuredToolIconID(c, id))
					}
				}
			}
		}
	}

	for _, id := range ids {
		glyph := configuredToolIconID(c, id)
		// Expanded header, sharing the centered production renderer.
		p.fill(0, 0, probe, probe, matte)
		drawToolBadge(p, widgetDesign(id), pickerRect{9, 7, 40, 41})
		snapshot()
		drawConfiguredToolIcon(p, c, id, 28, 27, 24, comicPaper)
		assertIconDiff(t, before, pix, w, probe, 16, 15, 24, glyph)

		// Collapsed widget: preserve the themed badge under the transparent glyph.
		p.fill(0, 0, probe, probe, matte)
		p.tool = widgetDesign(id)
		drawCollapsedTabShell(p, studioStyle, studioInput{release: -1})
		snapshot()
		drawCollapsedIcon(p, c, id)
		slot := tabArtwork(studioStyle).glyph
		assertIconDiff(t, before, pix, w, probe, slot.x, slot.y, slot.size, glyph)
	}

	out := os.Getenv("VANTORYN_FRAME_GALLERY")
	if out == "" {
		return
	}
	p.fill(0, 0, w, h, dRGB(18, 21, 32))
	fg := dRGB(241, 240, 248)
	p.rawText("VANTORYN DESK  /  SELECTOR DETAILS", 24, 12, 705, 26, 19, fg, true, DT_LEFT|DT_SINGLELINE)
	p.rawText("Stock chart icon   /   resting and hovered", 24, 45, 700, 25, 14, dRGB(168, 181, 211), false, DT_LEFT|DT_SINGLELINE)
	for i, key := range []string{"print", "arcade", "rain"} {
		installStudioPalette(key)
		x := 24 + i*245
		p.rawText(studioThemeName(key), x, 85, 224, 27, 17, fg, true, DT_LEFT|DT_SINGLELINE)
		for j, hot := range []bool{false, true} {
			r := pickerRect{x, 126 + j*78, 221, 65}
			fx := studioInput{hot: hot, release: -1}
			drawSelectedFrame(p, r, key, card, fx)
			drawPickerSelection(p, r, pickerSelectionBadge(r, 1.35), key, true, card)
			drawPickerToolIcon(p, &batch, c, "stocks", pickerRect{r.X + 12, r.Y + 13, 38, 38}, key, hot, ink)
			p.text("股票走勢", r.X+60, r.Y+10, 99, 24, 16, ink, true, DT_LEFT|DT_SINGLELINE|DT_VCENTER)
			label := "Resting"
			if hot {
				label = "Hovered"
			}
			p.rawText(label, r.X+60, r.Y+32, 99, 20, 11, muted, false, DT_LEFT|DT_SINGLELINE|DT_VCENTER)
		}
		for k, phase := range []float64{.31, .52, .71} {
			rail := pickerRect{x, 291 + k*16, 210, 9}
			drawFrameOrnament(dc, rail, key, studioLane{face: comicBase}, phase, k%2)
		}
	}
	gdiIconFlush.Call()
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, v := range pix {
		im.SetRGBA(i%w, i/w, color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255})
	}
	saveRailPNG(t, filepath.Join(out, "SelectorDetails.png"), im)
	p.fill(0, 0, w, h, dRGB(18, 21, 32))
	installStudioPalette("print")
	p.rawText("VANTORYN DESK  /  ALL TOOL GLYPHS", 24, 10, 708, 28, 19, fg, true, DT_LEFT|DT_SINGLELINE)
	p.rawText("Arcade theme: resting  /  hovered  /  collapsed", 24, 42, 708, 25, 14, dRGB(168, 181, 211), false, DT_LEFT|DT_SINGLELINE)
	for i, id := range ids {
		x, y := 16+(i%6)*123, 78+(i/6)*64
		label := id
		if state.IsWebID(id) {
			label = "web / " + configuredToolIconID(c, id)
		}
		if b := state.WidgetTitles[id]; b != "" {
			label = b
		}
		p.rawText(label, x, y, 118, 18, 13, fg, false, DT_LEFT|DT_SINGLELINE|DT_END_ELLIPSIS)
		drawPickerToolIcon(p, &batch, c, id, pickerRect{x, y + 20, 34, 34}, "print", false, ink)
		drawPickerToolIcon(p, &batch, c, id, pickerRect{x + 39, y + 20, 34, 34}, "print", true, ink)
		center := x + 94
		p.circle(center, y+37, 16, toolAccent(widgetDesign(id)))
		p.circle(center, y+37, 14, comicBase)
		drawToolGlyph(p, &batch, configuredToolIconID(c, id), center-11, y+26, 22, comicPaper)
	}
	gdiIconFlush.Call()
	for i, v := range pix {
		im.SetRGBA(i%w, i/w, color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255})
	}
	saveRailPNG(t, filepath.Join(out, "AllWidgetIcons.png"), im)

}

func assertIconDiff(t *testing.T, before, after []uint32, w, probe, x0, y0, n int, id string) {
	t.Helper()
	gdiIconFlush.Call()
	mask := loadIconMask(iconNames[id])
	top := (n - 16) * (n + 15) / 2
	diff := 0
	for y := 0; y < probe; y++ {
		for x := 0; x < probe; x++ {
			if after[y*w+x]&0xffffff == before[y*probe+x]&0xffffff {
				continue
			}
			dx, dy := x-x0, y-y0
			visible := dx >= 0 && dx < n && dy >= 0 && dy < n && mask.GrayAt(dx, top+dy).Y != 0
			if !visible {
				t.Fatalf("theme %s glyph %s size %d wrote square matte outside its mask at %d,%d", studioStyle, id, n, x, y)
			}
			diff++
		}
	}
	if diff < 8 {
		t.Fatalf("theme %s glyph %s size %d missing (%d visible pixels)", studioStyle, id, n, diff)
	}
}
