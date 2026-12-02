//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestLargeGalleryLayoutAtSmallAndLargeWindows(t *testing.T) {
	for _, dims := range [][2]int{{320, 290}, {560, 410}, {768, 544}, {920, 718}} {
		w, h := dims[0], dims[1]
		for _, bg := range []bool{false, true} {
			view := galleryViewport(w, h)
			atTop := galleryRects(w, h, bg)
			first, last := galleryFirst, galleryFirst+galleryTileCount(bg)-1
			end := galleryScrollMax(w, h, bg)
			r := galleryRectsAt(w, h, bg, end)[last]
			if end <= 0 || atTop[first].W < 250 || atTop[first].H < 130 || r.Y < view.Y || r.Y+r.H != view.Y+view.H {
				t.Fatalf("%dx%d bg=%t: first=%+v end=%+v viewport=%+v offset=%d", w, h, bg, atTop[first], r, view, end)
			}
			if i := galleryHit(w, h, bg, end, r.X+r.W/2, r.Y+r.H/2); i != last {
				t.Fatalf("last hit = %d, want %d", i, last)
			}
			if i := galleryHit(w, h, bg, end, r.X+r.W/2, view.Y-1); i >= first && i <= last {
				t.Fatalf("offscreen tile consumed header: %d", i)
			}
			if i := galleryHit(w, h, bg, 0, r.X+r.W/2, view.Y+view.H); i >= first && i <= last {
				t.Fatalf("offscreen tile consumed footer: %d", i)
			}
			track, thumb := galleryScrollBar(w, h, bg, end)
			if thumb.Y+thumb.H != track.Y+track.H {
				t.Fatal("thumb did not reach bottom")
			}
			for i := first; i <= last; i++ {
				scroll := galleryRevealTile(w, h, bg, i, 0)
				cell := galleryRectsAt(w, h, bg, scroll)[i]
				if cell.Y < view.Y || cell.Y+cell.H > view.Y+view.H || cell.H != atTop[first].H {
					t.Fatalf("tile %d not fully revealable: %+v", i, cell)
				}
			}
		}
	}
}

func TestAppearanceNativeScrollAndApplyLastTile(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldApp, oldGallery, oldTheme, oldLanguage := app, gallery, studioStyle, uiLanguage()
	defer func() { app, gallery = oldApp, oldGallery; installStudioPalette(oldTheme); uiSetLanguage(oldLanguage) }()
	if galleryCallback == 0 {
		cb := syscall.NewCallback(appearanceProc)
		if err := winClass(appearanceClass, cb); err != nil {
			t.Fatal(err)
		}
		galleryCallback = cb
	}
	cfg := state.Defaults()
	app = &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "appearance.json"), Config: cfg}}
	send := user32.NewProc("SendMessageW")
	for _, bg := range []bool{false, true} {
		gallery.bg = bg
		gallery.scroll, gallery.wheel = 0, 0
		gallery.hot, gallery.press, gallery.focus = -1, -1, -1
		hwnd := makeWindow(appearanceClass, "Appearance QA", 10, 10, 920, 718, WS_EX_TOOLWINDOW, WS_POPUP, 0)
		if hwnd == 0 {
			t.Fatal("could not create hidden native gallery")
		}
		gallery.h = hwnd
		defer pDestroyWindow.Call(hwnd)
		w, h := getClient(hwnd)
		send.Call(hwnd, WM_MOUSEWHEEL, uintptr(0xff88)<<16, 0)
		if gallery.scroll != 102 {
			t.Fatalf("wheel offset = %d", gallery.scroll)
		}
		track, thumb := galleryScrollBar(w, h, bg, gallery.scroll)
		at := func(x, y int) uintptr { return uintptr(uint16(x)) | uintptr(uint16(y))<<16 }
		send.Call(hwnd, WM_LBUTTONDOWN, 1, at(thumb.X+2, thumb.Y+3))
		if !gallery.scrolling {
			t.Fatal("scrollbar thumb did not grab")
		}
		send.Call(hwnd, WM_MOUSEMOVE, 1, at(thumb.X+2, track.Y+track.H))
		send.Call(hwnd, WM_LBUTTONUP, 0, at(thumb.X+2, track.Y+track.H))
		if gallery.scroll != galleryScrollMax(w, h, bg) || gallery.scrolling {
			t.Fatal("scrollbar did not reach bottom or release")
		}
		send.Call(hwnd, WM_KEYDOWN, 36, 0) // Home
		if gallery.scroll != 0 {
			t.Fatal("Home did not reveal the first tile")
		}
		send.Call(hwnd, WM_KEYDOWN, 35, 0) // End
		i := galleryFirst + galleryTileCount(bg) - 1
		if gallery.focus != i || gallery.scroll != galleryScrollMax(w, h, bg) {
			t.Fatal("End did not reveal the last tile")
		}
		r := galleryRectsAt(w, h, bg, gallery.scroll)[i]
		if !bg {
			r = galleryApplyRect(r)
		}
		point := at(r.X+r.W/2, r.Y+r.H/2)
		send.Call(hwnd, WM_LBUTTONDOWN, 1, point)
		send.Call(hwnd, WM_LBUTTONUP, 0, point)
		if gallery.h != 0 {
			t.Fatal("selecting tile should close the native gallery")
		}
		saved, err := state.ReadJSON(app.store.Path)
		if err != nil {
			t.Fatal(err)
		}
		if bg {
			if saved.ComicBackdrop != studioBackdrops[len(studioBackdrops)-1].key {
				t.Fatalf("selected wrong background %q", saved.ComicBackdrop)
			}
		} else if saved.ComicTheme != studioThemes[len(studioThemes)-1].key || saved.ComicBackdrop != "match" {
			t.Fatalf("selected wrong theme/backdrop %q/%q", saved.ComicTheme, saved.ComicBackdrop)
		}
	}
}
