//go:build windows

package main

import (
	"image"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// One reusable 32 px sprite surface per group of icons. No bitmap/brush is
// allocated per tile in the selector, whose idle compositor does not redraw glyphs.
type pickerIconBatch struct {
	studioBuffer
	pixels []uint32
}

func (b *pickerIconBatch) close() {
	b.studioBuffer.clear()
	b.pixels = nil
}
func (b *pickerIconBatch) prepare(dc uintptr) bool {
	if b.dc != 0 {
		return true
	}
	mem, _, _ := pCreateCompatibleDC.Call(dc)
	if mem == 0 {
		return false
	}
	bmi := bitmapInfo{Size: 40, Width: 32, Height: -32, Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	bm, _, _ := pWallpaperDIB.Call(mem, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bm == 0 || ptr == nil {
		if bm != 0 {
			pDeleteObject.Call(bm)
		}
		pDeleteDC.Call(mem)
		return false
	}
	old, _, _ := pSelectObject.Call(mem, bm)
	if old == 0 || old == ^uintptr(0) {
		pDeleteObject.Call(bm)
		pDeleteDC.Call(mem)
		return false
	}
	b.studioBuffer = studioBuffer{mem, bm, old}
	b.pixels = unsafe.Slice((*uint32)(ptr), 32*32)
	return true
}

// Paint the chip in the tile's visual language, independent of the glyph
// bitmap. In particular a selected tile uses its own silhouette, not the
// unselected hover silhouette (the two differ for VS and several themes).
func pickerToolIconShell(p *Canvas, r pickerRect, theme string, hot, selected bool) {
	s := selectedFrames[theme]
	face := mixComic(comicBase, s.accent, 25)
	if hot {
		face = mixComic(comicBase, s.accent, 48)
	}
	shape := func(q pickerRect, col uintptr) {
		if selected {
			// The authored polygon from the selected card is scaled with the
			// icon. Soft themes use a scaled radius rather than a square.
			radius := max(2, q.W/6)
			switch theme {
			case "mochi", "tankobon":
				radius = q.W / 3
			case "sakura", "ending":
				radius = q.W / 4
			}
			selectionSurface(p, q, s.shape, radius, col)
			return
		}
		if hot && q.W >= 20 && q.H >= 19 {
			cardSilhouette(p, q, theme, col)
			return
		}
		p.rounded(q.X, q.Y, q.W, q.H, max(3, q.W/5), col)
	}
	if hot {
		shape(r, mixComic(comicBase, s.accent, 126))
		shape(selectionInset(r, 1), face)
	} else {
		shape(r, face)
	}
}

func drawPickerToolIcon(p *Canvas, b *pickerIconBatch, c state.Config, id string, r pickerRect, theme string, hot bool, fg uintptr) {
	pickerToolIconShell(p, r, theme, hot, c.Widgets[id].Visible && id != "web_add")
	n := min(28, max(16, r.W-6))
	drawToolGlyph(p, b, configuredToolIconID(c, id), r.X+(r.W-n)/2, r.Y+(r.H-n)/2, n, fg)
}

// A glyph is an alpha mask in EVERY surface, including expanded widget
// headers, collapsed tools, and the website editor. No path repaints its
// transparent pixels with a guessed background color.
func drawToolGlyph(p *Canvas, batch *pickerIconBatch, id string, x, y, n int, fg uintptr) {
	name := iconNames[id]
	if name == "" {
		name = "globe"
	}
	mask := loadIconMask(name)
	if mask == nil {
		return
	}
	if batch.prepare(p.HDC) {
		// GDI may batch drawing calls; flush before overwriting shared storage.
		gdiIconFlush.Call()
		writePickerIconPixels(batch.pixels, mask, n, fg)
		if ok, _, _ := pPanelAlphaBlend.Call(p.HDC, signed(x), signed(y), uintptr(n), uintptr(n), batch.dc, 0, 0, uintptr(n), uintptr(n), 0x01ff0000); ok != 0 {
			return
		}
	}
	// Monochrome run fallback for a device that cannot alpha-blend.
	// Paint only covered pixels; never restore a solid rectangular matte.
	paintStudioTrack(p.HDC, pickerRect{x, y, n, n}, fg, func(emit studioTrackSink) {
		top := (n - 16) * (n + 15) / 2
		for yy := 0; yy < n; yy++ {
			for xx := 0; xx < n; {
				if mask.GrayAt(xx, top+yy).Y < 96 {
					xx++
					continue
				}
				start := xx
				for xx < n && mask.GrayAt(xx, top+yy).Y >= 96 {
					xx++
				}
				emit(start, yy, xx-start, 1)
			}
		}
	})
}

var gdiIconFlush = gdi32.NewProc("GdiFlush")

func writePickerIconPixels(dst []uint32, mask *image.Gray, n int, fg uintptr) {
	top := (n - 16) * (n + 15) / 2
	r, g, b := uint32(fg&255), uint32(fg>>8&255), uint32(fg>>16&255)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			a := uint32(mask.GrayAt(x, y+top).Y)
			dst[y*32+x] = a<<24 | ((r*a+127)/255)<<16 | ((g*a+127)/255)<<8 | (b*a+127)/255
		}
	}
}
