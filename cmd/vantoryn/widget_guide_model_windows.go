package main

import (
	"context"
	"time"
)

func startMimiToolSuggestion(hwnd uintptr, question string) {
	petDlg.choices, petDlg.awaitingTimer = nil, false
	unavailable := func() string {
		return uiPick("我沒選到合適的工具。你可以說工具名稱，或直接問它怎麼用。", "我没选到合适的工具。你可以说工具名称，或直接问它怎么用。", "I couldn’t match a widget. Try naming it, or ask how to use it.", "合うツールを選べませんでした。名前や使い方を聞いてみてね。")
	}
	if question == "" || chatDoNotExecute(question) {
		petDlg.reply = unavailable()
		invalidate(hwnd)
		return
	}
	lang := uiLanguage()
	prompt := "Select one ID ONLY, or none. IDs: dock,clock,crypto,weather,news,system,gaming,cleaner,workbench,todo,note,focus,calendar,dnd,stocks,market,youtube,web_add,report. Need: " + question
	petDlg.reply = mimiModelWaiting()
	if !mimiStartRequest(hwnd, 12*time.Second, func(ctx context.Context) mimiModelReply {
		answer, err := mimiModelAnswer(ctx, mimiModelClient, mimiOllamaURL, prompt, lang)
		return mimiModelReply{answer: answer, err: err}
	}, func(r mimiModelReply) {
		if petDlg.h != hwnd || petDlg.passive {
			return
		}
		if id := mimiModelWidgetID(r.answer); r.err == nil && id != "" {
			petDlg.choices = []string{id}
			key := id
			if key == "YouTube" {
				key = "youtube"
			}
			petDlg.reply = mimiWidgetGuide[key].text()
		} else {
			petDlg.reply = unavailable()
		}
		invalidate(hwnd)
	}) {
		petDlg.reply = unavailable()
	}
	invalidate(hwnd)
}
