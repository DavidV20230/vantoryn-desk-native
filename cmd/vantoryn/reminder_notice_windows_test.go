//go:build windows

package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestReminderNativeCardsAllLocales(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldLang, oldFont := uiLanguage(), int(interfaceFontPercent.Load())
	defer func() { uiSetLanguage(oldLang); setInterfaceFontPercent(oldFont) }()
	for _, font := range []int{100, 115, 130} {
		setInterfaceFontPercent(font)
		for _, lang := range languageCodes {
			uiSetLanguage(lang)
			for _, preset := range studioThemes {
				theme := preset.key
				seen := map[[32]byte]bool{}
				for _, kind := range []timedReminderKind{timedAlarm, timedFocus, timedBreak, timedLongBreak} {
					n := reminderNotice{kind: kind, at: time.Date(2026, 12, 1, 7, 30, 0, 0, time.Local), count: 2}
					f, pix := openFrameAtlas(0, reminderWidth, reminderHeight)
					if pix == nil {
						t.Fatal("offscreen GDI unavailable")
					}
					for _, row := range []struct {
						s        string
						w, h, sz int
						bold     bool
					}{
						{reminderTitle(n), reminderWidth - 124, 36, 12, true},
						{reminderCategory(n), reminderWidth - 124, 18, 9, true},
						{reminderSummary(n, false), reminderWidth - 124, 24, 9, false},
					} {
						if !nativeLabelFits(f.dc, row.s, pickerRect{W: row.w, H: row.h}, row.sz, row.bold) {
							t.Errorf("%s label %q clips", lang, row.s)
						}
					}
					drawReminderCard(&Canvas{HDC: f.dc, W: reminderWidth, H: reminderHeight}, n, theme, 0, false)
					gdi32.NewProc("GdiFlush").Call()
					b := make([]byte, len(pix)*3)
					for i, v := range pix {
						b[3*i], b[3*i+1], b[3*i+2] = byte(v), byte(v>>8), byte(v>>16)
					}
					if out := os.Getenv("VD_QA_REMINDER_SCREENSHOTS"); out != "" && lang == "zh-TW" && font == 130 && kind == timedAlarm {
						img := image.NewRGBA(image.Rect(0, 0, reminderWidth, reminderHeight))
						for i := range pix {
							img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2], img.Pix[4*i+3] = b[3*i+2], b[3*i+1], b[3*i], 255
						}
						writer, err := os.Create(filepath.Join(out, fmt.Sprintf("reminder-%s.png", theme)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(writer, img)
						_ = writer.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
					f.clear()
					d := sha256.Sum256(b)
					if seen[d] {
						t.Errorf("identical %s/%s card for kind %d", theme, lang, kind)
					}
					seen[d] = true
				}
			}
		}
	}
	buttons := reminderButtons(reminderWidth, reminderHeight, true)
	if rectsIntersect(buttons[0], buttons[1]) || buttons[0].Y+buttons[0].H > reminderHeight {
		t.Fatal("stop/snooze overlap or out of bounds")
	}
}

func TestFocusCompletionDistinguishesLongBreak(t *testing.T) {
	c := state.Defaults()
	c.FocusCompleted, c.FocusLongBreakEvery, c.FocusLongBreakMinutes = 4, 4, 15
	a := Application{focusBreak: true, focusPeriodSeconds: 900}
	if got := a.focusCompletionNotice(time.Now(), c).kind; got != timedLongBreak {
		t.Fatal(got)
	}
	a.focusPeriodSeconds = 300
	if got := a.focusCompletionNotice(time.Now(), c).kind; got != timedBreak {
		t.Fatal(got)
	}
	a.focusBreak = false
	if got := a.focusCompletionNotice(time.Now(), c).kind; got != timedFocus {
		t.Fatal(got)
	}
}

func TestReminderHiddenNativeSnoozeStopsPlaybackState(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old := app
	defer func() { app = old }()
	if reminderCallback == 0 {
		cb := syscall.NewCallback(reminderWindowProc)
		if err := winClass(reminderClass, cb); err != nil {
			t.Fatal(err)
		}
		reminderCallback = cb
	}
	c := state.Defaults()
	c.AlarmSoundMuted = true
	a := &Application{store: &state.Store{Config: c}, handles: map[string]uintptr{}}
	app = a
	now := time.Now()
	a.reminders.queue.offer(reminderNotice{kind: timedAlarm, at: now, count: 1}, now)
	a.reminders.hwnd = makeWindow(reminderClass, "Hidden reminder test", -9400, -9400, reminderWidth, reminderHeight, WS_EX_TOOLWINDOW, WS_POPUP, 0)
	if a.reminders.hwnd == 0 {
		t.Fatal("hidden HWND unavailable")
	}
	defer a.closeReminder(now, false)
	a.updateReminderSound(now, c) // native muted setting: must not invoke playback
	if a.reminders.ownsAudio {
		t.Fatal("muted alarm requests native playback")
	}
	h := a.reminders.hwnd
	pSendMessage.Call(h, WM_KEYDOWN, 9, 0)
	pSendMessage.Call(h, WM_KEYDOWN, 13, 0)
	if a.reminders.hwnd != 0 || a.reminders.ownsAudio || a.reminders.queue.toneDue(now.Add(alarmRepeat)) {
		t.Fatal("snooze failed to close native notice")
	}
	if n, ok := a.reminders.queue.snoozeDue(now.Add(alarmSnooze + 2*time.Second)); !ok || n.count != 1 {
		t.Fatalf("native Snooze did not schedule reminder: %+v", n)
	}
}
