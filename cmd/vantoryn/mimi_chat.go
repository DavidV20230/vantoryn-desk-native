package main

import (
	"regexp"
	"strings"
	"unicode"
)

func chatDoNotExecute(s string) bool {
	q := strings.ToLower(s)
	// The name of the DND tool isn't itself a negative instruction.
	q = strings.NewReplacer("do not disturb", "dnd", "不要通知打擾", "勿擾", "不要通知打扰", "勿扰").Replace(q)
	for _, word := range []string{"不要", "不用", "不必", "別開", "别开", "別打開", "别打开", "別幫", "别帮", "先別", "先别", "先不", "不想", "不需要", "不開", "不开", "不記", "不记", "取消新增", "取消記", "無須", "无需", "什么都不", "什麼都不", "dont", "don't", "don’t", "do not", "不執行", "不执行", "何もしないで", "開かないで", "開けないで", "しなくていい", "やめて"} {
		if strings.Contains(q, word) {
			return true
		}
	}
	return false
}

func chatSocial(raw string) string {
	q := chatNormalizeRoute(strings.Trim(strings.TrimSpace(raw), "。？！!?～~ "))
	switch q {
	case "hi", "hello", "meow", "good morning", "good evening", "こんにちは", "おはよう", "こんばんは", "你好咪咪", "你好，咪咪", "咪咪在嗎", "咪咪在吗":
		return "greet"
	case "thank you", "thanks", "thx", "ありがとう", "助かった", "谢谢", "谢啦":
		return "thanks"
	case "what do you do", "what can you do", "what tools can you open", "help", "何ができる", "できること", "你能開什麼", "你能开什么", "你會開什麼工具", "你会开什么工具", "你能做什么", "可以做什么", "帮助":
		return "help"
	case "今天還有什麼", "今天还有什么", "今天要做什麼", "今天要做什么", "我還有什麼要做", "我还有什么要做", "看看今天的待辦", "看看今天的待办", "what’s next", "what's next", "next task", "my tasks", "agenda", "今日のタスク", "次のタスク":
		return "agenda"
	case "專注還有多久", "专注还有多久", "計時剩多久", "计时剩多久", "how much time is left", "time left", "あと何分", "残り時間":
		return "focusLeft"
	case "現在幾點", "现在几点", "幾點了", "几点了", "現在是幾點", "现在是几点", "time now", "what time is it", "current time", "今何時", "今は何時":
		return "clockNow"
	case "今天星期幾", "今天星期几", "今天幾號", "今天几号", "今天是幾月幾號", "今天是几月几号", "今天日期", "what's today's date", "what’s today’s date", "what day is it", "what is the date today", "today's date", "今日は何日", "今日は何曜日", "今日の日付":
		return "dateNow"
	case "先安靜一下", "先安静一下", "我想安靜一下", "我想安静一下", "stay quiet", "静かにして":
		return "pausePrompt"
	case "可以主動說話", "可以主动说话", "可以打招呼了", "you can say hello again", "resume greetings", "また声をかけて":
		return "resumePrompt"
	}
	return ""
}

func chatOrdinal(raw string) int {
	q := chatNormalizeRoute(strings.TrimSpace(raw))
	switch q {
	case "1", "第一個", "第一个", "第一項", "第一项", "選第一個", "选第一个", "第一個就好", "第一个就好", "1 please", "first", "the first one", "1番", "一番目", "最初の":
		return 0
	case "2", "第二個", "第二个", "第二項", "第二项", "選第二個", "选第二个", "第二個就好", "第二个就好", "2 please", "second", "the second one", "2番", "二番目":
		return 1
	case "3", "第三個", "第三个", "第三項", "第三项", "選第三個", "选第三个", "第三個就好", "第三个就好", "3 please", "third", "the third one", "3番", "三番目":
		return 2
	}
	return -1
}
func chatRepeat(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "再打開", "再打开", "再開一次", "再开一次", "打開剛才那個", "打开刚才那个", "open it again", "reopen it", "もう一度開いて", "また開いて":
		return true
	}
	return false
}

var mimiChatEnTime = regexp.MustCompile("^(?:please\\s+)?(?:(?:set|start)\\s+)?(?:a\\s+)?(?:(?:focus\\s+)?timer|focus)(?:\\s+for)?\\s+([0-9]{1,4})\\s*(?:min|mins|minutes?)\\s*$")
var mimiChatJaTime = regexp.MustCompile("^([0-9]{1,4})分(?:だけ|の)?(?:集中|タイマー)(?:して|をセット|をセットして|を開始)?$")
var mimiChatZhTime = regexp.MustCompile("^(?:請|请)?(?:幫我|帮我|給我|给我)?\\s*(?:開始|开始|設定|设定|設置|设置)?(?:專注|专注|計時|计时|倒數|倒数)(?:個|个)?\\s*([0-9]{1,4})\\s*(?:分鐘|分钟|分)?(?:吧|好嗎|好吗)?$")
var mimiChatReverseZhTime = regexp.MustCompile("^(?:請|请)?(?:幫我|帮我|給我|给我)?\\s*([0-9]{1,4})\\s*(?:分鐘|分钟|分)(?:的)?(?:專注|专注|計時|计时|倒數|倒数)(?:吧)?$")

func chatTimerText(raw string) string {
	s := strings.Map(func(r rune) rune {
		if r >= '０' && r <= '９' {
			return r - '０' + '0'
		}
		return r
	}, strings.ToLower(strings.TrimSpace(raw)))
	for _, reg := range []*regexp.Regexp{mimiChatEnTime, mimiChatJaTime, mimiChatZhTime, mimiChatReverseZhTime} {
		if m := reg.FindStringSubmatch(s); len(m) == 2 {
			return "專注 " + m[1] + " 分鐘"
		}
	}
	return ""
}

var mimiChatTimerAmount = regexp.MustCompile("^([0-9]{1,4})\\s*(?:分鐘|分钟|分|minutes?|mins?|m)?$")

func chatTimerFollowup(raw string) string {
	s := strings.Map(func(r rune) rune {
		if r >= '０' && r <= '９' {
			return r - '０' + '0'
		}
		return r
	}, strings.ToLower(strings.TrimSpace(raw)))
	if m := mimiChatTimerAmount.FindStringSubmatch(s); len(m) == 2 {
		return "專注 " + m[1] + " 分鐘"
	}
	return ""
}

func chatLocaleCommand(raw string) string {
	q := strings.TrimSpace(raw)
	s := strings.ToLower(q)
	if timer := chatTimerText(q); timer != "" {
		return timer
	}
	for _, rule := range [][2]string{{"add task:", "新增待辦"}, {"add a task:", "新增待辦"}, {"task:", "新增待辦"}, {"note down ", "記筆記"}, {"write a note:", "記筆記"}, {"note:", "記筆記"}, {"メモ:", "記筆記"}, {"メモ：", "記筆記"}, {"新增待办", "新增待辦"}, {"记笔记", "記筆記"}, {"专注", "專注"}, {"计时", "計時"}} {
		if strings.HasPrefix(s, rule[0]) {
			x := strings.TrimLeftFunc(strings.TrimPrefix(q, q[:len(rule[0])]), func(r rune) bool { return unicode.IsSpace(r) || r == ':' || r == '：' })
			if x != "" {
				return rule[1] + " " + x
			}
		}
	}
	switch s {
	case "pause timer", "pause focus", "タイマーを一時停止", "暂停专注":
		return "暫停專注"
	case "resume timer", "resume focus", "タイマーを再開", "继续专注":
		return "繼續專注"
	case "泡茶吧", "make tea", "お茶をいれて":
		return "泡茶"
	case "take a walk", "go for a walk", "散歩して", "去散個步", "去散个步":
		return "散步"
	case "themes", "theme settings", "テーマと背景", "主题与背景":
		return "主題與背景"
	case "tool panel", "open tools", "ツールパネル", "打开工具面板":
		return "打開工具面板"
	case "hide mimi", "ミミを隠す", "收起咪咪":
		return "收起咪咪"
	}
	return q
}

// Parse an explicit note/task before interpreting negative words or corrections.
// This keeps both punctuation and command-like phrases as literal note content.
func mimiDialogueInput(raw string, focusSeconds int) (q, normalized, social string) {
	whole := strings.TrimSpace(raw)
	literal, _ := mimiConversational(whole, focusSeconds)
	literal = chatLocaleCommand(literal)
	if action, err := parseMimiAction(literal); err == nil && (action.kind == "note" || action.kind == "todo") {
		return whole, literal, ""
	}
	q = chatRouteText(strings.Trim(whole, "。？！!?～~ "))
	normalized, social = mimiConversational(q, focusSeconds)
	return q, chatLocaleCommand(normalized), social
}
