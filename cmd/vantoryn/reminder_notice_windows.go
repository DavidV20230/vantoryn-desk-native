//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

const reminderClass = "VantorynDeskTimedReminder"
const reminderWidth, reminderHeight = 372, 194

var reminderCallback uintptr

type reminderWindow struct {
	queue     reminderQueue
	hwnd      uintptr
	focus     int
	ownsAudio bool
}

func reminderTitle(n reminderNotice) string {
	switch {
	case n.kind == timedAlarm:
		return uiPick("鬧鐘響了", "闹钟响了", "Alarm ringing", "アラーム")
	case n.kind == timedFocus:
		return uiPick("完成一輪專注", "完成一轮专注", "Focus session complete", "集中セッション完了")
	case n.kind == timedLongBreak:
		return uiPick("長休息結束", "长休息结束", "Long break complete", "長い休憩が終了")
	default:
		return uiPick("短休息結束", "短休息结束", "Short break complete", "短い休憩が終了")
	}
}

func reminderCategory(n reminderNotice) string {
	switch n.kind {
	case timedAlarm:
		return uiPick("每日提醒", "每日提醒", "DAILY ALARM", "毎日の通知")
	case timedFocus:
		return uiPick("專注計時", "专注计时", "FOCUS TIMER", "集中タイマー")
	default:
		return uiPick("休息時間", "休息时间", "BREAK TIMER", "休憩タイマー")
	}
}

func reminderSummary(n reminderNotice, quietSound bool) string {
	switch {
	case n.kind == timedAlarm && n.count > 1:
		return fmt.Sprintf(uiPick("%d 個鬧鐘已到時間", "%d 个闹钟已到时间", "%d alarms are due", "%d 件のアラーム"), n.count)
	case n.kind == timedAlarm && quietSound:
		return uiPick("提示音已靜音或結束", "提示音已静音或结束", "Sound is muted or has ended", "通知音は消音または終了")
	case n.kind == timedAlarm:
		return uiPick("可以停止鈴聲，或延後 5 分鐘", "可以停止铃声，或推迟 5 分钟", "Stop ringing or snooze for 5 minutes", "停止するか、5 分後に再通知")
	case n.kind == timedFocus && n.task != "":
		return n.task
	case n.kind == timedFocus:
		return uiPick("這一輪完成，先休息一下", "这一轮完成，先休息一下", "Take a moment to rest", "少し休憩しましょう")
	default:
		return uiPick("休息完畢，可以回到專注", "休息完毕，可以继续专注", "Ready for another focus session", "次の集中セッションに戻れます")
	}
}

func reminderButtons(w, h int, alarm bool) [2]pickerRect {
	primary := pickerRect{w - 145, h - 48, 126, 31}
	if !alarm {
		return [2]pickerRect{primary, {}}
	}
	return [2]pickerRect{primary, {w - 289, h - 48, 135, 31}}
}

func drawReminderCard(p *Canvas, n reminderNotice, theme string, focus int, quietSound bool) {
	galleryThemeCanvas(p, theme, func(p *Canvas) {
		alarm := n.kind == timedAlarm
		accent := comicMint
		if alarm {
			accent = comicGold
		} else if n.kind == timedBreak || n.kind == timedLongBreak {
			accent = comicPink
		}
		badgeInk := reminderThemeShell(p, theme, n.kind, accent)
		x, y := 50, 67
		switch n.kind {
		case timedAlarm:
			p.circle(x, y, 17, accent)
			p.circle(x, y, 14, badgeInk)
			p.line(x, y, x, y-10, accent, 2)
			p.line(x, y, x+8, y+3, accent, 2)
			p.line(x-17, y-15, x-11, y-21, accent, 3)
			p.line(x+11, y-21, x+17, y-15, accent, 3)
		case timedFocus:
			p.circle(x, y, 16, accent)
			p.circle(x, y, 13, badgeInk)
			p.line(x-7, y, x-2, y+5, accent, 3)
			p.line(x-2, y+5, x+8, y-6, accent, 3)
		case timedLongBreak:
			p.circle(x, y, 16, accent)
			p.circle(x+7, y-6, 14, badgeInk)
			p.line(x+12, y-16, x+12, y-8, accent, 2)
			p.line(x+8, y-12, x+16, y-12, accent, 2)
		default:
			p.rounded(x-14, y-7, 24, 16, 5, accent)
			p.rounded(x+7, y-6, 10, 10, 5, accent)
			p.rounded(x+10, y-4, 4, 6, 2, badgeInk)
			p.line(x-16, y+12, x+15, y+12, accent, 2)
			p.line(x-5, y-11, x-2, y-17, accent, 2)
		}
		p.fitLabel(reminderCategory(n), pickerRect{96, 23, p.W - 124, 18}, 11, 9, accent, true, DT_LEFT)
		p.fitLabel(reminderTitle(n), pickerRect{96, 44, p.W - 124, 36}, 23, 12, comicPaper, true, DT_LEFT)
		p.fitLabel(reminderSummary(n, quietSound), pickerRect{96, 84, p.W - 124, 24}, 13, 9, comicPaper, false, DT_LEFT)
		p.fitLabel(n.at.Local().Format("15:04"), pickerRect{20, p.H - 48, 60, 31}, 14, 10, accent, true, DT_LEFT)
		rs := reminderButtons(p.W, p.H, alarm)
		labels := [2]string{uiPick("知道了", "知道了", "Dismiss", "閉じる"), uiPick("延後 5 分鐘", "推迟 5 分钟", "Snooze 5 min", "5 分後に通知")}
		if alarm {
			labels[0] = uiPick("停止鬧鐘", "停止闹钟", "Stop alarm", "アラームを停止")
		}
		for i, r := range rs {
			if r.W == 0 {
				continue
			}
			drawStudioButtonPose(p, r, labels[i], i == 0, 13, studioInput{}, true)
			if focus == i {
				p.focusRect(r.X+1, r.Y+1, r.W-2, r.H-2, 2, accent)
			}
		}
	})
}

func (a *Application) focusCompletionNotice(now time.Time, c state.Config) reminderNotice {
	kind := focusReminderKind(a.focusBreak)
	if a.focusBreak && c.FocusCompleted > 0 && c.FocusLongBreakEvery > 0 &&
		c.FocusCompleted%c.FocusLongBreakEvery == 0 &&
		a.focusPeriodSeconds == c.FocusLongBreakMinutes*60 {
		kind = timedLongBreak
	}
	return reminderNotice{kind: kind, at: now, task: c.FocusTask}
}

func (a *Application) offerReminder(n reminderNotice, now time.Time) {
	if a.quiet.Lease.Token != "" {
		return
	}
	r := &a.reminders
	if !r.queue.offer(n, now) {
		return
	}
	a.stopReminderPlayback()
	if !a.showReminderWindow() {
		r.queue.dismiss(now, false)
		return
	}
	a.updateReminderSound(now, a.store.Snapshot())
}

func (a *Application) showReminderWindow() bool {
	r := &a.reminders
	if r.hwnd != 0 {
		pSetWindowText.Call(r.hwnd, uintptr(unsafe.Pointer(str("Vantoryn Desk · "+reminderTitle(r.queue.active)))))
		invalidate(r.hwnd)
		return true
	}
	if reminderCallback == 0 {
		cb := syscall.NewCallback(reminderWindowProc)
		if winClass(reminderClass, cb) != nil {
			return false
		}
		reminderCallback = cb
	}
	source := a.handles["focus"]
	if r.queue.active.kind == timedAlarm {
		source = a.handles["clock"]
	}
	if source == 0 {
		source = a.hwnd
	}
	area := workArea(source)
	r.focus = 0
	r.hwnd = makeWindow(reminderClass, "Vantoryn Desk · "+reminderTitle(r.queue.active),
		int(area.Right)-reminderWidth-16, int(area.Bottom)-reminderHeight-16, reminderWidth, reminderHeight,
		WS_EX_TOPMOST|WS_EX_TOOLWINDOW, WS_POPUP, 0)
	if r.hwnd == 0 {
		return false
	}
	setRounded(r.hwnd, reminderWidth, reminderHeight)
	pShowWindow.Call(r.hwnd, 4) // SW_SHOWNOACTIVATE; never interrupts typing or gameplay.
	invalidate(r.hwnd)
	return true
}

func (a *Application) stopReminderPlayback() {
	stopAlertSound()
	_ = mci("close vantoryn_alarm", 0)
	a.reminders.ownsAudio = false
}

func (a *Application) closeReminder(now time.Time, snooze bool) {
	r := &a.reminders
	r.queue.dismiss(now, snooze)
	a.stopReminderPlayback()
	if h := r.hwnd; h != 0 {
		r.hwnd = 0
		pDestroyWindow.Call(h)
	}
}

func (a *Application) tickReminders(now time.Time, c state.Config) {
	r := &a.reminders
	if a.quiet.Lease.Token != "" {
		if !r.queue.active.at.IsZero() {
			a.closeReminder(now, false)
		}
		r.queue.next = reminderNotice{}
		_, _ = r.queue.snoozeDue(now)
		return
	}
	if n, ok := r.queue.snoozeDue(now); ok {
		a.offerReminder(n, now)
	}
	if r.queue.focusExpired(now) {
		a.closeReminder(now, false)
	}
	if r.queue.active.at.IsZero() && !r.queue.next.at.IsZero() {
		n := r.queue.next
		r.queue.next = reminderNotice{}
		if now.Sub(n.at) < focusNoticeDuration {
			a.offerReminder(n, now)
		}
	}
	a.updateReminderSound(now, c)
}

func (a *Application) updateReminderSound(now time.Time, c state.Config) {
	r := &a.reminders
	n := r.queue.active
	if n.at.IsZero() {
		return
	}
	path, muted := timedReminderConfig(c, n.kind)
	ended := n.kind == timedAlarm && now.Sub(r.queue.opened) >= alarmSoundLimit
	if ended || muted || a.quiet.Lease.Token != "" {
		if r.ownsAudio {
			a.stopReminderPlayback()
			invalidate(r.hwnd)
		}
		return
	}
	if !r.queue.toneDue(now) {
		return
	}
	if n.kind != timedAlarm {
		r.queue.nextTone = time.Time{}
		a.playTimedReminder(n.kind, c)
		r.ownsAudio = true
		return
	}
	period, ok := playAlarmCue(c.ComicTheme, path)
	r.ownsAudio = ok
	r.queue.nextTone = now.Add(period)
	invalidate(r.hwnd)
}

// Retain full custom clips: measure them in milliseconds and leave a pause
// before replay, instead of restarting a longer user clip every eight seconds.
func playAlarmCue(theme, path string) (time.Duration, bool) {
	stopAlertSound()
	_ = mci("close vantoryn_alarm", 0)
	typ := ""
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav":
		typ = "waveaudio"
	case ".mp3":
		typ = "mpegvideo"
	}
	if typ != "" && !strings.ContainsAny(path, "\"\r\n") &&
		mci("open \""+path+"\" type "+typ+" alias vantoryn_alarm", 0) == 0 {
		const name = "vantoryn_alarm"
		buf := make([]uint16, 32)
		const lengthCmd = "status " + name + " length"
		if mci("set "+name+" time format milliseconds", 0) == 0 {
			res, _, _ := pMCISendString.Call(uintptr(unsafe.Pointer(str(lengthCmd))), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
			ms, e := strconv.ParseInt(syscall.UTF16ToString(buf), 10, 32)
			if res == 0 && e == nil && ms > 0 && mci("play "+name, 0) == 0 {
				return max(alarmRepeat, time.Duration(ms)*time.Millisecond+3*time.Second), true
			}
		}
		_ = mci("close "+name, 0)
	}
	// Some WAV variants cannot be inspected by MCI. Keep the selected WAV
	// using the native loop path and stop it at the same application deadline.
	if typ == "waveaudio" {
		const wavLoop = 0x00020000 | 0x0008 | 0x0001 | 0x0002
		if ok, _, _ := pPlaySound.Call(uintptr(unsafe.Pointer(str(path))), 0, wavLoop); ok != 0 {
			return alarmSoundLimit, true
		}
	}
	return alarmRepeat, playReminderMemory(theme, timedAlarm)
}

func reminderWindowProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if app == nil || app.reminders.hwnd != hwnd {
		return callDefault(hwnd, uint32(msg), wparam, lparam)
	}
	a, r := app, &app.reminders
	alarm := r.queue.active.kind == timedAlarm
	switch uint32(msg) {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		c := a.store.Snapshot()
		paintDoubleBuffered(hwnd, func(p *Canvas) { drawReminderCard(p, r.queue.active, c.ComicTheme, r.focus, !r.ownsAudio) }, nil)
		return 0
	case WM_LBUTTONUP:
		w, h := getClient(hwnd)
		x, y := int(int16(lparam)), int(int16(lparam>>16))
		for i, b := range reminderButtons(w, h, alarm) {
			if b.W != 0 && b.contains(x, y) {
				a.closeReminder(time.Now(), i == 1)
				return 0
			}
		}
	case WM_KEYDOWN:
		switch wparam {
		case 9, 37, 39:
			if alarm {
				r.focus = 1 - r.focus
				invalidate(hwnd)
			}
			return 0
		case 13, 32:
			a.closeReminder(time.Now(), alarm && r.focus == 1)
			return 0
		case 27:
			a.closeReminder(time.Now(), false)
			return 0
		}
	case WM_CLOSE:
		a.closeReminder(time.Now(), false)
		return 0
	case WM_DESTROY:
		r.hwnd = 0
		r.queue.dismiss(time.Now(), false)
		a.stopReminderPlayback()
		return 0
	}
	return callDefault(hwnd, uint32(msg), wparam, lparam)
}
