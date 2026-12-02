//go:build windows

package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode"
)

func TestC126AuditEveryBuiltinPaintAndNativeIcon(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old, oldLang, oldTheme := app, uiLanguage(), studioStyle
	defer func() { app = old; uiSetLanguage(oldLang); installStudioPalette(oldTheme) }()
	for _, id := range state.WidgetOrder {
		if id == "market" || id == "web_add" {
			continue
		}
		t.Run(id, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			c := state.Defaults()
			v := c.Widgets[id]
			v.Compact = false
			v.AutoEdgeCollapse = true
			c.Widgets[id] = v
			a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "testing.json"), Config: c}, handles: map[string]uintptr{}, windows: map[uintptr]string{}, edge: map[string]*edgeState{}, scrollOffsets: map[string]int{}, calendarYear: 2026, calendarMonth: 11, calendarSelectedDay: 28, focusSeconds: 300, focusPeriodSeconds: 300}
			app = a
			dw, dh := widgetMinSize(id, false)
			w0, h0 := state.WidgetDefaultSize[id][0], state.WidgetDefaultSize[id][1]
			for langIdx, lang := range []string{"zh-TW", "zh-CN", "en", "ja"} {
				uiSetLanguage(lang)
				installStudioPalette([]string{"rain", "arcade", "music", "prism"}[langIdx])
				title := uiText(state.WidgetTitle(c, id))
				if lang == "en" && strings.ContainsFunc(title, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
					t.Fatal(title)
				}
				for _, sz := range [][2]int{{int(dw), int(dh)}, {w0, h0}} {
					w, h := sz[0], sz[1]
					if w < 80 || h < 80 {
						t.Fatalf("bad size %v", sz)
					}
					b, pix := openFrameAtlas(0, w, h)
					if pix == nil {
						t.Fatal("GDI unavailable")
					}
					for i := range pix {
						pix[i] = 0x00010102
					}
					p := &Canvas{HDC: b.dc, W: w, H: h}
					a.paintWidgetWithScroll(p, id)
					gdi32.NewProc("GdiFlush").Call()
					changed := 0
					for _, v := range pix {
						if v&0xffffff != 0x010102 {
							changed++
						}
					}
					if changed < w*h*9/10 {
						t.Errorf("%s at %v left blank frame: %d/%d", lang, sz, changed, w*h)
					}
					b.clear()
				}
			}
			w, h := max(int(dw), w0), max(int(dh), h0)
			wh := makeWindow("STATIC", "Native icon audit", 260, 200, w, h, 0, WS_POPUP, 0)
			if wh == 0 {
				t.Fatal("HWND unavailable")
			}
			defer pDestroyWindow.Call(wh)
			a.handles[id], a.windows[wh] = wh, id
			if id == "gaming" { // gaming uses a distinct compact strip; covered by visibility suite.
				return
			}
			hw := w
			if a.widgetDocumentHeight(id, w, h) > h && a.widgetDocumentHeight(id, max(80, w-widgetScrollbarGutter), h) > h {
				hw = max(80, w-widgetScrollbarGutter)
			}
			windowProc(wh, WM_LBUTTONUP, 0, mouseDragParam(int32(hw-69), 28))
			if cw, ch := getClient(wh); cw != edgeTabW || ch != edgeTabH {
				t.Fatalf("collapse %d x %d, wanted %d x %d", cw, ch, edgeTabW, edgeTabH)
			}
			windowProc(wh, WM_LBUTTONUP, 0, mouseDragParam(19, 19))
			if cw, ch := getClient(wh); cw != w || ch != h {
				t.Fatalf("restore %d x %d, wanted %d x %d", cw, ch, w, h)
			}
		})
	}
}

func TestC126HeaderAndMimiHelpInAllLanguages(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old := uiLanguage()
	defer uiSetLanguage(old)
	b, _ := openFrameAtlas(0, 220, 100)
	if b.dc == 0 {
		t.Fatal("GDI unavailable")
	}
	defer b.clear()
	for _, lng := range []string{"zh-TW", "zh-CN", "en", "ja"} {
		uiSetLanguage(lng)
		help := mimiMouseControls()
		if len(strings.Split(help, "\n")) != 2 || (lng == "en" && strings.ContainsFunc(help, func(r rune) bool { return unicode.Is(unicode.Han, r) })) {
			t.Fatalf("%s incorrectly localized", lng)
		}
		for _, zoom := range []int{75, 100, 125, 150} {
			scale := func(n int) int { return (n*zoom + 50) / 100 }
			for i := 1; i <= 20; i++ {
				r := pickerRect{W: scale(100), H: scale(13)}
				label := sceneMastheadNumber(i)
				pt := nativeFittedSize(b.dc, label, r, max(8, scale(9)), 8, false)
				if !nativeLabelFits(b.dc, label, r, pt, false) {
					t.Fatalf("%s @ %d: label %q still clips in %+v", lng, zoom, label, r)
				}
			}
		}
	}
}
func TestC126FailedMoveCannotAdvancePosition(t *testing.T) {
	p := mimiDesktopPet{pos: POINT{10, 10}, presentedPos: POINT{10, 10}}
	p.move(POINT{150, 155})
	if p.pos != (POINT{10, 10}) || p.presentedPos != p.pos {
		t.Fatal("failed Win32 move advanced desktop state")
	}
}
