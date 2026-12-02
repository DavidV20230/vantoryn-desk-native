//go:build windows

package main

import (
	"crypto/sha256"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"
)

func TestThemeSelectionFrameAndMotion(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldTheme := studioStyle
	defer installStudioPalette(oldTheme)
	const w, h = 1120, 68 + ((len(studioThemes)+3)/4)*197
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("missing GDI device")
	}
	defer pDeleteDC.Call(dc)
	var ptr unsafe.Pointer
	b := bitmapInfo{Size: 40, Width: w, Height: int32(-h), Planes: 1, BitCount: 32}
	bm, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&b)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bm == 0 || ptr == nil {
		t.Fatal("missing GDI bitmap")
	}
	defer pDeleteObject.Call(bm)
	old, _, _ := pSelectObject.Call(dc, bm)
	defer pSelectObject.Call(dc, old)
	p := &Canvas{HDC: dc, W: w, H: h}
	raw := unsafe.Slice((*uint32)(ptr), w*h)
	flush := gdi32.NewProc("GdiFlush")
	fxSignatures := map[[32]byte]string{}
	staticSignatures := map[[32]byte]string{}
	for _, s := range [][2]int{{84, 33}, {162, 65}} {
		clear(fxSignatures)
		clear(staticSignatures)
		r := pickerRect{9, 9, s[0], s[1]}
		mask := func(kind string) [32]byte {
			flush.Call()
			a := make([]byte, r.W*r.H)
			for y := r.Y - 2; y < r.Y+r.H+2; y++ {
				for x := r.X - 2; x < r.X+r.W+2; x++ {
					v := raw[y*w+x] & 0xffffff
					outside := !r.contains(x, y)
					if outside && v != 0 {
						t.Fatalf("%s drew outside the hit box at %d,%d: %s", kind, x, y, studioStyle)
					}
					if !outside && v != 0 {
						a[(y-r.Y)*r.W+x-r.X] = 1 + byte((v>>16&255)+(v>>8&255)+(v&255))/32
					}
				}
			}
			return sha256.Sum256(a)
		}
		for _, th := range studioThemes {
			installStudioPalette(th.key)
			p.fill(0, 0, 190, 100, 0)
			drawSelectedFrame(p, r, th.key, card, studioInput{release: -1})
			a := mask("frame")
			if key, exists := staticSignatures[a]; exists {
				t.Fatalf("%s and %s share the same frame", key, th.key)
			}
			staticSignatures[a] = th.key
			p.fill(0, 0, 190, 100, 0)
			drawSelectionGesture(p, r, th.key, card, studioInput{release: .28})
			b := mask("gesture")
			if key, exists := fxSignatures[b]; exists {
				t.Fatalf("%s and %s share the same effect", key, th.key)
			}
			fxSignatures[b] = th.key
			p.fill(0, 0, 190, 100, 0)
			drawSelectionGesture(p, r, th.key, card, studioInput{release: .71})
			if mask("ending gesture") == b {
				t.Fatalf("%s feedback never moves", th.key)
			}
		}
	}
	out := os.Getenv("VANTORYN_FRAME_GALLERY")
	if out == "" {
		return
	}
	p.fill(0, 0, w, h, dRGB(15, 17, 27))
	p.rawText("VANTORYN DESK    /    SELECTION SYSTEMS", 23, 12, w-46, 30, 23, dRGB(237, 234, 250), true, DT_LEFT|DT_SINGLELINE)
	for i, th := range studioThemes {
		installStudioPalette(th.key)
		x, y := 20+(i%4)*275, 55+(i/4)*197
		p.rawText(studioThemeName(th.key), x, y, 258, 26, 15, dRGB(233, 228, 244), true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		for k, phase := range []float64{-.1, .36} {
			r := pickerRect{x, y + 30 + k*76, 253, 66}
			fx := studioInput{release: phase}
			drawSelectedFrame(p, r, th.key, card, fx)
			drawSelectionGesture(p, r, th.key, card, fx)
			drawPickerSelection(p, r, pickerSelectionBadge(r, 1.25), th.key, true, card)
			label := "Selected"
			if k == 1 {
				label = "Click feedback"
			}
			p.rawText(label, r.X+19, r.Y+10, 180, r.H-20, 16, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		}
	}
	flush.Call()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, v := range raw {
		img.SetRGBA(i%w, i/w, color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255})
	}
	saveRailPNG(t, filepath.Join(out, "ThemeFrames.png"), img)
}
