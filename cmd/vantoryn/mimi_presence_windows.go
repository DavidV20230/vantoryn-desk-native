//go:build windows

package main

import (
	"fmt"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

const (
	mimiClassic = iota
	mimiCalm
	mimiPlayful
)

type mimiPresenceState struct {
	profile                    int
	nextProbe, completionUntil time.Time
	fullscreen, obscured, menu bool
}

func mimiProfile(v int) int {
	if v < mimiClassic || v > mimiPlayful {
		return mimiClassic
	}
	return v
}

func (s *mimiPresenceState) interval(reduced bool) time.Duration {
	if s.obscured || reduced {
		return mimiSuspendedFrame
	}
	return mimiAnimationFrame
}

func (a *Application) tickMimiPresence(now time.Time) bool {
	p := &a.mimiPet
	s := &p.presence
	// The native menu can dispatch frame messages; don't pause painting
	// or start a conversation/change visibility behind that menu.
	if s.menu {
		return !s.obscured
	}
	if !now.Before(s.nextProbe) {
		s.nextProbe = now.Add(650 * time.Millisecond)
		s.fullscreen = mimiHasFullscreenForeground(p.h, a.hwnd)
	}
	hide := mimiShouldYield(s.fullscreen, p.pressed || p.dragging, petDlg.h != 0 && !petDlg.passive)
	if hide != s.obscured {
		s.obscured = hide
		if hide {
			p.clock.set(mimiSuspendedFrame)
			p.clickAt = time.Time{}
			p.resetStrokes()
			p.clearFullMotion()
			p.stopApprovedIdle()
			p.blackAction = ""
			if !p.spriteStarted.IsZero() {
				p.spriteGirl, p.spriteStarted = p.spriteTargetGirl, time.Time{}
			}
			if p.mode != petNap {
				p.mode, p.changed = petIdle, now
			}
			p.stopWalk(now)
			p.deferIdle(now)
			if petDlg.passive {
				closePetDialogue()
			}
			pShowWindow.Call(p.h, 0)
		} else {
			p.clock.set(s.interval(p.reduce))
			p.walk.after = now.Add(mimiWalkInterval(s.profile, p.walk.turn))
			p.idle.next = now.Add(2 * time.Second)
			pShowWindow.Call(p.h, 4)
		}
	}
	if hide {
		return false
	}
	if !s.completionUntil.IsZero() {
		if !now.Before(s.completionUntil) {
			s.completionUntil = time.Time{}
		} else if !p.chatQuiet && s.profile != mimiCalm && !(a.focusRunning && !a.focusBreak) && !p.pressed && !p.dragging && p.spriteStarted.IsZero() && p.motionChoice == "" && petDlg.h == 0 {
			s.completionUntil = time.Time{}
			p.react(petCuddle)
			p.mimiWelcome = false
			p.mimiTalkAt = now.Add(mimiPromptCooldown)
			a.showMimiSpeech(uiPick("這一輪專注完成了。伸個懶腰？", "这一轮专注完成了。伸个懒腰？", "Focus session complete. Time for a stretch?", "集中タイム、おつかれさま。少し伸びをしようか？"), true)
		}
	}
	a.mimiSpeechTick(now)
	if _, working := mimiModelRequests[petDlg.h]; working && !p.reduce && !now.Before(petDlg.nextPulse) {
		petDlg.nextPulse = now.Add(140 * time.Millisecond)
		invalidate(petDlg.h)
	}
	p.clock.set(s.interval(p.reduce))
	return true
}

func mimiShouldYield(fullscreen, dragging, activeChat bool) bool {
	return fullscreen && !dragging && !activeChat
}

func mimiQuietPose(z petPose, elapsed time.Duration, working bool) petPose {
	z.form, z.formAlpha, z.phase = petIdle, 0, int(elapsed.Milliseconds()%60000)*1024/1000
	z.fx, z.expressionAlpha, z.twist, z.dy = 0, 0, 0, 0
	if working {
		z.dy = 4
	}
	return z
}

// Secondary actions live in the native pet menu. Primary click remains the speech bubble.
func (a *Application) openMimiPetMenu(pt POINT) {
	p := &a.mimiPet
	if !p.showing || p.presence.menu {
		return
	}
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		a.openPetDialogue(pt)
		return
	}
	defer pDestroyMenu.Call(menu)
	appendItem := func(id uintptr, checked bool, s string) {
		f := uintptr(MF_STRING)
		if checked {
			f |= 8
		}
		pAppendMenu.Call(menu, f, id, uintptr(unsafe.Pointer(str(s))))
	}
	appendItem(100, false, uiPick("和咪咪聊天", "和咪咪聊天", "Talk to Mimi", "ミミと話す"))
	if mimiSpritesReady() != nil {
		label := uiPick("變身成貓管家", "变身成猫管家", "Transform into Cat Butler", "猫執事に変身")
		if p.spriteGirl {
			label = uiPick("變回四腳黑貓", "变回四脚黑猫", "Transform back into a black cat", "四足の黒猫に戻る")
		}
		appendItem(103, false, label)
	}
	if p.spriteGirl && !p.reduce && p.presence.profile != mimiCalm {
		appendItem(mimiC186Look, false, uiPick("左右張望", "左右张望", "Look around", "左右を見回す"))
		appendItem(mimiC186Write, false, uiPick("用右手寫筆記", "用右手写笔记", "Write a note", "右手でメモを書く"))
		appendItem(mimiC190Listen, false, uiPick("豎耳聽聲", "竖耳听声", "Perk up and listen", "耳をすませる"))
		appendItem(mimiC190Nod, false, uiPick("點頭應答", "点头应答", "Nod in reply", "うなずく"))
		appendItem(mimiC190Fish, false, uiPick("想起小魚", "想起小鱼", "Think of a fish", "小魚を思い浮かべる"))
		appendItem(mimiC192Shake, false, uiPick("搖頭", "摇头", "Shake head", "首を振る"))
		appendItem(mimiC192Read, false, uiPick("看筆記", "看笔记", "Read notes", "メモを読む"))
		appendItem(mimiC192Watch, false, uiPick("看懷錶", "看怀表", "Check pocket watch", "懐中時計を見る"))
		s := p.c193Meter.label()
		if s != "" {
			pAppendMenu.Call(menu, MF_STRING|1, 1990, uintptr(unsafe.Pointer(str(s))))
		}
	}
	if !p.spriteGirl && !p.reduce {
		if sub, _, _ := pCreatePopupMenu.Call(); sub != 0 {
			for _, item := range mimiDesktopApprovedActions {
				if item.motion.id == "catSleep" && !mimiSleepAvailable() {
					continue
				}
				pAppendMenu.Call(sub, MF_STRING, item.key, uintptr(unsafe.Pointer(str(uiPick(item.motion.tw, item.motion.cn, item.motion.en, item.motion.jp)))))
			}
			if result, _, _ := pAppendMenu.Call(menu, 0x10, sub, uintptr(unsafe.Pointer(str(uiPick("選一個動作", "选一个动作", "Choose an action", "しぐさを選ぶ"))))); result == 0 {
				pDestroyMenu.Call(sub)
			}
		}
	}
	pAppendMenu.Call(menu, 0x800, 0, 0)
	appendItem(110, p.presence.profile == mimiClassic, uiPick("日常模式", "日常模式", "Daily mode", "日常モード"))
	appendItem(111, p.presence.profile == mimiCalm, uiPick("安靜模式", "安静模式", "Quiet mode", "静かモード"))
	appendItem(112, p.presence.profile == mimiPlayful, uiPick("活蹦模式", "活蹦模式", "Playful mode", "元気モード"))
	pAppendMenu.Call(menu, 0x800, 0, 0)
	appendItem(18, p.locked, uiPick("鎖定位置", "锁定位置", "Lock position", "位置を固定"))
	appendItem(19, false, uiPick("回到桌角", "回到桌角", "Return to corner", "画面の端に戻る"))
	appendItem(25, !p.walkOff, uiPick("自動散步", "自动散步", "Automatic walking", "自動散歩"))
	if sub, _, _ := pCreatePopupMenu.Call(); sub != 0 {
		for i, n := range mimiPetSizePresets {
			flag := uintptr(MF_STRING)
			if n == mimiPetSizePercent(p.scale) {
				flag |= 8
			}
			pAppendMenu.Call(sub, flag, mimiSizeMenuFirst+uintptr(i), uintptr(unsafe.Pointer(str(fmt.Sprintf("%d%%", n)))))
		}
		if ok, _, _ := pAppendMenu.Call(menu, 0x10, sub, uintptr(unsafe.Pointer(str(uiPick("咪咪大小", "咪咪大小", "Mimi size", "ミミの大きさ"))))); ok == 0 {
			pDestroyMenu.Call(sub)
		}
	}
	appendItem(6, false, mimiCloseMenuLabel())
	p.presence.menu = true
	pSetForegroundWindow.Call(p.h) // Explicit right-click: allow Esc/outside click to reliably dismiss.
	id := themedPopup(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, pt, p.h, "mimi")
	p.presence.menu = false
	if p.showing {
		a.mimiPetMenuAction(id, pt)
	}
}

func (a *Application) mimiPetMenuAction(id uintptr, pt POINT) {
	p := &a.mimiPet
	switch id {
	case mimiC186Look, mimiC186Write, mimiC190Listen, mimiC190Nod, mimiC190Fish, mimiC192Shake, mimiC192Read, mimiC192Watch:
		p.startC186(id, time.Now())
	case 100:
		a.openPetDialogue(pt)
	case 103:
		now := time.Now()
		p.switchFullBody(now)
		p.paint(now)
		invalidate(a.hwnd)
	case 110, 111, 112:
		target := int(id - 110)
		if a.store.Update(func(c *state.Config) { c.MimiPetProfile = target }) != nil {
			return
		}
		p.presence.profile = target
		p.butlerIdle.restart()
		now := time.Now()
		if petDlg.passive {
			closePetDialogue()
		}
		p.mimiWelcome = false
		p.mimiTalkAt = now.Add(mimiPromptCooldown)
		p.stopWalk(now)
		p.deferIdle(now)
		if target == mimiCalm {
			p.presence.completionUntil = time.Time{}
		}
	case 18, 19, 25, 6:
		p.runDialogueAction(a, id, pt)
	default:
		if id >= mimiSizeMenuFirst && id < mimiSizeMenuFirst+uintptr(len(mimiPetSizePresets)) {
			a.setMimiPetSize(mimiPetSizePresets[id-mimiSizeMenuFirst])
			return
		}
		for _, item := range mimiDesktopApprovedActions {
			if item.key == id {
				p.triggerBlackAction(item.motion.id, time.Now())
				return
			}
		}
	}

}

func mimiIdleEnvelope(t, span float64) float64 {
	return petSmooth(t/.25) * petSmooth((span-t)/.27)
}

func mimiNewIdleMotion(base butlerMotion, z petPose, t float64, action int) butlerMotion {
	z.form, z.formAlpha, z.phase = action, 255, int(t*1024)
	m := butlerPose(z)
	return mixButler(base, m, mimiIdleEnvelope(t, petActionLength(action).Seconds()))
}
