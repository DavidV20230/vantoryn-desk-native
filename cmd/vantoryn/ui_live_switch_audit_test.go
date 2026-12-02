package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode"
)

func TestLiveSwitchCatalogBundledAndReachesWidgets(t *testing.T) {
	defer uiSetLanguage("zh-TW")
	for i, lang := range []string{"zh-CN", "en", "ja"} {
		uiSetLanguage(lang)
		raw, err := bundledUILanguages.ReadFile("locales/" + lang + ".json")
		if err != nil {
			t.Fatal(err)
		}
		file := map[string]string{}
		if err := json.Unmarshal(raw, &file); err != nil {
			t.Fatal(err)
		}
		for key, values := range uiLiveSwitchCatalog {
			if len(values[i]) == 0 || file[key] != values[i] || uiText(key) != values[i] {
				t.Errorf("%s %q = runtime %q, bundle %q; want %q", lang, key, uiText(key), file[key], values[i])
			}
			if lang == "en" && strings.ContainsFunc(values[i], func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
				t.Errorf("English string %q contains untranslated Chinese", key)
			}
		}
	}
	uiSetLanguage("en")
	if got := fmt.Sprintf(uiText("%s · 即時 FPS"), "PresentMon"); got != "PresentMon · Live FPS" {
		t.Fatal(got)
	}
	if got := fmt.Sprintf(uiText("%d 幀 · %s · 更新 %s"), 120, uiText("擷取中"), "12:30:45"); got != "120 frames · Capturing · Updated 12:30:45" {
		t.Fatal(got)
	}
	if got := uiText("主題色 藍色"); got != "Accent: Blue" {
		t.Fatal(got)
	}
	if got := uiText("圖片透明度 100%"); got != "Image opacity 100%" {
		t.Fatal(got)
	}
}
