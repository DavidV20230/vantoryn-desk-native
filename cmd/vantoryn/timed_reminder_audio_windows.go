//go:build windows

package main

import (
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func timedReminderConfig(c state.Config, kind timedReminderKind) (string, bool) {
	if kind == timedAlarm {
		return c.AlarmSoundPath, c.AlarmSoundMuted
	}
	return c.FocusSoundPath, c.FocusSoundMuted
}

func (a *Application) playTimedReminder(kind timedReminderKind, c state.Config) {
	if len(timedReminderWAV(kind)) == 0 || a.reminders.ownsAudio && a.reminders.queue.active.kind == timedAlarm {
		return
	}
	path, muted := timedReminderConfig(c, kind)
	mode := timedAudioPolicy(path, muted, a.quiet.Lease.Token != "")
	if mode == timedAudioMute {
		return
	}
	stopAlertSound()
	if mode == timedAudioCustom && a.tryCustomAlertSound(path) {
		return
	}
	playReminderMemory(c.ComicTheme, kind)
}

func playReminderMemory(theme string, kind timedReminderKind) bool {
	data := themedReminderWAV(theme, kind)
	if len(data) == 0 {
		return false
	}
	const memoryAsync = 0x0004 | 0x0001 | 0x0002 // SND_MEMORY | SND_ASYNC | SND_NODEFAULT
	if ok, _, _ := pPlaySound.Call(uintptr(unsafe.Pointer(&data[0])), 0, memoryAsync); ok != 0 {
		return true
	}
	const aliasAsync = 0x10000 | 0x0001 | 0x0002
	ok, _, _ := pPlaySound.Call(uintptr(unsafe.Pointer(str("SystemNotification"))), 0, aliasAsync)
	return ok != 0
}

func (a *Application) reminderSoundMenu(kind timedReminderKind, hwnd uintptr) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	items := [...]string{
		uiPick("試聽目前提醒", "试听当前提醒", "Preview current alert", "現在の通知音を試聴"),
		uiPick("使用目前主題音效", "使用当前主题音效", "Use current theme sound", "現在のテーマ音を使用"),
		uiPick("選擇 WAV 或 MP3", "选择 WAV 或 MP3", "Choose WAV or MP3", "WAV / MP3 を選択"),
		uiPick("靜音（保留設定）", "静音（保留设置）", "Mute (keep sound choice)", "消音（設定を保持）"),
	}
	c := a.store.Snapshot()
	path, muted := timedReminderConfig(c, kind)
	for i, label := range items {
		flags := uintptr(MF_STRING)
		if i == 1 && path == "" || i == 3 && muted {
			flags |= 0x0008 // MF_CHECKED
		}
		if i == 0 && (muted || a.quiet.Lease.Token != "") {
			flags |= 0x0001 // MF_GRAYED
		}
		pAppendMenu.Call(menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(str(label))))
	}
	const previewThemeFirst = 20
	previewKinds := []timedReminderKind{timedFocus, timedBreak, timedLongBreak}
	if kind == timedAlarm {
		previewKinds = []timedReminderKind{timedAlarm}
	}
	pAppendMenu.Call(menu, 0x0800, 0, 0) // MF_SEPARATOR
	for _, previewKind := range previewKinds {
		flags := uintptr(MF_STRING)
		if muted || a.quiet.Lease.Token != "" || a.reminders.ownsAudio && a.reminders.queue.active.kind == timedAlarm {
			flags |= 0x0001 // MF_GRAYED
		}
		pAppendMenu.Call(menu, flags, previewThemeFirst+uintptr(previewKind), uintptr(unsafe.Pointer(str(themedReminderPreviewLabel(previewKind)))))
	}
	widget := "focus"
	if kind == timedAlarm {
		widget = "clock"
	}
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	selected := themedPopup(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, pt, hwnd, widget)
	if selected >= previewThemeFirst && selected < previewThemeFirst+uintptr(len(themedReminderNames)) {
		a.playThemePreview(timedReminderKind(selected-previewThemeFirst), a.store.Snapshot())
		return
	}
	switch selected {
	case 1:
		a.playTimedReminder(kind, a.store.Snapshot())
	case 2:
		a.update(func(cfg *state.Config) {
			if kind == timedAlarm {
				cfg.AlarmSoundPath = ""
			} else {
				cfg.FocusSoundPath = ""
			}
		})
		a.playTimedReminder(kind, a.store.Snapshot())
	case 3:
		a.chooseAlertSound(widget, hwnd)
	case 4:
		a.update(func(cfg *state.Config) {
			if kind == timedAlarm {
				cfg.AlarmSoundMuted = !muted
			} else {
				cfg.FocusSoundMuted = !muted
			}
		})
		if !muted {
			if n := a.reminders.queue.active; !n.at.IsZero() && (kind == timedAlarm) == (n.kind == timedAlarm) {
				a.stopReminderPlayback()
				invalidate(a.reminders.hwnd)
			} else if !a.reminders.ownsAudio {
				stopAlertSound()
			}
		}
	}
}

func themedReminderPreviewLabel(kind timedReminderKind) string {
	switch kind {
	case timedAlarm:
		return uiPick("試聽主題鬧鐘", "试听主题闹钟", "Preview theme alarm", "テーマのアラームを試聴")
	case timedFocus:
		return uiPick("試聽主題專注提示音", "试听主题专注提示音", "Preview theme focus cue", "テーマの集中完了音を試聴")
	case timedBreak:
		return uiPick("試聽主題短休提示音", "试听主题短休提示音", "Preview theme short-break cue", "テーマの短い休憩の音を試聴")
	default:
		return uiPick("試聽主題長休提示音", "试听主题长休提示音", "Preview theme long-break cue", "テーマの長い休憩の音を試聴")
	}
}

func (a *Application) playThemePreview(kind timedReminderKind, c state.Config) {
	_, muted := timedReminderConfig(c, kind)
	if muted || a.quiet.Lease.Token != "" || a.reminders.ownsAudio && a.reminders.queue.active.kind == timedAlarm {
		return
	}
	stopAlertSound()
	playReminderMemory(c.ComicTheme, kind)
}

func timedReminderLabel(c state.Config, kind timedReminderKind) string {
	path, muted := timedReminderConfig(c, kind)
	if muted {
		return uiPick("靜音", "静音", "Muted", "消音")
	}
	if path != "" {
		return uiPick("自選音效", "自选音效", "Custom sound", "カスタム音")
	}
	return uiPick("主題音效", "主题音效", "Theme sound", "テーマ音")
}
