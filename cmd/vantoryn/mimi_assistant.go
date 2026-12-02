package main

import (
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type mimiAction struct {
	kind, arg string
	minutes   int
}

var mimiTools = map[string]string{
	"待辦": "todo", "今日待辦": "todo", "筆記": "note", "隨手筆記": "note", "專注": "focus", "專注計時": "focus",
	"月曆": "calendar", "日曆": "calendar", "控制中心": "dock", "時鐘": "clock", "鬧鐘": "clock", "天氣": "weather", "天氣預報": "weather",
	"新聞": "news", "股票": "stocks", "股市": "stocks", "btc": "crypto", "加密幣": "crypto", "加密貨幣": "crypto",
	"遊戲效能": "gaming", "fps": "gaming", "系統": "system", "系統監控": "system",
}

func mimiTextAfter(s, prefix string) string {
	return strings.TrimLeft(strings.TrimSpace(strings.TrimPrefix(s, prefix)), " ：:，,")
}
func parseMimiAction(raw string) (mimiAction, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimSpace(strings.TrimPrefix(s, "幫我"))
	switch s {
	case "", "功能", "說明", "指令", "help":
		return mimiAction{kind: "help"}, nil
	case "今天", "今日概覽", "今天概覽", "今天要做什麼":
		return mimiAction{kind: "today"}, nil
	case "下一件待辦", "下一件", "下一項待辦":
		return mimiAction{kind: "next"}, nil
	case "暫停專注", "停止計時":
		return mimiAction{kind: "pause"}, nil
	case "繼續專注", "繼續計時":
		return mimiAction{kind: "resume"}, nil
	}
	for _, p := range []string{"新增待辦", "加到待辦", "記筆記", "加到筆記", "記下"} {
		if strings.HasPrefix(s, p) {
			arg := strings.TrimSpace(mimiTextAfter(s, p))
			maxLen := 160
			kind := "todo"
			if p == "記筆記" || p == "加到筆記" || p == "記下" {
				kind = "note"
				maxLen = 360
			}
			if arg == "" || utf8.RuneCountInString(arg) > maxLen {
				return mimiAction{}, fmt.Errorf("請輸入 1 到 %d 個字。", maxLen)
			}
			return mimiAction{kind: kind, arg: arg}, nil
		}
	}
	for _, p := range []string{"開始專注", "專注", "計時"} {
		if strings.HasPrefix(s, p) {
			arg := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(mimiTextAfter(s, p)), "分鐘"))
			arg = strings.TrimSpace(strings.TrimSuffix(arg, "分"))
			if arg == "" {
				arg = "25"
			}
			n, e := strconv.Atoi(arg)
			if e != nil || n < 1 || n > 120 {
				return mimiAction{}, fmt.Errorf("請指定 1–120 分鐘，例如「專注 25 分鐘」。")
			}
			return mimiAction{kind: "focus", minutes: n}, nil
		}
	}
	for _, p := range []string{"打開", "開啟", "開"} {
		if strings.HasPrefix(s, p) {
			arg := strings.ToLower(strings.TrimSpace(mimiTextAfter(s, p)))
			if id, ok := mimiTools[arg]; ok {
				return mimiAction{kind: "open", arg: id}, nil
			}
			return mimiAction{}, fmt.Errorf("找不到這個工具，可以試「打開 月曆」或「打開 筆記」。")
		}
	}
	return mimiAction{}, fmt.Errorf("我還不會這句。試「今日概覽」或「新增待辦 買牛奶」。")
}
func mimiPendingTodos(c state.Config) string {
	var titles []string
	total := 0
	for _, t := range c.Todos {
		if t.Done {
			continue
		}
		total++
		if len(titles) == 3 {
			continue
		}
		runes := []rune(t.Title)
		title := t.Title
		if len(runes) > 12 {
			title = string(runes[:12]) + "…"
		}
		if t.Priority {
			title = "★" + title
		}
		titles = append(titles, title)
	}
	if total == 0 {
		return uiText("沒有未完成的待辦。")
	}
	extra := ""
	if total > len(titles) {
		extra = fmt.Sprintf(uiText("，另有 %d 項"), total-len(titles))
	}
	return fmt.Sprintf(uiText("還有 %d 項：%s%s。"), total, strings.Join(titles, uiPick("、", "、", ", ", "、")), extra)
}

func mimiDaySummary(c state.Config, now time.Time) string {
	pending, star := 0, 0
	for _, t := range c.Todos {
		if !t.Done {
			pending++
			if t.Priority {
				star++
			}
		}
	}
	return fmt.Sprintf(uiText("未完成 %d 項（星號 %d）｜%s"), pending, star, uiText(dailyFocusLabel(c, now)))
}

type mimiLayout struct {
	frame, avatar, input, send, close, result pickerRect
	quick                                     [3]pickerRect
}

func mimiOverlay(w, h int) mimiLayout {
	bw, bh := min(600, w-36), min(366, h-30)
	x, y := (w-bw)/2, (h-bh)/2
	gx := x + 171
	g := mimiLayout{frame: pickerRect{x, y, bw, bh}, avatar: pickerRect{x + 16, y + 68, 139, 139},
		input: pickerRect{gx, y + 290, bw - 260, 30}, send: pickerRect{x + bw - 75, y + 289, 58, 33},
		close: pickerRect{x + bw - 58, y + 15, 40, 29}, result: pickerRect{gx, y + 136, bw - 190, 135}}
	cell := (bw - 193) / 3
	for i := range g.quick {
		g.quick[i] = pickerRect{gx + i*cell, y + 90, cell - 5, 32}
	}
	return g
}
