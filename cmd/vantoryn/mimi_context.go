package main

import (
	"strings"
	"unicode/utf8"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var mimiTaskGroups = map[string]struct {
	words string
	tools []string
}{
	"work":   {"想開始工作|开始工作工具|工作工具|讀書工具|focus tools|work tools|study tools|作業ツール|勉強ツール", []string{"focus", "todo", "note"}},
	"slow":   {"好卡|好慢|卡死了|卡住了|好頓|好顿|slow today|it lags|it's lagging|laggy|動きが重い|カクカク", []string{"system", "gaming", "workbench"}},
	"market": {"看看行情|看行情|看一下行情|查行情|我想看行情|看市场|看看市場|行情怎樣|show prices|check the market|market tools|相場を見たい|相場を見せて", []string{"stocks", "crypto", "market"}},
	"web":    {"看我的網站|看我的网站|我的網站工具|我的网站工具|my saved websites|saved websites|登録したサイト|保存したサイト", nil},
	"next":   {"打開別的|打开别的|其他工具|有什麼可以用|有什么可以用|show other tools|other tools|何か別のツール", []string{"todo", "weather", "system"}},
}

func mimiGroup(raw string) string {
	q := chatNormalizeRoute(strings.Trim(raw, "。？！!?～~ "))
	for group, spec := range mimiTaskGroups {
		for _, alias := range strings.Split(spec.words, "|") {
			if q == alias {
				return group
			}
		}
	}
	return ""
}

// Saved names are matched only as whole commands. Pasted links, snippets,
// notes and free-form mentions can never register or navigate to a new site.
func mimiSavedSiteMatches(raw string, c state.Config) []string {
	query := mimiStripOpen(raw)
	if query == "" {
		return nil
	}
	var out []string
	for _, id := range state.WebIDs(c) {
		name := chatNormalizeRoute(c.WebTools[id].Name)
		if name != "" && name == query {
			out = append(out, id)
		}
	}
	return out
}

func mimiStripOpen(raw string) string {
	q := chatNormalizeRoute(strings.Trim(raw, "。？！!?～~ "))
	for _, p := range []string{"咪咪，", "咪咪,", "咪咪 ", "mimi, ", "mimi ", "ミミ、"} {
		q = strings.TrimSpace(strings.TrimPrefix(q, p))
	}
	for _, p := range []string{"可以幫我打開", "可以帮我打开", "可以幫我開", "能幫我開", "能帮我开", "幫我打開", "帮我打开", "幫我開", "帮我开", "請打開", "请打开", "幫我看", "帮我看", "打開", "打开", "開啟", "开启", "開一下", "开一下", "please open ", "open my ", "open ", "show me ", "switch to ", "カスタムサイトの", "登録サイトの"} {
		if strings.HasPrefix(q, p) {
			q = strings.TrimSpace(strings.TrimPrefix(q, p))
			break
		}
	}
	for _, s := range []string{"を開いてください", "を開いて", "を見せて", "好嗎", "好吗", " please", "一下", "吧"} {
		if strings.HasSuffix(q, s) {
			q = strings.TrimSpace(strings.TrimSuffix(q, s))
			break
		}
	}
	return strings.Trim(q, "「」『』\"“”")
}

func mimiMergeTools(a, b []string) []string {
	var all []string
	for _, list := range [][]string{a, b} {
		for _, id := range list {
			duplicate := false
			for _, v := range all {
				if id == v {
					duplicate = true
					break
				}
			}
			if !duplicate {
				all = append(all, id)
			}
		}
	}
	return all
}

// A typo may produce suggestions, never an action. UTF-8 text from an IME
// keeps exact matching so similar short Chinese titles don't collide.
func mimiNearTools(raw string, c state.Config) []string {
	q := mimiStripOpen(raw)
	if len(q) < 5 || len(q) > 24 || !utf8.ValidString(q) {
		return nil
	}
	for i := range q {
		if !asciiToken(q[i]) && q[i] != ' ' {
			return nil
		}
	}
	var out []string
	for _, a := range mimiAliases {
		if len(a.word) < 5 || utf8.RuneCountInString(a.word) != len(a.word) {
			continue
		}
		if mimiOneEdit(q, a.word) {
			out = mimiMergeTools(out, []string{a.id})
		}
	}
	for _, id := range state.WebIDs(c) {
		n := chatNormalizeRoute(c.WebTools[id].Name)
		if len(n) >= 5 && utf8.RuneCountInString(n) == len(n) && mimiOneEdit(q, n) {
			out = mimiMergeTools(out, []string{id})
		}
	}
	return out[:min(3, len(out))]
}

func mimiOneEdit(a, b string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 || a == b {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) != len(b) {
		return a[i:] == b[i+1:]
	}
	if a[i+1:] == b[i+1:] {
		return true
	}
	return i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && a[i+2:] == b[i+2:]
}

func mimiNeedsTimerAmount(raw string) bool {
	switch mimiStripOpen(raw) {
	case "設個計時器", "设个计时器", "幫我計時", "帮我计时", "開始計時", "开始计时", "幫我倒數", "帮我倒数", "設個倒數", "设个倒数", "設定倒數", "设置倒数", "設倒數", "设倒数", "設定計時", "设置计时", "開始專注", "开始专注", "set a timer", "start a timer", "start a focus timer", "タイマーをセットして", "集中を始めて":
		return true
	}
	return false
}
