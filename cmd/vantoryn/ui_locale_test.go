package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"testing"
)

func TestPrimaryLocales(t *testing.T) {
	defer uiSetLanguage("zh-TW")
	for _, lang := range []string{"zh-TW", "zh-CN", "en", "ja"} {
		uiSetLanguage(lang)
		c := state.Defaults()
		c.Language = lang
		c.Normalize()
		if c.Language != lang || uiLanguage() != lang {
			t.Fatalf("locale changed: %s", lang)
		}
		for id, name := range state.WidgetTitles {
			if id == state.YouTubeWidgetID {
				if uiText(name) != "YouTube" {
					t.Errorf("%s changed the YouTube brand", lang)
				}
				continue
			}
			if uiText(name) == "" {
				t.Errorf("%s has missing widget title %q", lang, name)
			}
			if lang == "en" && uiText(name) == name {
				t.Errorf("English missing %s", name)
			}
			if lang == "ja" && uiText(name) == name {
				t.Errorf("Japanese missing %s", name)
			}
		}
		for _, theme := range studioThemes {
			if (lang == "en" || lang == "ja") && uiText(theme.label) == theme.label {
				t.Errorf("Missing %s %s", lang, theme.label)
			}
		}
	}
	uiSetLanguage("en")
	if got := uiText("3 個已選 · 2 個已開"); got != "3 selected · 2 open" {
		t.Fatalf("dynamic: %q", got)
	}
	if got := uiText("面板大小 125%"); got != "Panel scale 125%" {
		t.Fatalf("percentage: %q", got)
	}
	if uiText("User notes 2026: 看書") != "User notes 2026: 看書" {
		t.Fatal("unexpected custom text translation")
	}
}
