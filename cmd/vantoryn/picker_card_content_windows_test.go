//go:build windows

package main

import (
	"runtime"
	"strings"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestPickerCardDescriptionsFitAllLocalesAndZooms(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	prev := uiLanguage()
	defer uiSetLanguage(prev)
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("missing native GDI measurement context")
	}
	defer pDeleteDC.Call(dc)
	cfg := state.Defaults()
	ids := state.PickerOrder(cfg)
	sizes := []struct {
		w, h int
		zoom float64
	}{
		{640, 365, 100}, {660, 400, 200}, {768, 430, 150}, {800, 590, 125}, {900, 510, 100},
		{960, 530, 100}, {1024, 576, 200}, {1200, 662, 125}, {1440, 795, 150}, {1920, 1060, 200},
	}
	for _, lang := range []string{"zh-TW", "zh-CN", "en", "ja"} {
		uiSetLanguage(lang)
		for _, sz := range sizes {
			for _, count := range []int{len(ids), 50} {
				g := pickerLayout(sz.w, sz.h, sz.zoom, count)
				s := func(v int) int { return pickerS(g, v) }
				x, y, w, h := g.at(0, 0)
				r := pickerRect{x, y, w, h}
				c := pickerCardContent(g, r)
				if c.title.Y < c.icon.Y+c.icon.H || c.title.Y < c.badge.Y+c.badge.H || c.detail.Y < c.title.Y+c.title.H || c.detail.Y+c.detail.H > r.Y+r.H || c.detail.X+c.detail.W > r.X+r.W {
					t.Errorf("%s %+v %d: overlapping card cells %+v in %+v", lang, sz, count, c, r)
				}
				for _, id := range ids {
					title := pickerCardTitle(cfg, id)
					desc := pickerCardDescription(cfg, id)
					a := pickerCardLabel(dc, title, c.title, max(10, s(13)), max(8, s(9)), true)
					b := pickerCardLabel(dc, desc, c.detail, max(9, s(11)), max(8, s(9)), false)
					if a.size == 0 || b.size == 0 || b.flags&DT_END_ELLIPSIS != 0 || strings.ContainsAny(desc, "…") {
						t.Errorf("%s %+v %d %s %dx%d %q %+v, %q %+v", lang, sz, count, id, w, h, title, a, desc, b)
					}
				}
			}
		}
	}
}

func TestPickerMainPaintEmitsNoteAndFocusDescriptions(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	prev, oldTheme, oldApp := uiLanguage(), studioStyle, app
	defer func() { uiSetLanguage(prev); installStudioPalette(oldTheme); app = oldApp }()
	uiSetLanguage("zh-TW")
	cfg := state.Defaults()
	cfg.QuickPresetScale = 100
	cfg.StudioStill = true
	cfg.ComicTheme = "prism"
	installStudioPalette(cfg.ComicTheme)
	a := &Application{store: &state.Store{Config: cfg}, handles: map[string]uintptr{}}
	app = a
	const w, h = 960, 530
	f, pix := openFrameAtlas(0, w, h)
	if pix == nil {
		t.Fatal("no native frame buffer")
	}
	defer f.clear()
	p := &Canvas{HDC: f.dc, W: w, H: h}
	g := a.pickerUI(w, h)
	ids := state.PickerOrder(cfg)
	for _, id := range []string{"note", "focus"} {
		idx := -1
		for i, v := range ids {
			if v == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			t.Fatal(id)
		}
		_, y, _, _ := g.at(idx, 0)
		a.pickerScroll = g.scroll(0, y-g.GridTop)
		x, y, cw, ch := g.at(idx, a.pickerScroll)
		box := pickerCardContent(g, pickerRect{x, y, cw, ch}).detail
		if box.Y+box.H > g.GridBottom {
			t.Fatalf("description offscreen for %s", id)
		}
		a.paintPicker(p)
		gdi32.NewProc("GdiFlush").Call()
		// The actual picker paints in subdued text. Compare the same box
		// after erasing scratch pixels and drawing with the production font.
		// Exact foreground matches prove real text reached the title/label path.
		want := uint32((muted&255)<<16 | muted&65280 | (muted>>16)&255)
		n := 0
		for yy := box.Y; yy < box.Y+box.H; yy++ {
			for xx := box.X; xx < box.X+box.W; xx++ {
				if pix[yy*w+xx]&0xffffff == want {
					n++
				}
			}
		}
		if n < 2 {
			t.Errorf("%s not visibly painted: %d text-colored pixels in %+v", id, n, box)
		}
	}
}
