//go:build windows

package main

import (
	"context"
	"errors"
	"syscall"
	"time"
)

const mimiModelTimer = 94

type mimiModelReply struct {
	answer string
	err    error
}
type mimiModelPending struct {
	cancel context.CancelFunc
	result chan mimiModelReply
	apply  func(mimiModelReply)
}

var mimiModelRequests = map[uintptr]mimiModelPending{}
var mimiModelTimerProc uintptr

func mimiCancelModel(hwnd uintptr) {
	if pending, ok := mimiModelRequests[hwnd]; ok {
		pending.cancel()
		delete(mimiModelRequests, hwnd)
		pKillTimer.Call(hwnd, mimiModelTimer)
	}
}

func mimiModelTick(hwnd, _message, _timer, _milliseconds uintptr) uintptr {
	if pending, ok := mimiModelRequests[hwnd]; ok {
		select {
		case result := <-pending.result:
			mimiCancelModel(hwnd)
			pending.apply(result)
		default:
		}
	}
	return 0
}

func mimiStartModel(hwnd uintptr, question string, apply func(mimiModelReply)) bool {
	lang := uiLanguage()
	return mimiStartRequest(hwnd, 20*time.Second, func(ctx context.Context) mimiModelReply {
		return mimiLocalCompanion(ctx, question, lang, nil, "")
	}, apply)
}

// At most one read-only request per bubble. Cancel on a new message or window close.
func mimiStartRequest(hwnd uintptr, timeout time.Duration, work func(context.Context) mimiModelReply, apply func(mimiModelReply)) bool {
	if hwnd == 0 {
		return false
	}
	mimiCancelModel(hwnd)
	if mimiModelTimerProc == 0 {
		mimiModelTimerProc = syscall.NewCallback(mimiModelTick)
	}
	if id, _, _ := pSetTimer.Call(hwnd, mimiModelTimer, 160, mimiModelTimerProc); id == 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	result := make(chan mimiModelReply, 1)
	mimiModelRequests[hwnd] = mimiModelPending{cancel, result, apply}
	go func() { result <- work(ctx) }()
	return true
}

func mimiModelStatus(r mimiModelReply) string {
	switch {
	case r.err == nil:
		return uiPick("本機模型：", "本机模型：", "Local model: ", "ローカルモデル：") + r.answer
	case errors.Is(r.err, errMimiModelMissing):
		return uiPick("Ollama 未安裝本機 qwen2.5:0.5b。沒有下載任何內容。", "Ollama 未安装本机 qwen2.5:0.5b。没有下载任何内容。", "Ollama doesn’t have local qwen2.5:0.5b. Nothing was downloaded.", "Ollama にローカルの qwen2.5:0.5b がないよ。自動ダウンロードはしないよ。")
	case errors.Is(r.err, errMimiModelDown):
		return uiPick("本機 Ollama 未啟動、連不上或逾時；日常指令仍可用。", "本机 Ollama 未启动、连不上或超时；日常指令仍可用。", "Local Ollama was unreachable or timed out. Regular commands still work.", "ローカル Ollama に接続できないか時間切れ。普段の操作は使えるよ。")
	default:
		return uiPick("本機模型沒有回覆；日常指令仍可用。", "本机模型没有回复；日常指令仍可用。", "The local model didn’t reply. Regular commands still work.", "モデルが返答しなかったよ。普段の操作は使えるよ。")
	}
}

func mimiModelPrompt() string {
	return uiPick("例如「問本機模型：怎麼安排休息？」", "例如“问本机模型：怎么安排休息？”", "Try “local model: When should I take a break?”", "例：「ローカルモデル：休憩の取り方は？」")
}
func mimiModelWaiting() string {
	return uiPick("等本機模型回答…", "等本机模型回答…", "Waiting for the local model…", "ローカルモデルの返事を待ってるよ…")
}
