//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestDetailedWidgetResizeKeepsPanelAndTopDropKeepsIcon(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous, previousTheme := app, studioStyle
	defer func() { app = previous; installStudioPalette(previousTheme) }()
	const class = "VantorynDetailResizeC119"
	if err := winClass(class, syscall.NewCallback(windowProc)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id          string
		w, h, small int
	}{{"dock", 238, 184, 166}, {"note", 320, 204, 175}, {"stocks", 680, 520, 500}, {"crypto", 440, 580, 550}, {"weather", 420, 720, 690}, {"system", 446, 365, 339}, {"gaming", 430, 500, 470}, {"report", 480, 440, 419}} {
		t.Run(tc.id, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			c := state.Defaults()
			cfg := c.Widgets[tc.id]
			cfg.AutoEdgeCollapse = true
			cfg.Compact = false
			c.Widgets[tc.id] = cfg
			a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: c}, handles: map[string]uintptr{}, windows: map[uintptr]string{}, edge: map[string]*edgeState{}, scrollOffsets: map[string]int{}}
			app = a
			hwnd := makeWindow(class, "Vantoryn widget resize QA", 250, 150, tc.w, tc.h, 0, WS_POPUP, 0)
			if hwnd == 0 {
				t.Fatal("no HWND")
			}
			a.handles[tc.id] = hwnd
			a.windows[hwnd] = tc.id
			defer func() { delete(a.handles, tc.id); delete(a.windows, hwnd); pDestroyWindow.Call(hwnd) }()
			windowProc(hwnd, WM_ENTERSIZEMOVE, 0, 0)
			pMoveWindow.Call(hwnd, 250, 150, uintptr(tc.w), uintptr(tc.small), 0)
			windowProc(hwnd, WM_EXITSIZEMOVE, 0, 0)
			if w, h := getClient(hwnd); w != tc.w || h != tc.small {
				t.Fatalf("resize changed to %dx%d", w, h)
			}
			if a.edge[tc.id] != nil {
				t.Fatal("border resize collapsed the detail panel")
			}
			r, wa := getRect(hwnd), workArea(hwnd)
			const x, y = 55, 24
			windowProc(hwnd, wmTitleLeftDown, HTCAPTION, mouseDragParam(r.Left+x, r.Top+y))
			if a.titleDrag.hwnd != hwnd {
				t.Fatal("title drag not captured")
			}
			a.moveTitleDrag(hwnd, POINT{X: r.Left + x, Y: wa.Top + y + 3})
			windowProc(hwnd, WM_LBUTTONUP, 0, mouseDragParam(x, y))
			if side, collapsed := a.dockStatus(tc.id); side != "top" || !collapsed {
				t.Fatalf("top drop = %q/%v", side, collapsed)
			}
			icon := getRect(hwnd)
			if icon.Top < wa.Top || icon.Bottom > wa.Bottom || icon.Right-icon.Left != edgeTabW || icon.Bottom-icon.Top != edgeTabH {
				t.Fatalf("icon not visible inside monitor: %+v", icon)
			}
			if windowProc(hwnd, WM_NCHITTEST, 0, mouseDragParam(icon.Left+19, icon.Top+19)) != HTCLIENT {
				t.Fatal("icon center not clickable")
			}
			windowProc(hwnd, WM_LBUTTONUP, 0, mouseDragParam(19, 19))
			if w, h := getClient(hwnd); w != tc.w || h != tc.small {
				t.Fatalf("restored %dx%d, want %dx%d", w, h, tc.w, tc.small)
			}
		})
	}
}

func TestWidgetWallpaperFollowsViewportAndMatchedThemeRemainsVisible(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previousTheme := studioStyle
	installStudioPalette("rain")
	defer installStudioPalette(previousTheme)
	const w, h = 340, 230
	var b studioBuffer
	screen, _, _ := pGetDC.Call(0)
	if screen == 0 {
		t.Fatal("screen compatible DC")
	}
	defer pReleaseDC.Call(0, screen)
	if !b.open(screen, w, 440) {
		t.Fatal("test DC")
	}
	defer b.clear()
	getPixel := gdi32.NewProc("GetPixel")
	sample := func(x, y int) uintptr { v, _, _ := getPixel.Call(b.dc, uintptr(x), uintptr(y)); return v }
	c := state.Defaults()
	c.ComicTheme = "rain"
	a := &Application{store: &state.Store{Config: c}, edge: map[string]*edgeState{}, scrollOffsets: map[string]int{}}
	capture := func(mode string) []uintptr {
		a.store.Mutate(func(c *state.Config) { c.ComicBackdrop = mode })
		p := &Canvas{HDC: b.dc, W: w, H: h}
		a.paintWidgetWithScroll(p, "dock")
		var r []uintptr
		for y := 65; y < 146; y += 4 {
			for x := 25; x < w-25; x += 4 {
				r = append(r, sample(x, y))
			}
		}
		return r
	}
	plain, matched, explicit := capture("plain"), capture("match"), capture("rain")
	distinct := 0
	for i, v := range matched {
		if v != explicit[i] {
			t.Fatalf("matched artwork differs from same explicit scene at %d", i)
		}
		if v != plain[i] {
			distinct++
		}
	}
	if distinct < 80 {
		t.Fatalf("artwork not visible in panel (%d changed pixels)", distinct)
	}
	// Inspect the actual weather compact hero, not just the wallpaper layer:
	// its opaque face used to hide every artwork pixel in the middle.
	compactHero := func(mode string) []uintptr {
		a.store.Mutate(func(c *state.Config) { c.ComicBackdrop = mode })
		a.paintWidgetWithScroll(&Canvas{HDC: b.dc, W: w, H: h}, "weather")
		var pixels []uintptr
		for y := 76; y < 123; y += 3 {
			for x := 75; x < 264; x += 4 {
				pixels = append(pixels, sample(x, y))
			}
		}
		return pixels
	}
	compactPlain, compactScene := compactHero("plain"), compactHero("rain")
	kept := 0
	for i, px := range compactScene {
		if px != compactPlain[i] {
			kept++
		}
	}
	if kept < 80 {
		t.Fatalf("small panel still covers the selected artwork (%d visible samples)", kept)
	}
	if _, ok := getWallpaper("builtin"); ok {
		t.Fatal("legacy bundled photo must stay removed")
	}
	for _, wall := range []struct{ pattern, path string }{{"rain", "none"}, {"orbit", "none"}} {
		render := func(scroll int) []uintptr {
			p := &Canvas{HDC: b.dc, W: w, H: 400, motionClip: pickerRect{0, 0, w, h}, motionHeader: 119, motionOffset: scroll}
			p.fill(0, 0, w, 400, backdrop)
			paintWidgetWallpaper(p, wall.pattern, wall.path, 255, true)
			var out []uintptr
			for y := 65; y < h-2; y += 7 {
				sourceY := y
				if y >= 119 {
					sourceY += scroll
				}
				for x := 25; x < w-25; x += 13 {
					out = append(out, sample(x, sourceY))
				}
			}
			return out
		}
		a, b := render(0), render(58)
		changed := 0
		for i, v := range a {
			if v != b[i] {
				t.Fatalf("%s/%s artwork moved on scroll at sample %d: %x vs %x", wall.pattern, wall.path, i, v, b[i])
			}
			if v != backdrop {
				changed++
			}
		}
		if changed < 50 {
			t.Fatalf("%s/%s wallpaper invisible", wall.pattern, wall.path)
		}
	}
}
