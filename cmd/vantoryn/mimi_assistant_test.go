package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"strings"
	"testing"
	"time"
)

func TestMimiActions(t *testing.T) {
	for _, v := range []struct {
		s string
		a mimiAction
	}{
		{"幫我打開天氣", mimiAction{kind: "open", arg: "weather"}},
		{"開啟 BTC", mimiAction{kind: "open", arg: "crypto"}},
		{"新增待辦：回覆設計稿", mimiAction{kind: "todo", arg: "回覆設計稿"}},
		{"記筆記 測試一下", mimiAction{kind: "note", arg: "測試一下"}},
		{"開始專注 40 分鐘", mimiAction{kind: "focus", minutes: 40}},
		{"暫停專注", mimiAction{kind: "pause"}},
		{"繼續專注", mimiAction{kind: "resume"}},
		{"今日概覽", mimiAction{kind: "today"}},
		{"下一件待辦", mimiAction{kind: "next"}},
	} {
		got, e := parseMimiAction(v.s)
		if e != nil || got != v.a {
			t.Errorf("%s: %+v %v", v.s, got, e)
		}
	}
	for _, s := range []string{"cmd.exe", "打開 https://example.org", "新增待辦", "專注999", "記下 " + strings.Repeat("測", 361)} {
		if a, e := parseMimiAction(s); e == nil {
			t.Errorf("unaccepted input ran: %+v", a)
		}
	}
}
func TestMimiSummaryAndLayout(t *testing.T) {
	c := state.Defaults()
	c.Todos = []state.Todo{{Title: "一般"}, {Title: "重要", Priority: true}, {Title: "完工", Done: true, Priority: true}}
	if got := mimiDaySummary(c, time.Now()); !strings.Contains(got, "未完成 2 項（星號 1）") {
		t.Fatal(got)
	}
	for _, v := range [][2]int{{660, 400}, {900, 510}, {1350, 765}} {
		a := mimiOverlay(v[0], v[1])
		rs := []pickerRect{a.avatar, a.input, a.send, a.close, a.result, a.quick[0], a.quick[1], a.quick[2]}
		for i, r := range rs {
			if r.X < a.frame.X || r.Y < a.frame.Y || r.X+r.W > a.frame.X+a.frame.W || r.Y+r.H > a.frame.Y+a.frame.H || r.W < 20 {
				t.Fatal(v, r)
			}
			for _, other := range rs[:i] {
				g := intersectComicRect(r, other)
				if g.W*g.H != 0 {
					t.Fatal("overlap", v, r, other)
				}
			}
		}
	}
}
