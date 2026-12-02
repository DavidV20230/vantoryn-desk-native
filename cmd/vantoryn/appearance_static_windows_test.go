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
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestAppearanceGalleryPreviewsStayStillWhenAppMotionIsOn(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	savedApp, savedGallery, savedTheme := app, gallery, studioStyle
	defer func() { app, gallery = savedApp, savedGallery; installStudioPalette(savedTheme) }()
	c := state.Defaults()
	c.StudioStill = false
	c.ComicTheme, c.ComicBackdrop = "pageflip", "pageflip"
	app = &Application{store: &state.Store{Config: c}}
	installStudioPalette("pageflip")
	const w, h = 756, 570
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("native canvas unavailable")
	}
	defer pDeleteDC.Call(dc)
	info := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	bm, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bm == 0 || ptr == nil {
		t.Fatal("native bitmap unavailable")
	}
	defer pDeleteObject.Call(bm)
	old, _, _ := pSelectObject.Call(dc, bm)
	defer pSelectObject.Call(dc, old)
	pix := unsafe.Slice((*byte)(ptr), w*h*4)
	m := &comicMotion{}
	m.studio.on = true
	p := &Canvas{HDC: dc, W: w, H: h, motion: m, motionClip: pickerRect{0, 0, w, h}}
	flush := gdi32.NewProc("GdiFlush")
	dir := os.Getenv("VANTORYN_GALLERY_PROOF")
	var panel *image.RGBA
	if dir != "" {
		panel = image.NewRGBA(image.Rect(0, 0, 2*w, h))
	}
	for side, background := range []bool{false, true} {
		gallery.bg = background
		gallery.hot = galleryFirst + galleryCurrentTile(c, background)
		gallery.focus = gallery.hot
		gallery.press = gallery.hot
		paint := func() [32]byte {
			p.motionAt = time.Now()
			paintAppearanceGallery(p)
			flush.Call()
			if len(m.studio.lanes) != 0 {
				t.Fatalf("animation lanes leaked into background=%t", background)
			}
			return sha256.Sum256(pix)
		}
		a := paint()
		time.Sleep(540 * time.Millisecond)
		if b := paint(); a != b {
			t.Fatalf("preview changed between animation phases (background tab=%t)", background)
		}
		if panel != nil {
			for i := 0; i < w*h; i++ {
				j := i * 4
				panel.SetRGBA(side*w+i%w, i/w, color.RGBA{pix[j+2], pix[j+1], pix[j], 255})
			}
		}
	}
	if panel != nil {
		saveRailPNG(t, filepath.Join(dir, "靜態主題與背景預覽.png"), panel)
	}
	if app.store.Snapshot().StudioStill {
		t.Fatal("gallery turned off normal application motion")
	}
}
