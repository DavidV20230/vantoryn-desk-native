//go:build windows

package main

import (
	"context"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/weather"
)

const mimiChatSubmitMessage = WM_USER + 67

var mimiChatEditProc uintptr
var mimiChatComposing bool

func createMimiChatEdit(x, y, w, h int) bool {
	if mimiChatEditProc == 0 {
		mimiChatEditProc = syscall.NewCallback(mimiChatEditWindow)
	}
	inst, _, _ := pGetModuleHandle.Call(0)
	petDlg.edit = makeChildEdit(petDlg.h, x, y, w, h, false, inst, uiPick("想對咪咪說什麼", "想对咪咪说什么", "Say something to Mimi", "ミミに話す"))
	if petDlg.edit == 0 {
		return false
	}
	mimiChatComposing = false
	petDlg.brush, _, _ = pCreateSolidBrush.Call(mimiBubbleInputColor())
	pSetSelectorSubclass.Call(petDlg.edit, mimiChatEditProc, 405, 0)
	pSendMessage.Call(petDlg.edit, WM_SETFONT, getFont(15, false), 1)
	pSendMessage.Call(petDlg.edit, 0xc5, 240, 0)
	placeholder := uiPick("例如：幫我開月曆", "例如：帮我开日历", "Try: Open my calendar", "例：カレンダーを開いて")
	pSendMessage.Call(petDlg.edit, 0x1501, 1, uintptr(unsafe.Pointer(str(placeholder))))
	return true
}

func mimiChatEditWindow(hwnd, msg, wp, lp, id, data uintptr) uintptr {
	switch msg {
	case WM_MOUSEWHEEL:
		if petDlg.scrollMax > 0 {
			scrollMimiReply(-int(int16(HIWORD(wp))) / 120 * 38)
			return 0
		}
	case 0x010D:
		mimiChatComposing = true
	case 0x010E:
		mimiChatComposing = false
	case WM_KEYDOWN:
		if !mimiChatComposing && wp >= 49 && wp <= 51 && int(wp-49) < len(petDlg.choices) {
			if v, _, _ := pGetKeyState.Call(17); v&0x8000 != 0 {
				pPostMessage.Call(petDlg.h, mimiChatSubmitMessage, wp-48, 0)
				return 0
			}
		}
		switch wp {
		case 33, 34: // Page Up / Page Down: move through a long reply.
			if !mimiChatComposing && petDlg.scrollMax > 0 {
				d := -56
				if wp == 34 {
					d = 56
				}
				scrollMimiReply(d)
				return 0
			}
		case 13:
			if !mimiChatComposing {
				pPostMessage.Call(petDlg.h, mimiChatSubmitMessage, 0, 0)
				return 0
			}
		case 27:
			if !mimiChatComposing {
				pPostMessage.Call(petDlg.h, WM_CLOSE, 0, 0)
				return 0
			}
		}
	case 0x0102:
		if wp == 13 && !mimiChatComposing {
			return 0
		}
	}
	r, _, _ := pDefSelectorSubclass.Call(hwnd, msg, wp, lp)
	return r
}

func submitMimiChat() {
	if app == nil || petDlg.h == 0 || petDlg.edit == 0 {
		return
	}
	raw := strings.TrimSpace(windowText(petDlg.edit))
	if raw == "" {
		return
	}
	pSetWindowText.Call(petDlg.edit, uintptr(unsafe.Pointer(str(""))))
	submitMimiChatText(raw, raw)
}

func submitMimiChatText(raw, label string) {
	if app == nil || petDlg.h == 0 || petDlg.edit == 0 || raw == "" {
		return
	}
	petDlg.turn++
	petDlg.scroll, petDlg.scrollMax = 0, 0
	petDlg.user = label
	petDlg.hot = 0
	hwnd := petDlg.h
	mimiCancelModel(hwnd)
	if question, ok := mimiToolSuggestionQuestion(raw); ok {
		if id, line, matched := mimiWidgetHelp(question); matched && !chatDoNotExecute(question) {
			petDlg.choices, petDlg.awaitingTimer = []string{id}, false
			petDlg.reply = line.text()
			invalidate(hwnd)
		} else {
			startMimiToolSuggestion(hwnd, question)
		}
		return
	}
	if reply, ok := app.mimiMemoryReply(raw); ok {
		petDlg.choices, petDlg.awaitingTimer = nil, false
		petDlg.reply = reply
		invalidate(hwnd)
		return
	}
	if q, ok := mimiParseWeather(raw, petDlg.weatherQuestion, petDlg.weatherContext); ok && !mimiAsksWidgetHelp(raw) && !(petDlg.awaitingTimer && chatTimerFollowup(raw) != "") {
		startMimiWeather(hwnd, q)
		return
	}
	// Change topic on substantive turns; a thank-you doesn't erase the last city.
	if chatSocial(raw) != "thanks" && raw != "謝謝" && raw != "谢谢" {
		petDlg.weatherQuestion, petDlg.weatherContext = mimiWeatherQuestion{}, false
	}
	if question, ok := mimiModelQuestion(raw); ok {
		petDlg.choices, petDlg.awaitingTimer = nil, false
		petDlg.reply = mimiModelPrompt()
		if question != "" {
			startMimiCompanion(hwnd, question, petDlg.companion)
		}
		invalidate(hwnd)
		if fg, _, _ := mimiForegroundWindow.Call(); fg == hwnd {
			pSetFocus.Call(petDlg.edit)
		}
		return
	}
	reply := app.answerMimiChat(raw)
	if petDlg.companion && len(petDlg.choices) == 3 && petDlg.choices[0] == "#work" && !strings.HasPrefix(raw, "/") {
		startMimiCompanion(hwnd, raw, true)
		return
	}
	if petDlg.h == hwnd && hwnd != 0 {
		petDlg.reply = reply
		invalidate(hwnd)
		if fg, _, _ := mimiForegroundWindow.Call(); fg == hwnd {
			pSetFocus.Call(petDlg.edit)
		}
	}
}

type mimiChatLine [4]string

func (line mimiChatLine) text() string { return uiPick(line[0], line[1], line[2], line[3]) }
func variedMimiLine(lines ...mimiChatLine) string {
	return lines[max(0, petDlg.turn-1)%len(lines)].text()
}

func (a *Application) answerMimiChat(raw string) string {
	q, normalized, social := mimiDialogueInput(raw, a.focusSeconds)
	followup := ""
	waiting := petDlg.awaitingTimer
	if waiting {
		followup = chatTimerFollowup(q)
		if followup != "" {
			normalized = followup
		}
	}
	petDlg.awaitingTimer = false
	choices := petDlg.choices
	// A fresh turn must not leave buttons from the previous topic available.
	petDlg.choices = nil
	act, actionErr := parseMimiAction(normalized)
	// A negative phrase inside an explicit to-do title or note is payload,
	// not a command. Only the known, validated append intents take this path.
	appendOnly := actionErr == nil && (act.kind == "todo" || act.kind == "note")
	desk := mimiDeskCommand(normalized)
	if chatSocial(q) == "resumePrompt" {
		a.mimiPet.chatQuiet = false
		a.mimiPet.mimiTalkAt = time.Now().Add(mimiPromptCooldown)
		petDlg.choices = nil
		return uiPick("好了，我會挑不打擾你的時候再打招呼。", "好了，我会挑不打扰你的时候再打招呼。", "I’ll say hello when it won’t interrupt you.", "邪魔にならないときにまた声をかけるね。")
	}
	if (waiting || len(choices) > 0) && mimiChoiceCancel(normalized) {
		if waiting {
			return uiPick("好，沒有開始計時。", "好，没有开始计时。", "Okay, no timer was started.", "タイマーは開始していないよ。")
		}
		return uiPick("好，先不開。", "好，先不开。", "Okay, I’ll leave it closed.", "わかった。開かずにおくね。")
	}
	if id, ok := mimiChatManageIntent(normalized); ok {
		return a.mimiChatManage(id)
	}
	if off, ok := mimiWalkPreference(normalized); ok {
		return a.mimiSetChatWalk(off)
	}
	if reply := chatSocial(q); reply == "pausePrompt" {
		petDlg.choices = nil
		a.mimiPet.chatQuiet = true
		a.mimiPet.mimiTalkAt = time.Time{}
		return uiPick("好，我先安靜一會兒。想聊天再點我。", "好，我先安静一会儿。想聊天再点我。", "I’ll stay quiet. Tap me when you want to chat.", "しばらく静かにしているね。話したくなったらタップして。")
	}
	if chatDoNotExecute(q) && !appendOnly && desk.action != "noteFind" {
		petDlg.choices = nil
		return uiPick("好，我先不動。要我幫忙時再叫我。", "好，我先不动。要我帮忙时再叫我。", "Okay, I’ll leave everything as it is.", "了解。何も変更せずに待っているね。")
	}
	if line, ok := mimiSmallTalk(normalized); ok {
		return line.text()
	}
	if !appendOnly && desk.action == "" {
		if id, line, ok := mimiWidgetHelp(q); ok {
			petDlg.choices = []string{id}
			return line.text()
		}
		if mimiAsksWidgetHelp(q) && len(chatMatches(q)) > 1 {
			return uiPick("你想先了解哪個小工具？一次問一個，我可以說明用法。", "你想先了解哪个小工具？一次问一个，我可以说明用法。", "Which widget would you like help with first?", "まずどのツールの使い方を知りたい？")
		}
	}
	if reply, ok := a.mimiExplainCapability(normalized); ok {
		return reply
	}
	if desk.action != "" {
		petDlg.choices = nil
		return a.mimiDeskReply(desk, time.Now())
	}
	if id, reply := a.mimiStatusAnswer(q); id != "" {
		petDlg.choices = []string{id}
		return reply
	}
	if social != "" || chatSocial(normalized) != "" {
		petDlg.choices = nil
	}
	switch social {
	case "greet":
		return a.mimiChatGreeting()
	case "thanks":
		return a.mimiChatThanks()
	case "list":
		return a.mimiAgendaReply()
	case "remaining":
		return a.mimiRemainingReply()
	}
	switch chatSocial(normalized) {
	case "greet":
		return a.mimiChatGreeting()
	case "thanks":
		return a.mimiChatThanks()
	case "agenda":
		return a.mimiAgendaReply()
	case "focusLeft":
		return a.mimiRemainingReply()
	case "help":
		return mimiDeskHelp()
	case "clockNow":
		petDlg.choices = nil
		return mimiChatClock(time.Now())
	case "dateNow":
		petDlg.choices = nil
		return mimiChatDate(time.Now())
	}
	if chatRepeat(q) {
		if a.mimiPet.lastChatTool != "" {
			return a.chatOpenReply(a.mimiPet.lastChatTool)
		}
		return uiPick("這次還沒開過工具。你想開哪一個？", "这次还没打开过工具。你想打开哪个？", "We haven’t opened a tool yet. Which one do you want?", "まだツールを開いていないよ。どれにする？")
	}
	if followup == "" && len(choices) == 1 {
		switch mimiStripOpen(q) {
		case "好", "好啊", "就這個", "就这个", "看詳細", "看详细", "這個", "这个", "這個就好", "这个就好", "yes", "okay", "ok", "that one", "show details", "それ", "それで", "詳しく":
			return a.mimiChoose(choices[0])
		}
	}
	if i := chatOrdinal(q); followup == "" && i >= 0 {
		if i < len(choices) {
			return a.mimiChoose(choices[i])
		}
		petDlg.choices = choices // Still the same question, just an invalid number.
		return uiPick("我不確定你指哪一個，可以直接說工具名。", "我不确定你指哪一个，可以直接说工具名。", "Which one did you mean? You can say its name.", "どれのことかな？ツール名で教えてね。")
	}
	if normalized == "散步" || normalized == "走一下" {
		return a.mimiTryWalk()
	}
	if normalized == "功能" {
		return mimiDeskHelp()
	}
	for _, cmd := range []struct {
		words string
		n     uintptr
		reply mimiChatLine
	}{
		{"泡茶", 7, mimiChatLine{"好，泡杯茶陪你。", "好，泡杯茶陪你。", "I’ll make us some tea.", "お茶をいれるね。"}},
		{"翻小抄", 9, mimiChatLine{"讓我看看小抄。", "让我看看小抄。", "Let me check my notes.", "メモを見てみるね。"}},
		{"整理領結", 8, mimiChatLine{"這樣領結就整齊了。", "这样领结就整齐了。", "There, bow tie straightened.", "これで蝶ネクタイが整ったよ。"}},
		{"看懷錶", 14, mimiChatLine{"我來看看懷錶。", "我来看看怀表。", "I’ll check my pocket watch.", "懐中時計を見てみるね。"}},
		{"戴眼鏡", 13, mimiChatLine{"這下看得清楚了。", "这下看得清楚了。", "That’s a clearer view.", "これでよく見えるよ。"}},
		{"打呵欠", 10, mimiChatLine{"喵，打個小呵欠。", "喵，打个小呵欠。", "Meow. A little yawn.", "にゃ、ちょっとあくび。"}},
		{"散步", 26, mimiChatLine{"我去走一小圈。", "我去走一小圈。", "I’ll take a little walk.", "少し歩いてくるね。"}},
		{"睡一下", 4, mimiChatLine{"咪咪打個盹。", "咪咪打个盹。", "Time for a little nap.", "少しひと眠り。"}},
		{"鎖定位置", 18, mimiChatLine{"已切換位置鎖定。", "已切换位置锁定。", "Position lock toggled.", "位置ロックを切り替えたよ。"}},
		{"停止自動散步", 25, mimiChatLine{"已切換自動散步。", "已切换自动散步。", "Auto-walk toggled.", "自動お散歩を切り替えたよ。"}},
		{"移回右下角", 19, mimiChatLine{"我回右下角。", "我回右下角。", "Back to the bottom right.", "右下に戻るね。"}},
		{"收起咪咪", 6, mimiChatLine{"好。", "好。", "Okay.", "了解。"}},
		{"打開工具面板", 5, mimiChatLine{"打開工具面板了。", "打开工具面板了。", "The tools panel is open.", "ツールパネルを開いたよ。"}},
		{"主題與背景", 28, mimiChatLine{"打開主題與背景了。", "打开主题与背景了。", "Themes & backgrounds is open.", "テーマと背景を開いたよ。"}},
	} {
		if normalized == cmd.words || q == cmd.words {
			petDlg.choices = nil
			a.mimiPet.runDialogueAction(a, cmd.n, petDlg.anchor)
			return cmd.reply.text()
		}
	}
	if (actionErr != nil && (followup != "" || chatTimerText(q) != "" || chatTimerText(normalized) != "")) || mimiNeedsTimerAmount(q) {
		petDlg.choices = nil
		petDlg.awaitingTimer = true
		return uiPick("計時可設為 1–120 分鐘。你想設幾分鐘？", "计时可设为 1–120 分钟。你想设几分钟？", "A timer can be 1–120 minutes. How long should I set it for?", "タイマーは1〜120分に設定できるよ。何分にする？")
	}
	if actionErr == nil {
		switch act.kind {
		case "open":
			return a.chatOpenReply(act.arg)
		case "todo", "note", "next", "pause", "resume":
			petDlg.choices = nil
			a.runMimiAction(normalized)
			return mimiChatActionText(a.mimiResult)
		case "today":
			return a.mimiAgendaReply()
		case "focus":
			if strings.ContainsAny(normalized, "0123456789") {
				petDlg.choices = nil
				a.runMimiAction(normalized)
				return mimiChatActionText(a.mimiResult)
			}
		}
	}
	if q == "我想寫點東西" || q == "我想記一下" {
		return a.chatOpenReply("note")
	}
	if group := mimiGroup(mimiStripOpen(q)); group != "" {
		return a.mimiOfferGroup(group)
	}
	c := a.store.Snapshot()
	ids := mimiMergeTools(chatMatches(q), mimiSavedSiteMatches(q, c))
	switch len(ids) {
	case 0:
		if near := mimiNearTools(q, c); len(near) > 0 {
			petDlg.choices = near
			return uiPick("你指的是這個嗎？我還沒開，選一下就好。", "你指的是这个吗？我还没打开，选一下就好。", "Did you mean this? Nothing has opened yet.", "これのこと？まだ開いていないよ。")
		}
		petDlg.choices = []string{"#work", "#slow", "#market"}
		return variedMimiLine(
			mimiChatLine{"我還沒聽懂這句。你可以說想查什麼，像「明天會下雨嗎？」", "我还没听懂这句。你可以说想查什么，像“明天会下雨吗？”", "I didn’t catch that. Try asking what you’d like to check, like “Will it rain tomorrow?”", "うまく聞き取れなかったよ。「明日は雨？」のように、知りたいことを教えてね。"},
			mimiChatLine{"再給我一個線索好嗎？例如「看月曆」或「寫筆記」。", "再给我一个线索好吗？例如“看日历”或“写笔记”。", "Give me one more clue, like “open my calendar” or “write a note.”", "もう少しヒントをちょうだい。「カレンダーを開く」「メモを書く」など。"},
			mimiChatLine{"我只能操作這裡的小工具。你想開始一件事、查資料，還是記下什麼？", "我只能操作这里的小工具。你想开始一件事、查资料，还是记下什么？", "I can help with the tools here. Start a task, check something, or make a note?", "ここにあるツールなら手伝えるよ。タスク、調べもの、メモのどれにする？"},
		)
	case 1:
		return a.chatOpenReply(ids[0])
	default:
		petDlg.choices = ids[:min(3, len(ids))]
		return uiPick("想先開哪個？", "想先打开哪个？", "Which should I open first?", "どれを先に開く？")
	}
}

func mimiChatClock(now time.Time) string {
	return fmt.Sprintf(uiPick("現在是 %s。", "现在是 %s。", "It’s %s.", "今は%sだよ。"), now.Format("15:04"))
}

func mimiChatDate(now time.Time) string {
	days := [7]string{"日", "一", "二", "三", "四", "五", "六"}
	ja := [7]string{"日", "月", "火", "水", "木", "金", "土"}
	d := now.Weekday()
	switch uiLanguage() {
	case "en":
		return now.Format("Today is Monday, January 2.")
	case "ja":
		return fmt.Sprintf("今日は%d月%d日（%s）だよ。", now.Month(), now.Day(), ja[d])
	default:
		return fmt.Sprintf("今天是 %d 月 %d 日，星期%s。", now.Month(), now.Day(), days[d])
	}
}

func mimiChatActionText(s string) string {
	if rest, ok := strings.CutPrefix(s, "已新增待辦："); ok {
		return uiPick(s, "已新增待办："+rest, "Added to your tasks: "+rest, "タスクに追加したよ："+rest)
	}
	if rest, ok := strings.CutPrefix(s, "下一件："); ok {
		return uiPick(s, "下一件："+rest, "Next: "+rest, "次のタスク："+rest)
	}
	if rest, ok := strings.CutPrefix(s, "開始 "); ok {
		if n, ok := strings.CutSuffix(rest, " 分鐘專注。"); ok {
			return uiPick(s, "开始 "+n+" 分钟专注。", "Started a "+n+"-minute focus session.", n+"分の集中タイマーを始めたよ。")
		}
	}
	for _, replies := range []mimiChatLine{
		{"目前沒有未完成的待辦。", "目前没有未完成的待办。", "No unfinished tasks.", "未完了のタスクはないよ。"},
		{"沒有儲存成功，請重試。", "没有保存成功，请重试。", "I couldn’t save that. Try again.", "保存できなかったよ。もう一度試してね。"},
		{"筆記沒有儲存成功，請重試。", "笔记没有保存成功，请重试。", "I couldn’t save the note. Try again.", "メモを保存できなかったよ。もう一度試してね。"},
		{"已加到隨手筆記，不會覆蓋原內容。", "已追加到随手笔记，不会覆盖原内容。", "Added to your notes without replacing anything.", "元の内容は残したまま、メモに追加したよ。"},
		{"已有專注計時。我先保留原本的進度。", "已有专注计时。我先保留原本的进度。", "A focus session already exists. I kept it as is.", "集中タイマーは設定済み。今の進捗はそのままだよ。"},
		{"無法開啟專注計時。", "无法打开专注计时。", "I couldn’t open the focus timer.", "集中タイマーを開けなかったよ。"},
		{"已暫停專注，保留剩餘時間。", "已暂停专注，保留剩余时间。", "Paused focus. Your remaining time is saved.", "集中タイマーを一時停止したよ。残り時間はそのまま。"},
		{"目前沒有進行中的計時。", "目前没有进行中的计时。", "No timer is running.", "動いているタイマーはないよ。"},
		{"已繼續專注計時。", "已继续专注计时。", "Resumed your focus timer.", "集中タイマーを再開したよ。"},
		{"目前沒有可繼續的計時。", "目前没有可继续的计时。", "There’s no timer to resume.", "再開できるタイマーはないよ。"},
	} {
		if s == replies[0] {
			return replies.text()
		}
	}
	return uiText(s)
}

func (a *Application) mimiChatGreeting() string {
	return variedMimiLine(
		mimiChatLine{"嗨，我在。你想先做什麼？", "嗨，我在。你想先做什么？", "Hi! What are we doing first?", "やあ。何から始める？"},
		mimiChatLine{"喵！今天是要做事，還是來聊兩句？", "喵！今天是要做事，还是来聊两句？", "Meow! Are we getting to work or just saying hi?", "にゃ！作業する？それとも少しおしゃべり？"},
	)
}
func (a *Application) mimiChatThanks() string {
	return variedMimiLine(
		mimiChatLine{"不客氣，有事再叫我。", "不客气，有事再叫我。", "Anytime. Call me if you need me.", "どういたしまして。また呼んでね。"},
		mimiChatLine{"喵，小事一件。", "喵，小事一件。", "Meow. Happy to help.", "にゃ。お役に立ててよかった。"},
	)
}
func (a *Application) mimiAgendaReply() string {
	cfg := a.store.Snapshot()
	n := 0
	for _, t := range cfg.Todos {
		if !t.Done {
			n++
		}
	}
	i := nextTodoIndex(cfg.Todos)
	if i < 0 || n == 0 {
		return uiPick("現在沒有未完成的待辦。", "现在没有未完成的待办。", "There are no unfinished tasks.", "未完了のタスクはないよ。")
	}
	return fmt.Sprintf(uiPick("還有 %d 件待辦。下一件：%s", "还有 %d 件待办。下一件：%s", "%d tasks left. Next: %s", "残り%d件。次は%s"), n, cfg.Todos[i].Title)
}
func (a *Application) mimiRemainingReply() string {
	if !a.mimiFocusInProgress() {
		return uiPick("現在沒在倒數。說「專注 25 分鐘」就能開始。", "现在没有倒计时。说“专注 25 分钟”就能开始。", "No timer is running. Try “focus 25 minutes.”", "カウントダウンはしていないよ。「25分集中」で始められるよ。")
	}
	phase := uiPick("暫停中", "暂停中", "Paused", "一時停止中")
	if a.focusRunning {
		phase = uiPick("倒數中", "倒计时中", "Running", "計測中")
	}
	return fmt.Sprintf(uiPick("%s，還有 %d:%02d。", "%s，还有 %d:%02d。", "%s: %d:%02d remaining.", "%s、あと%d:%02d。"), phase, a.focusSeconds/60, a.focusSeconds%60)
}
func (a *Application) mimiToolTitle(id string) string {
	switch id {
	case "market":
		return uiPick("市場指數", "市场指数", "Market indices", "市場指数")
	case "stocks":
		return uiPick("股票", "股票", "Stocks", "株式")
	}
	return uiText(state.WidgetTitle(a.store.Snapshot(), id))
}

func (a *Application) mimiToolChoicesText(choices []string) string {
	var labels []string
	for i, id := range choices {
		labels = append(labels, fmt.Sprintf("%d. %s", i+1, a.mimiToolTitle(id)))
	}
	return uiPick("想先開哪個？", "想先打开哪个？", "Which should I open first?", "どれを先に開く？") + " " + strings.Join(labels, "  ")
}

func mimiChatOpened(title string) string {
	return fmt.Sprintf(uiPick("幫你打開「%s」了。", "帮你打开“%s”了。", "Opened %s for you.", "%sを開いたよ。"), title)
}

func (a *Application) chatOpenReply(id string) string {
	petDlg.choices = nil
	title := a.mimiToolTitle(id)
	wasOpen := a.handles[id] != 0 && id != "stocks"
	if a.mimiOpenTool(id) {
		a.mimiPet.lastChatTool = id
		if wasOpen {
			return fmt.Sprintf(uiPick("把「%s」帶回來了。", "把“%s”带回来了。", "Brought %s back up.", "%sを手前に戻したよ。"), title)
		}
		return mimiChatOpened(title)
	}
	return fmt.Sprintf(uiPick("「%s」這次沒能開啟。", "“%s”这次没能打开。", "I couldn’t open %s this time.", "今回は%sを開けなかったよ。"), title)
}

func (a *Application) mimiChoiceTitle(id string) string {
	switch id {
	case "#work":
		return uiPick("工作", "工作", "Work", "作業")
	case "#slow":
		return uiPick("效能", "性能", "Performance", "パフォーマンス")
	case "#market":
		return uiPick("行情", "行情", "Markets", "相場")
	}
	return a.mimiToolTitle(id)
}

func (a *Application) mimiChoose(id string) string {
	if strings.HasPrefix(id, "#") {
		return a.mimiOfferGroup(id[1:])
	}
	return a.chatOpenReply(id)
}

func (a *Application) mimiOfferGroup(group string) string {
	var options []string
	if group == "web" {
		options = state.WebIDs(a.store.Snapshot())
		if len(options) == 0 {
			petDlg.choices = []string{"web_add"}
			return uiPick("還沒有自訂網站，可以先新增一個。", "还没有自定义网站，可以先添加一个。", "No saved sites yet. You can add one here.", "登録サイトがまだないよ。ここから追加できるよ。")
		}
		if len(options) > 3 {
			petDlg.choices = options[:3]
			return uiPick("先列出三個，也可以直接說網站名稱。", "先列出三个，也可以直接说网站名称。", "Here are three. You can also say any saved site's name.", "まず3件表示するね。サイト名を言ってもいいよ。")
		}
	} else {
		options = mimiTaskGroups[group].tools
	}
	petDlg.choices = options
	switch group {
	case "slow":
		return uiPick("整台電腦慢、遊戲掉幀，還是想開輕量設定？", "整台电脑慢、游戏掉帧，还是想打开轻量设置？", "Is the PC slow, just the game, or do you want lighter settings?", "PC全体、ゲームだけ、それとも軽量設定？")
	case "work":
		return uiPick("先計時、看待辦，還是記筆記？", "先计时、看待办，还是记笔记？", "Start a timer, check tasks, or jot a note?", "計測、タスク、メモのどれから始める？")
	case "market":
		return uiPick("你想看股票、幣價，還是大盤？", "你想看股票、币价，还是大盘？", "Stocks, crypto, or market indices?", "株式、暗号資産、それとも指数？")
	default:
		return uiPick("想開哪一個？", "想打开哪个？", "Which should I open?", "どれを開こうか？")
	}
}

func startMimiWeather(hwnd uintptr, q mimiWeatherQuestion) {
	petDlg.choices, petDlg.awaitingTimer = nil, false
	cfg := app.store.Snapshot()
	if q.city == "" {
		q.city = cfg.WeatherQuery
	}
	petDlg.weatherQuestion, petDlg.weatherContext = q, true
	var data weather.Snapshot
	petDlg.reply = fmt.Sprintf(uiPick("我查一下 %s 的天氣…", "我查一下 %s 的天气…", "Checking the weather for %s…", "%sの天気を調べてるよ…"), q.city)
	if !mimiStartRequest(hwnd, 11*time.Second, func(ctx context.Context) mimiModelReply {
		data = mimiFetchWeather(ctx, q, cfg)
		return mimiModelReply{}
	}, func(_ mimiModelReply) {
		if petDlg.h != hwnd || petDlg.passive {
			return
		}
		petDlg.reply = mimiWeatherAnswer(data, q)
		if q.city == cfg.WeatherQuery {
			petDlg.choices = []string{"weather"}
		}
		invalidate(hwnd)
	}) {
		petDlg.reply = mimiNoData()
		if q.city == cfg.WeatherQuery {
			petDlg.choices = []string{"weather"}
		}
	}
	invalidate(hwnd)
}
