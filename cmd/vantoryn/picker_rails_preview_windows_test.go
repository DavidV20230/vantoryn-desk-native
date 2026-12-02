//go:build windows

package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestPickerRailsWindowsThemePaint(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldTheme, oldLocale := studioStyle, uiLanguage()
	defer installStudioPalette(oldTheme)
	defer uiSetLanguage(oldLocale)
	uiSetLanguage("zh-TW")
	const w, h = 1350, 765
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("missing Windows memory DC")
	}
	defer pDeleteDC.Call(dc)
	var ptr unsafe.Pointer
	b := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	bm, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&b)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bm == 0 || ptr == nil {
		t.Fatal("no native bitmap")
	}
	defer pDeleteObject.Call(bm)
	old, _, _ := pSelectObject.Call(dc, bm)
	defer pSelectObject.Call(dc, old)
	p := &Canvas{HDC: dc, W: w, H: h}
	raw := unsafe.Slice((*uint32)(ptr), w*h)
	flush := gdi32.NewProc("GdiFlush")
	skins := make(map[[60 * 60]bool]string)
	out := os.Getenv("VANTORYN_RAIL_GALLERY")
	var sheet *image.RGBA
	const cw, ch = 337, 191
	if out != "" {
		sheet = image.NewRGBA(image.Rect(0, 0, 4*cw, ((len(studioThemes)+3)/4)*ch))
	}
	for i, theme := range studioThemes {
		installStudioPalette(theme.key)
		c := state.Defaults()
		c.ComicTheme, c.ComicBackdrop, c.StudioStill, c.QuickPresetScale = theme.key, "match", true, 150
		a := &Application{store: &state.Store{Config: c}}
		g := a.pickerUI(w, h)
		p.fill(0, 0, w, h, 0)
		drawPickerRail(p, g, false)
		drawPickerRail(p, g, true)
		flush.Call()
		for _, r := range []pickerRect{g.modeRect(0, 0), g.modeRect(3, 0), g.presetRect(3, 0), g.resetRect(0), g.mimiCardRect(), g.languageButtonRect(), g.launchRect()} {
			for yy := r.Y + 2; yy < r.Y+r.H-2; yy++ {
				if yy < g.PanelTop+5 || yy >= g.PanelBottom-6 {
					continue
				}
				for _, xx := range []int{r.X + 2, r.X + r.W - 3} {
					if raw[yy*w+xx]&0xffffff == 0 {
						t.Fatalf("%s: unpainted rail at (%d,%d), control %+v", theme.key, xx, yy, r)
					}
				}
			}
		}
		if theme.key == "prism" {
			for _, x := range []int{g.LeftX + 1, g.RightX + 1} {
				for _, y := range []int{g.PanelTop + 12, g.PanelBottom - 12} {
					if raw[y*w+x]&0xffffff == 0 {
						t.Fatalf("prism rail does not have a straight wall at (%d,%d)", x, y)
					}
				}
			}
		}
		proof := pickerRect{8, 8, 168, 60}
		mark := pickerSelectionBadge(proof, 1.5)
		for _, on := range []bool{false, true} {
			p.fill(proof.X, proof.Y, proof.W, proof.H, 0)
			drawPickerSelection(p, proof, mark, theme.key, on, card)
			flush.Call()
			read := func(x, y int) uint32 { return raw[(mark.Y+y)*w+mark.X+x] & 0xffffff }
			from := dRGB(26, 19, 36)
			if theme.key == "print" {
				from = dRGB(145, 255, 235)
			}
			rgb := uint32(from>>16)&255 | uint32(from)&0xff00 | uint32(from&255)<<16
			tick := selectionTickRect(mark)
			heel := read(tick.X-mark.X+tick.W*7/16, tick.Y-mark.Y+tick.W*11/16)
			if (heel == rgb) != on {
				t.Fatalf("%s check state %t not distinct (heel=%x check=%x)", theme.key, on, heel, rgb)
			}
			if on {
				var mask [60 * 60]bool
				for y := 0; y < mark.H; y++ {
					for x := 0; x < mark.W; x++ {
						mask[y*60+x] = read(x, y) != 0
					}
				}
				if prev, ok := skins[mask]; ok {
					t.Fatalf("%s shares badge silhouette with %s", theme.key, prev)
				}
				skins[mask] = theme.key
			}
		}
		a.paintPicker(p)
		flush.Call()
		if sheet != nil {
			for y := 0; y < ch; y++ {
				for x := 0; x < cw; x++ {
					v := raw[(y*4)*w+x*4]
					sheet.SetRGBA(i%4*cw+x, i/4*ch+y, color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255})
				}
			}
			if theme.key == "prism" {
				img := image.NewRGBA(image.Rect(0, 0, w, h))
				for i, v := range raw {
					img.SetRGBA(i%w, i/w, color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255})
				}
				saveRailPNG(t, filepath.Join(out, "Prism.png"), img)
			}
		}
	}
	if sheet != nil {
		saveRailPNG(t, filepath.Join(out, "AllThemes.png"), sheet)
	}
}

func saveRailPNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestPickerBadgeClickUsesSameSelection(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h := makeWindow("STATIC", "Picker selection QA", 40, 40, 1350, 765, 0, WS_POPUP, 0)
	if h == 0 {
		t.Fatal("could not create native selector test window")
	}
	defer pDestroyWindow.Call(h)
	c := state.Defaults()
	a := &Application{hwnd: h, store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: c}}
	w, hh := getClient(h)
	ids := state.PickerOrder(c)
	for _, th := range studioThemes {
		a.store.Config.ComicTheme = th.key
		g := a.pickerUI(w, hh)
		x, y, cw, ch := g.at(1, 0)
		r := pickerSelectionBadge(pickerRect{x, y, cw, ch}, g.Zoom)
		before := a.store.Snapshot().Widgets[ids[1]].Visible
		a.clickPicker(h, r.X+r.W/2, r.Y+r.H/2, false)
		if a.store.Snapshot().Widgets[ids[1]].Visible == before {
			t.Fatalf("%s: check slot did not toggle", th.key)
		}
		a.clickPicker(h, x+cw/2, y+ch/2, false)
		if a.store.Snapshot().Widgets[ids[1]].Visible != before {
			t.Fatalf("%s: card body did not toggle back", th.key)
		}
	}
}
