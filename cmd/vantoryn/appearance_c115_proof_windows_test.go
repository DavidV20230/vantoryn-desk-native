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

func TestC115MarketAndThemeNativeProof(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous, previousGallery, style, language := app, gallery, studioStyle, uiLanguage()
	defer func() { app, gallery = previous, previousGallery; installStudioPalette(style); uiSetLanguage(language) }()
	c := state.Defaults()
	c.ComicTheme, c.ComicBackdrop, c.StudioStill, c.QuickPresetScale = "music", "blockcraft", true, 100
	app = &Application{store: &state.Store{Config: c}}
	installStudioPalette("music")
	uiSetLanguage("zh-TW")
	const w, h = 900, 510
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("GDI context")
	}
	defer pDeleteDC.Call(dc)
	info := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	bm, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bm == 0 || ptr == nil {
		t.Fatal("GDI bitmap")
	}
	defer pDeleteObject.Call(bm)
	old, _, _ := pSelectObject.Call(dc, bm)
	defer pSelectObject.Call(dc, old)
	p := &Canvas{HDC: dc, W: w, H: h}
	im := image.NewRGBA(image.Rect(0, 0, 2*w, 2*h))
	for i := 0; i < 4; i++ {
		switch i {
		case 0:
			app.paintPicker(p)
		case 1:
			app.pickerGridHidden = true
			app.paintPicker(p)
		case 2:
			gallery.buttons = true
			gallery.focus, gallery.hot, gallery.press = -1, -1, -1
			gallery.scroll = galleryRevealTile(w, h, false, galleryFirst+galleryCurrentTile(c, false), 0)
			paintAppearanceGallery(p)
		case 3:
			gallery.buttons = false
			gallery.bg = true
			gallery.scroll = galleryRevealTile(w, h, true, galleryFirst+galleryCurrentTile(c, true), 0)
			paintAppearanceGallery(p)
		}
		if studioStyle != "music" {
			t.Fatal("preview changed active theme")
		}
		gdi32.NewProc("GdiFlush").Call()
		for j, v := range unsafe.Slice((*uint32)(ptr), w*h) {
			im.SetRGBA(i%2*w+j%w, i/2*h+j/w, color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255})
		}
	}
	if dir := os.Getenv("VANTORYN_C115_PROOF"); dir != "" {
		saveRailPNG(t, filepath.Join(dir, "Vantoryn-C115-UI.png"), im)
	}
}
