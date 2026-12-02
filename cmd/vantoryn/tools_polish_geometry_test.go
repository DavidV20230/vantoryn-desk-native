package main

import "testing"

func TestCurrentNoteEditorAndToolbarClear(t *testing.T) {
	for _, size := range [][2]int{{296, 190}, {300, 194}, {410, 340}, {360, 250}, {800, 600}} {
		w, h := size[0], size[1]
		g := noteToolbarLayout(w, h)
		if g.status.Y < 57 || g.status.X+g.status.W >= g.fontSize.X || g.status.Y+g.status.H >= g.paper.Y {
			t.Fatalf("%v note heading intersects another lane: %+v", size, g)
		}
		if g.editor.W < 1 || g.editor.H < 35 || g.editor.X <= g.paper.X || g.editor.Y <= g.paper.Y || g.editor.X+g.editor.W >= g.paper.X+g.paper.W || g.editor.Y+g.editor.H >= g.paper.Y+g.paper.H {
			t.Fatalf("%v editor is not fully framed by paper: %+v", size, g)
		}
		if g.paper.Y+g.paper.H >= g.tray.Y || g.tray.Y+g.tray.H >= h {
			t.Fatalf("%v writing area overlaps the toolbar: %+v", size, g)
		}
		for i, r := range g.actions {
			if r.Y < g.tray.Y || r.Y+r.H > g.tray.Y+g.tray.H || r.X+r.W > w-12 || (i > 0 && r.X <= g.actions[i-1].X+g.actions[i-1].W) {
				t.Fatalf("%v action %d is not separated: %+v", size, i, r)
			}
		}
	}
}

func TestCurrentFocusDetailLanesDoNotTouch(t *testing.T) {
	for _, size := range [][2]int{{316, 408}, {330, 414}, {365, 480}, {1024, 768}, {470, 807}} {
		w, h := size[0], size[1]
		g := focusLayoutFor(w, h)
		lanes := []pickerRect{g.task, g.minutes[0], g.phase, g.digits, g.progress, g.options[0], g.sound, g.actions[0], g.summary}
		last := 57
		for _, r := range lanes {
			if r.Y < last || r.Y+r.H > h || r.X < 0 || r.X+r.W > w || r.W < 1 || r.H < 1 {
				t.Fatalf("%v last=%d overlapping focus lanes: %+v", size, last, g)
			}
			last = r.Y + r.H
		}
	}
}

func TestCurrentCompactPanelDetailsDoNotOverlap(t *testing.T) {
	for _, size := range [][2]int{{252, 186}, {272, 196}, {320, 218}, {328, 335}, {360, 400}} {
		w, h := size[0], size[1]
		g := compactInfoLayoutFor(w, h)
		lanes := []pickerRect{g.label, g.value, g.detail, g.primary}
		last := 57
		for _, r := range lanes {
			if r.Y < last || r.Y+r.H > h || r.X < 0 || r.X+r.W > w || r.W < 1 || r.H < 1 {
				t.Fatalf("%v last=%d bad compact control: %+v", size, last, g)
			}
			last = r.Y + r.H
		}
		if g.primary.X+g.primary.W >= g.expand.X || g.primary.Y != g.expand.Y || g.expand.X+g.expand.W >= w {
			t.Fatal(size, g)
		}
	}
	for _, size := range [][2]int{{252, 226}, {270, 246}, {327, 246}, {327, 339}} {
		w, h := size[0], size[1]
		g := compactCalendarLayoutFor(w, h)
		if g.today.Y < 57 || g.title.X+g.title.W > g.today.X || g.today.Y+g.today.H >= g.gridTop || g.gridTop+7*g.cellH >= compactInfoLayoutFor(w, h).primary.Y {
			t.Fatalf("%v compact calendar lanes touch: %+v", size, g)
		}
	}
}

func TestCurrentWidgetLocaleLabels(t *testing.T) {
	t.Cleanup(func() { uiSetLanguage("zh-TW") })
	labels := []string{"隨手筆記", "字級 14", "待儲存", "儲存", "每 4 輪長休", "目前任務", "專注階段", "今日 1 輪 · 2 分", " · 累計 5 輪", "   延遲 18 ms", "未偵測到遊戲 · 可手動選擇", "專用顯存 2.34 GiB", "外部連線 23 ms"}
	for _, code := range []string{"en", "ja", "zh-CN"} {
		uiSetLanguage(code)
		for _, label := range labels {
			if got := uiText(label); got == "" || (code != "zh-CN" && got == label) {
				t.Errorf("%s: missing %q (%q)", code, label, got)
			}
		}
	}
}

func TestCurrentFocusActionReflectsPausedState(t *testing.T) {
	if focusPrimaryAction(true, false) != "暫停" || focusPrimaryAction(false, true) != "繼續" || focusPrimaryAction(false, false) != "開始" {
		t.Fatal("focus action must distinguish start, pause and resume")
	}
	t.Cleanup(func() { uiSetLanguage("zh-TW") })
	uiSetLanguage("en")
	if got := uiText(focusPrimaryAction(false, true)); got != "Resume" && got != "Continue" {
		t.Fatalf("resume action is not localized: %q", got)
	}
}
