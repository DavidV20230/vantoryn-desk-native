//go:build windows

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"unicode/utf16"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func personalFixture(t *testing.T, root, name string, colour color.RGBA) (string, []byte) {
	t.Helper()
	m := image.NewRGBA(image.Rect(0, 0, 80, 49))
	for y := 0; y < 49; y++ {
		for x := 0; x < 80; x++ {
			m.SetRGBA(x, y, colour)
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, m); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, name)
	if err := os.WriteFile(outside, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return outside, data.Bytes()
}

func TestPersonalImagePickerParsesWindowsMultiSelect(t *testing.T) {
	dir := `C:\Pictures\壁紙`
	got := nativeImagePickerPaths(utf16.Encode([]rune(dir + "\x00One day.png\x00圖二.jpg\x00..\\private.png\x00\x00")))
	if len(got) != 2 || got[0] != filepath.Join(dir, "One day.png") || got[1] != filepath.Join(dir, "圖二.jpg") {
		t.Fatalf("multi result %+v", got)
	}
	only := filepath.Join(dir, "One day.png")
	got = nativeImagePickerPaths(utf16.Encode([]rune(only + "\x00\x00")))
	if len(got) != 1 || got[0] != only {
		t.Fatalf("single result %+v", got)
	}
}

func TestPersonalGalleryNativeSelectAndConfirmRemoval(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldApp, oldGallery, oldTheme, oldLocale := app, gallery, studioStyle, uiLanguage()
	defer func() { app, gallery = oldApp, oldGallery; installStudioPalette(oldTheme); uiSetLanguage(oldLocale) }()
	dir := t.TempDir()
	red, redBytes := personalFixture(t, dir, "Red sky.png", color.RGBA{200, 12, 63, 255})
	green, greenBytes := personalFixture(t, dir, "Green room.png", color.RGBA{5, 172, 78, 255})
	duplicate, _ := personalFixture(t, dir, "Red copy.png", color.RGBA{200, 12, 63, 255})
	broken := filepath.Join(dir, "broken.png")
	if err := os.WriteFile(broken, []byte("not PNG"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := state.Defaults()
	app = &Application{store: &state.Store{Path: filepath.Join(dir, "settings", "profile.json"), Config: cfg}}
	if n, skip, err := app.importPersonalBackgrounds([]string{red, green, duplicate, broken}); err != nil || n != 2 || skip != 2 {
		t.Fatalf("batch accepted=%d skipped=%d err=%v", n, skip, err)
	}
	if files, e := filepath.Glob(filepath.Join(app.personalBackgroundDirectory(), "background-*")); e != nil || len(files) != 2 {
		t.Fatalf("invalid selection wrote managed files %v %v", files, e)
	}
	c, err := state.ReadJSON(app.store.Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.PersonalBackgrounds) != 2 || c.ComicBackdrop != "" || c.PersonalBackgroundIndex(c.BackgroundPath) != 0 {
		t.Fatalf("unexpected initial custom library %+v", c.PersonalBackgrounds)
	}
	redManaged, greenManaged := c.PersonalBackgrounds[0].Path, c.PersonalBackgrounds[1].Path
	for _, p := range []string{redManaged, greenManaged} {
		if filepath.Dir(p) == dir {
			t.Fatal("managed image still points to original")
		}
		if _, e := os.Stat(managedPersonalPreview(app.personalBackgroundDirectory(), p)); e != nil {
			t.Fatal(e)
		}
	}
	if galleryCallback == 0 {
		cb := syscall.NewCallback(appearanceProc)
		if e := winClass(appearanceClass, cb); e != nil {
			t.Fatal(e)
		}
		galleryCallback = cb
	}
	hwnd := makeWindow(appearanceClass, "Custom background QA", 21, 21, 920, 718, WS_EX_TOOLWINDOW, WS_POPUP, 0)
	if hwnd == 0 {
		t.Fatal("could not create hidden gallery")
	}
	defer pDestroyWindow.Call(hwnd)
	gallery.h = hwnd
	gallery.personal = false
	gallery.bg = false
	w, h := getClient(hwnd)
	send := user32.NewProc("SendMessageW")
	click := func(r pickerRect) {
		point := uintptr(uint16(r.X+r.W/2)) | uintptr(uint16(r.Y+r.H/2))<<16
		send.Call(hwnd, WM_LBUTTONDOWN, 1, point)
		send.Call(hwnd, WM_LBUTTONUP, 0, point)
	}
	click(galleryRects(w, h, false)[4])
	if !gallery.personal || len(gallery.items) != 2 {
		t.Fatal("My Images tab did not open")
	}
	at := func(i int) pickerRect {
		return galleryRectsAt(w, h, true, gallery.scroll, galleryPersonalCount()...)[i]
	}
	click(at(galleryFirst + 1))
	if c = app.store.Snapshot(); c.BackgroundPath != greenManaged || c.ComicBackdrop != "" {
		t.Fatal("clicked image did not become active")
	}
	click(galleryPersonalRemoveRect(at(galleryFirst)))
	if gallery.removeArmed != redManaged || len(gallery.items) != 2 {
		t.Fatal("first Remove should arm confirmation without removing")
	}
	click(galleryPersonalRemoveRect(at(galleryFirst)))
	if c = app.store.Snapshot(); len(c.PersonalBackgrounds) != 1 || c.BackgroundPath != greenManaged || c.ComicBackdrop != "" {
		t.Fatal("removing inactive image displaced active image")
	}
	click(galleryPersonalRemoveRect(at(galleryFirst)))
	click(galleryPersonalRemoveRect(at(galleryFirst)))
	if c, err = state.ReadJSON(app.store.Path); err != nil || len(c.PersonalBackgrounds) != 0 || c.BackgroundPath != "none" || c.ComicBackdrop != "match" {
		t.Fatalf("expected theme fallback after active deletion; error %v, mode %q", err, c.ComicBackdrop)
	}
	for _, v := range []struct {
		filename string
		want     []byte
	}{{red, redBytes}, {green, greenBytes}, {redManaged, redBytes}, {greenManaged, greenBytes}} {
		b, e := os.ReadFile(v.filename)
		if e != nil || !bytes.Equal(b, v.want) {
			t.Fatalf("unexpected original or managed image mutation: %s %v", v.filename, e)
		}
	}
}

func TestPersonalLibraryLegacyImageMigratesWithoutOriginalDependence(t *testing.T) {
	dir := t.TempDir()
	original, _ := personalFixture(t, dir, "Old background.png", color.RGBA{3, 84, 161, 255})
	c := state.Defaults()
	c.BackgroundPath = original
	c.ComicBackdrop = ""
	s := &state.Store{Path: filepath.Join(dir, "settings", "config.json"), Config: c}
	if err := repairBackgroundAssets(s); err != nil {
		t.Fatal(err)
	}
	saved, err := state.ReadJSON(s.Path)
	if err != nil || len(saved.PersonalBackgrounds) != 1 || saved.PersonalBackgrounds[0].Name != "Old background.png" || saved.BackgroundPath == original || saved.PersonalBackgrounds[0].Path != saved.BackgroundPath || saved.ComicBackdrop != "" {
		t.Fatalf("legacy custom image not safely migrated: %+v %q %v", saved.PersonalBackgrounds, saved.BackgroundPath, err)
	}
	if err := os.Rename(original, original+".moved"); err != nil {
		t.Fatal(err)
	}
	if _, ok := getWallpaper(saved.BackgroundPath); !ok {
		t.Fatal("migrated image did not load after its original moved")
	}
}
