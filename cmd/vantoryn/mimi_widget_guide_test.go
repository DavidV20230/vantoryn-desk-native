package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"testing"
)

func TestMimiWidgetGuideCoverage(t *testing.T) {
	for _, id := range state.WidgetOrder {
		if id == state.YouTubeWidgetID {
			id = "youtube"
		}
		for i, s := range mimiWidgetGuide[id] {
			if s == "" {
				t.Errorf("missing %s locale %d", id, i)
			}
		}
	}
}
func TestMimiWidgetGuideRoutes(t *testing.T) {
	for q, want := range map[string]string{"遊戲效能報告怎麼用": "report", "How do I use the system monitor?": "system", "YouTube どう使う？": "YouTube", "新增网站怎么用": "web_add", "台股大盤怎麼看": "market"} {
		got, _, ok := mimiWidgetHelp(q)
		if !ok || got != want {
			t.Errorf("%s = %q, %t", q, got, ok)
		}
	}
	for _, q := range []string{"打開股票", "How do I use stocks and weather?", "打開 YouTube"} {
		if _, _, ok := mimiWidgetHelp(q); ok {
			t.Errorf("unexpected help %q", q)
		}
	}
}

func TestMimiModelCanOnlySuggestOneKnownWidget(t *testing.T) {
	for _, invalid := range []string{"focus 25", "open dock", "open https://example.org", "weather\nclock", "/bin/sh", "none", "", "stocks,market"} {
		if id := mimiModelWidgetID(invalid); id != "" {
			t.Fatalf("accepted %q as %q", invalid, id)
		}
	}
	if mimiModelWidgetID(" YouTube \n") != "YouTube" {
		t.Fatal("lost YouTube widget")
	}
	if q, ok := mimiToolSuggestionQuestion("找工具：我想看看電腦為什麼很慢"); !ok || q != "我想看看電腦為什麼很慢" {
		t.Fatal(q, ok)
	}
	if _, ok := mimiToolSuggestionQuestion("打開自動清理"); ok {
		t.Fatal("routine commands must stay offline")
	}
}
