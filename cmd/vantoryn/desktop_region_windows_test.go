//go:build windows

package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/news"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"runtime"
	"testing"
)

func TestC127FirstRunRegionAndLanguageIndependent(t *testing.T) {
	for _, v := range []struct {
		r                   string
		id                  uint16
		lang, city, edition string
	}{
		{"TW", 0x0404, "zh-TW", "台北", ""}, {"HK", 0x0c04, "zh-TW", "Hong Kong", ""},
		{"JP", 0x0411, "ja", "Tokyo", "JP"}, {"JP", 0x0409, "en", "Tokyo", "JP"},
		{"US", 0x0409, "en", "New York", "US"}, {"CN", 0x0804, "zh-CN", "Beijing", "CN"},
		{"GB", 0x0809, "en", "London", "GB"}, {"FR", 0x040c, "en", "Paris", "FR"},
		{"DE", 0x0407, "en", "", "DE"}, {"CA", 0x1009, "en", "", "CA"}, {"BR", 0x0416, "en", "", ""},
		{"IN", 0x0439, "en", "", ""}, {"KR", 0x0412, "en", "Seoul", "KR"}, {"AU", 0x0c09, "en", "Sydney", "AU"},
		{"AR", 0x2c0a, "en", "", ""}, {"SA", 0x0401, "en", "", ""}, {"", 0x0409, "en", "", ""},
	} {
		c := state.Defaults()
		applyFirstRunRegion(&c, v.r, v.id)
		c.Normalize()
		if c.Language != v.lang || c.WeatherQuery != v.city || c.NewsRegion != v.edition {
			t.Fatalf("%+v => %s/%s/%s", v, c.Language, c.WeatherQuery, c.NewsRegion)
		}
		if v.r == "JP" && c.SelectedStockSymbol != "7203:TSE" {
			t.Fatal("JP starter quote wrong")
		}
	}
	t.Logf("actual Windows geographic setting is %q", readDesktopRegion())
}
func TestC127NewsRegionsReachableAndFit(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old := uiLanguage()
	defer uiSetLanguage(old)
	d, _ := openFrameAtlas(0, 400, 200)
	if d.dc == 0 {
		t.Fatal("no native layout surface")
	}
	defer d.clear()
	if len(newsExtraRegionCodes)+len(newsRegionCodes)-2 != 10 {
		t.Fatal("news edition total")
	}
	for _, cc := range newsExtraRegionCodes {
		if !news.SupportsRegion(cc) {
			t.Fatal(cc)
		}
	}
	for _, lang := range []string{"zh-TW", "zh-CN", "en", "ja"} {
		uiSetLanguage(lang)
		for i, code := range newsRegionCodes {
			r := newsRegionRect(306, i)
			s := uiText(newsRegionName(code))
			if r.W < 30 || !nativeLabelFits(d.dc, s, pickerRect{W: r.W - 9, H: r.H - 4}, 10, false) {
				t.Fatalf("%s %q does not fit in %+v", lang, s, r)
			}
		}
	}
}
