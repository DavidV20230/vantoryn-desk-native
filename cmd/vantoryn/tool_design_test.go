package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"testing"
)

func TestEveryToolHasASeparateDesign(t *testing.T) {
	seen := map[toolMark]string{}
	for _, id := range append(append([]string{}, state.WidgetOrder...), "report") {
		d := widgetDesign(id)
		if d.mark == toolNone || seen[d.mark] != "" || d.subtitle == "" || d.brand == 0 {
			t.Fatal(id, d, seen[d.mark])
		}
		seen[d.mark] = id
	}
}
func TestWidgetSpecificKeyDesigns(t *testing.T) {
	for _, tt := range []struct {
		tool  toolMark
		label string
		want  keyKind
	}{
		{toolNote, "A−", keyFontDown}, {toolNote, "A+", keyFontUp}, {toolCalendar, "日期", keyDate},
		{toolCleaner, "重新掃描", keyBroom}, {toolClock, "自選音效", keySound}, {toolController, "重新掃描裝置", keyTarget},
		{toolGaming, "效能報告", keyReport}, {toolDnd, "結束勿擾 · 還原原設定", keyQuiet}, {toolStocks, "市場指數", keyIndex},
		{toolDock, "−", keyMinimize}, {toolDock, "↑", keyLayer}, {toolDock, "×", keyClose},
	} {
		if got := toolKeyKind(tt.tool, tt.label); got != tt.want {
			t.Fatal(tt, got)
		}
	}
}
