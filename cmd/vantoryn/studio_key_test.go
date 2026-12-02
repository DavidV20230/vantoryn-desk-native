package main

import "testing"

func TestStudioActionsDistinctAcrossMainPicker(t *testing.T) {
	seen := map[keyKind]string{}
	for _, label := range []string{"全選", "清除", "恢復原始外觀與佈局", "召喚咪咪  ✦", "×", "關閉全部並結束", "主題與背景 ▾", "開啟已選 15 個", "75%", "100%", "125%", "150%", "市場模式", "工作模式", "遊戲模式", "極簡模式"} {
		k := studioKeyKind(label)
		if k == keyPlain || seen[k] != "" {
			t.Fatal(label, k, seen[k])
		}
		seen[k] = label
	}
	for _, pair := range []struct {
		label string
		kind  keyKind
	}{{"＋ 新增", keyAdd}, {"－ 移除選取", keyClear}, {"↻ 更新", keyReset}, {"↻ 查詢", keySearch}, {"停止擷取", keyPause}, {"詳細", keyExpand}, {"上個月", keyPrev}, {"下個月", keyNext}} {
		if got := studioKeyKind(pair.label); got != pair.kind {
			t.Fatal(pair, got)
		}
	}
}
