//go:build windows

package main

import (
	"runtime"
	"strings"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestC124NativeLocalizedLabelFit(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer uiSetLanguage(uiLanguage())
	buf, _ := openFrameAtlas(0, 920, 190)
	if buf.dc == 0 {
		t.Fatal("native GDI surface not available")
	}
	defer buf.clear()

	for _, lang := range []string{"zh-TW", "zh-CN", "en", "ja"} {
		uiSetLanguage(lang)
		label := uiText("圖片透明度")
		size := nativeFittedSize(buf.dc, label, pickerRect{W: 75, H: 18}, 13, 8, false)
		if !nativeLabelFits(buf.dc, label, pickerRect{W: 75, H: 18}, size, false) {
			t.Errorf("%s image opacity %+v exceeds native label slot", lang, nativeLabelExtent(buf.dc, label, size, false))
		}
		for _, viewW := range []int{320, 560, 609, 610, 730, 920} {
			cards := galleryRects(viewW, 460, false)
			for i, theme := range studioThemes {
				if lang != "zh-TW" && lang != "zh-CN" && uiText(theme.label) == theme.label {
					t.Errorf("%s theme %q not translated", lang, theme.label)
				}
				// Test the selected case because it also reserves the badge.
				width := cards[i+galleryFirst].W - 39
				l1, l2 := galleryCaption(buf.dc, uiText(theme.label), width)
				labels := []string{l1}
				if l2 != "" {
					labels = append(labels, l2)
				}
				for _, row := range labels {
					h := 21
					if len(labels) == 2 {
						h = 15
					}
					box := pickerRect{W: width, H: h}
					size := nativeFittedSize(buf.dc, row, box, 15, 9, true)
					if !nativeLabelFits(buf.dc, row, box, size, true) {
						t.Errorf("%s %dpx gallery %q does not fit (%+v) %v", lang, viewW, row, nativeLabelExtent(buf.dc, row, size, true), box)
					}
				}
			}
		}
		if lang == "en" {
			for id, d := range toolDesigns {
				if strings.ContainsFunc(d.subtitle, func(c rune) bool { return c >= '\u4e00' && c <= '\u9fff' }) && uiText(d.subtitle) == d.subtitle {
					t.Errorf("English %s subtitle %q missing", id, d.subtitle)
				}
			}
		}
		for _, wh := range [][2]int{{660, 400}, {900, 510}, {1350, 765}} {
			g := pickerLayout(wh[0], wh[1], 150., len(state.PickerOrder(state.Defaults())))
			s := func(n int) int { return pickerS(g, n) }
			for _, i := range []int{0, 1, 2, 3} {
				if !g.ModeExpanded && i > 0 {
					continue
				}
				_, title, detail := pickerModeContent(g, g.modeRect(i, 0))
				for _, row := range []struct {
					text        string
					box         pickerRect
					size, floor int
					bold        bool
				}{
					{uiText(pickerModes[i].Title), title, s(12), max(8, s(9)), true},
					{pickerModeDetail(i, g.modeRect(i, 0).W), detail, s(10), max(7, s(8)), false},
				} {
					size := nativeFittedSize(buf.dc, row.text, row.box, row.size, row.floor, row.bold)
					if !nativeLabelFits(buf.dc, row.text, row.box, size, row.bold) {
						t.Errorf("%s %dx%d compact mode text overflows: %q at %dpx in %+v (actual %+v)", lang, wh[0], wh[1], row.text, size, row.box, nativeLabelExtent(buf.dc, row.text, size, row.bold))
					}
				}
			}
		}
	}
}
