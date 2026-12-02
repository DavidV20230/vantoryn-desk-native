//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestC116ThemeDemoClickDoesNotApply(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	savedApp, savedGallery, savedTheme := app, gallery, studioStyle
	defer func() { app, gallery = savedApp, savedGallery; installStudioPalette(savedTheme) }()
	if galleryCallback == 0 {
		cb := syscall.NewCallback(appearanceProc)
		if err := winClass(appearanceClass, cb); err != nil {
			t.Fatal(err)
		}
		galleryCallback = cb
	}
	c := state.Defaults()
	c.ComicTheme, c.ComicBackdrop = "ink", "blockcraft"
	app = &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "settings.json"), Config: c}}
	send := user32.NewProc("SendMessageW")
	for _, buttons := range []bool{true, false} {
		c.ComicTheme, c.ComicBackdrop = "ink", "blockcraft"
		app.store.Config = c
		hwnd := makeWindow(appearanceClass, "Theme QA", 10, 10, 920, 718, WS_EX_TOOLWINDOW, WS_POPUP, 0)
		if hwnd == 0 {
			t.Fatal("could not create hidden gallery")
		}
		defer pDestroyWindow.Call(hwnd)
		gallery.h, gallery.buttons, gallery.bg, gallery.personal = hwnd, buttons, false, false
		gallery.focus, gallery.hot, gallery.press = -1, -1, -1
		w, h := getClient(hwnd)
		i := galleryFirst
		for k, v := range studioThemes {
			if v.key == "music" {
				i += k
				break
			}
		}
		gallery.scroll = galleryRevealTile(w, h, false, i, 0)
		r := galleryRectsAt(w, h, false, gallery.scroll)[i]
		click := func(x, y int) {
			l := uintptr(uint16(x)) | uintptr(uint16(y))<<16
			send.Call(hwnd, WM_LBUTTONDOWN, 1, l)
			send.Call(hwnd, WM_LBUTTONUP, 0, l)
		}
		click(r.X+r.W/2, r.Y+r.H/3)
		if s := app.store.Snapshot(); s.ComicTheme != "ink" || s.ComicBackdrop != "blockcraft" || gallery.demoTile != i {
			t.Fatalf("preview click changed appearance or did not start demo: %q %q demo %d", s.ComicTheme, s.ComicBackdrop, gallery.demoTile)
		}
		a := galleryApplyRect(r)
		click(a.X+a.W/2, a.Y+a.H/2)
		want := "match"
		if buttons {
			want = "blockcraft"
		}
		if s := app.store.Snapshot(); s.ComicTheme != "music" || s.ComicBackdrop != want {
			t.Fatalf("explicit button did not apply intended axes: %q %q; want music %q", s.ComicTheme, s.ComicBackdrop, want)
		}
		pDestroyWindow.Call(hwnd)
	}
}
