//go:build windows

package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

const mimiPromptCooldown = 8 * time.Minute

var mimiForegroundWindow = user32.NewProc("GetForegroundWindow")
var mimiWindowClassName = user32.NewProc("GetClassNameW")

func (a *Application) mimiSpeechTick(now time.Time) {
	p := &a.mimiPet
	if petDlg.h != 0 {
		if petDlg.passive && !p.dragging && !p.pressed && (!now.Before(petDlg.expires) || (a.focusRunning && !a.focusBreak) || p.presence.fullscreen) {
			closePetDialogue()
		}
		return
	}
	if p.chatQuiet || p.presence.profile == mimiCalm || p.mimiTalkAt.IsZero() || now.Before(p.mimiTalkAt) || p.pressed || p.dragging || !p.clickAt.IsZero() || p.mode == petNap || !p.spriteStarted.IsZero() || p.motionChoice != "" || a.exiting {
		return
	}
	// Only the summon greeting can appear outside the app. Later invitations
	// require Vantoryn in front, and never interrupt a running focus session.
	if (a.focusRunning && !a.focusBreak) || p.presence.fullscreen || (!p.mimiWelcome && !a.mimiOwnsForeground()) {
		p.mimiTalkAt = now.Add(20 * time.Second)
		return
	}
	welcome := p.mimiWelcome
	p.mimiWelcome = false
	p.mimiTalkAt = now.Add(mimiPromptCooldown)
	if a.showMimiSpeech(a.mimiInitiativeLine(now, !welcome), true) {
		p.mimiTalkSeq++
		p.stopWalk(now)
	}
}

func (a *Application) mimiOwnsForeground() bool {
	fg, _, _ := mimiForegroundWindow.Call()
	if fg == 0 {
		return false
	}
	if fg == a.hwnd {
		return true
	}
	return a.windows[fg] != ""
}

func mimiHasFullscreenForeground(pet, picker uintptr) bool {
	fg, _, _ := mimiForegroundWindow.Call()
	if fg == 0 || fg == pet || fg == picker || fg == petDlg.h {
		return false
	}
	petMonitor, _, _ := pMonitorFromWindow.Call(pet, MONITOR_DEFAULTTONEAREST)
	foregroundMonitor, _, _ := pMonitorFromWindow.Call(fg, MONITOR_DEFAULTTONEAREST)
	if petMonitor != 0 && foregroundMonitor != 0 && petMonitor != foregroundMonitor {
		return false
	}
	var class [48]uint16
	mimiWindowClassName.Call(fg, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	switch syscall.UTF16ToString(class[:]) {
	case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd":
		return false
	}
	pos := getRect(fg)
	c := POINT{pos.Left + (pos.Right-pos.Left)/2, pos.Top + (pos.Bottom-pos.Top)/2}
	packed := uintptr(uint64(uint32(c.X)) | uint64(uint32(c.Y))<<32)
	mon, _, _ := monitorFromMimiPoint.Call(packed, 2)
	if mon == 0 {
		return false
	}
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := pGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&info)))
	return ok != 0 && pos.Left <= info.Monitor.Left && pos.Top <= info.Monitor.Top && pos.Right >= info.Monitor.Right && pos.Bottom >= info.Monitor.Bottom
}

func (a *Application) mimiInitiativeLine(now time.Time, later bool) string {
	p := &a.mimiPet
	n := p.mimiTalkSeq
	cfg := a.store.Snapshot()
	if later {
		pending := 0
		for _, t := range cfg.Todos {
			if !t.Done {
				pending++
			}
		}
		if pending > 0 && n%2 == 1 {
			return fmt.Sprintf(uiPick("還有 %d 件待辦。要看下一件嗎？", "还有 %d 件待办。要看下一件吗？", "%d tasks left. Want to see what’s next?", "残り%d件。次のタスクを見ますか？"), pending)
		}
		return uiPick("需要幫手時，點我聊一下。", "需要帮手时，点我聊一下。", "Need a hand? Tap to chat.", "手伝いが必要なら、タップしてね。")
	}
	if n%3 == 0 {
		if now.Hour() < 11 && now.Hour() >= 5 {
			return uiPick("早安！今天先做哪件事？", "早安！今天先做哪件事？", "Morning! What shall we start with?", "おはよう！今日は何から始める？")
		}
		if now.Hour() >= 21 || now.Hour() < 5 {
			return uiPick("晚上好。要先記下明天的事嗎？", "晚上好。要先记下明天的事吗？", "Evening. Want to jot down tomorrow’s plans?", "こんばんは。明日の予定をメモする？")
		}
		return uiPick("喵，我來了。現在想做什麼？", "喵，我来了。现在想做什么？", "Meow, I’m here. What are we doing?", "にゃ、来たよ。今は何をする？")
	}
	if n%3 == 1 {
		return uiPick("嗨！要查件事，還是先寫個備忘？", "嗨！要查件事，还是先写个备忘？", "Hi! Look something up, or write a note?", "こんにちは！調べもの？それともメモ？")
	}
	return uiPick("我在桌邊。想看待辦或開個計時嗎？", "我在桌边。想看待办或开个计时吗？", "I’m right here. To-do list or a timer?", "そばにいるよ。タスクを見る？タイマー？")
}
