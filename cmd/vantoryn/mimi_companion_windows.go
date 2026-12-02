//go:build windows

package main

import (
	"context"
	"strings"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func (a *Application) mimiMemoryReply(raw string) (string, bool) {
	q := strings.Trim(strings.TrimSpace(raw), "。？！!? ")
	switch chatNormalizeRoute(q) {
	case "你記得什麼", "你记得什么", "看咪咪記憶", "看咪咪记忆", "what do you remember", "show memory", "何を覚えてる":
		memory := a.store.Snapshot().MimiMemory
		if memory == "" {
			return uiPick("還沒存偏好。可以說「記住：我喜歡簡短回答」。", "还没存偏好。可以说“记住：我喜欢简短回答”。", "Nothing saved. Try “remember: keep answers short”.", "まだ保存していないよ。「覚えて：返事は短め」など。"), true
		}
		return uiPick("你明確存下的偏好：", "你明确存下的偏好：", "You asked me to remember: ", "保存した好み：") + memory, true
	case "清除咪咪記憶", "清除咪咪记忆", "忘掉我的偏好", "clear mimi memory", "forget my preference", "ミミの記憶を消して":
		if a.store.Update(func(c *state.Config) { c.MimiMemory = "" }) != nil {
			return mimiCompanionSaveError(), true
		}
		petDlg.companionHistory = nil
		return uiPick("已清掉目前的偏好和陪聊上下文。", "已清掉当前的偏好和陪聊上下文。", "Cleared the saved preference and this conversation context.", "保存した好みと会話の文脈を消したよ。"), true
	}
	for _, prefix := range []string{"記住：", "記住:", "记住：", "记住:", "remember:", "覚えて：", "覚えて:"} {
		if strings.HasPrefix(strings.ToLower(q), prefix) {
			m := strings.TrimSpace(q[len(prefix):])
			if m == "" || len([]rune(m)) > 100 {
				return uiPick("請填一條不超過 100 字的偏好。", "请填一条不超过 100 字的偏好。", "Enter one preference, up to 100 characters.", "100文字以内で好みを一つ入力してね。"), true
			}
			if a.store.Update(func(c *state.Config) { c.MimiMemory = m }) != nil {
				return mimiCompanionSaveError(), true
			}
			return uiPick("這是目前唯一一條記住的偏好：", "这是当前唯一一条记住的偏好：", "This is now my one saved preference: ", "今保存している好みはこれ一つ：") + m, true
		}
	}
	return "", false
}

func mimiCompanionSaveError() string {
	return uiPick("沒有儲存成功，原有設定不變。", "没有保存成功，原有设置不变。", "I couldn’t save it. Your previous settings are unchanged.", "保存できなかったよ。前の設定はそのまま。")
}

func toggleMimiCompanion() {
	if petDlg.h == 0 || petDlg.passive {
		return
	}
	mimiCancelModel(petDlg.h)
	petDlg.companion = !petDlg.companion
	petDlg.companionHistory = nil
	petDlg.choices = nil
	petDlg.awaitingTimer = false
	petDlg.user = ""
	if petDlg.companion {
		petDlg.reply = uiPick("本機陪聊已開。一般聊天會在這台電腦處理，只記這次對話；小工具照常可用。", "本机陪聊已开。普通聊天会在这台电脑处理，只记这次对话；小工具照常可用。", "Local chat is on. It only keeps this session’s context. Your tools still work.", "ローカル会話をオンにしたよ。この会話だけを覚える。ツールも使えるよ。")
	} else {
		petDlg.reply = uiPick("本機陪聊已關，這次的聊天上下文已清除。", "本机陪聊已关，这次的聊天上下文已清除。", "Local chat is off. This conversation context was cleared.", "ローカル会話をオフにし、会話の文脈を消したよ。")
	}
	invalidate(petDlg.h)
	if petDlg.edit != 0 {
		pSetFocus.Call(petDlg.edit)
	}
}

func startMimiCompanion(hwnd uintptr, raw string, contextual bool) {
	petDlg.choices, petDlg.awaitingTimer = nil, false
	petDlg.reply = mimiModelWaiting()
	history := []mimiPair(nil)
	memory := ""
	if contextual {
		history = append(history, petDlg.companionHistory...)
		memory = app.store.Snapshot().MimiMemory
	}
	language := uiLanguage()
	if !mimiStartRequest(hwnd, 35*time.Second, func(ctx context.Context) mimiModelReply {
		return mimiLocalCompanion(ctx, raw, language, history, memory)
	}, func(r mimiModelReply) {
		if petDlg.h != hwnd || petDlg.passive {
			return
		}
		if contextual && r.err == nil {
			petDlg.companionHistory = append(petDlg.companionHistory, mimiPair{mimiBoundText(raw, 160), mimiBoundText(r.answer, 150)})
			if n := len(petDlg.companionHistory); n > 4 {
				petDlg.companionHistory = petDlg.companionHistory[n-4:]
			}
		}
		petDlg.reply = mimiModelStatus(r)
		invalidate(hwnd)
	}) {
		petDlg.reply = mimiModelStatus(mimiModelReply{err: errMimiModelDown})
	}
	invalidate(hwnd)
}

func mimiStopReply(h uintptr) bool {
	if _, working := mimiModelRequests[h]; !working {
		return false
	}
	mimiCancelModel(h)
	petDlg.reply = uiPick("已停止這次回覆。", "已停止这次回复。", "Stopped this reply.", "この返答を中止したよ。")
	invalidate(h)
	return true
}
