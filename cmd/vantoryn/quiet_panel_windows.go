//go:build windows

package main

import (
	"strings"
	"time"
	"unsafe"
)

func (a *Application) requestQuiet(action string, until time.Time) {
	if a.quietBusy {
		if a.quietCurrentAction == "inspect" && action != "inspect" {
			a.quietQueuedAction, a.quietQueuedDeadline = action, until
		}
		return
	}
	a.quietCurrentAction = action
	a.quietBusy = true
	a.quietChecked = time.Now()
	if action != "inspect" {
		a.quietError = ""
	}
	invalidate(a.handles["dnd"])
	go func() {
		dir, err := quietDir()
		r := quietResult{Err: err}
		if err == nil {
			r = quietAction(dir, action, "", until)
		}
		a.quietResults <- r
		pPostMessage.Call(a.hwnd, WM_USER+24, 0, 0)
	}()
}

func (a *Application) acceptQuiet() {
	select {
	case r := <-a.quietResults:
		a.quietBusy = false
		previous := a.quiet.Lease.Token
		a.quiet = r
		if r.Err != nil {
			a.quietError = r.Err.Error()
		}
		if previous == "" && r.Lease.Token != "" && r.Err == nil {
			a.stopReminderPlayback()
		}
		invalidate(a.handles["dnd"])
		if next := a.quietQueuedAction; next != "" {
			a.quietQueuedAction = ""
			a.requestQuiet(next, a.quietQueuedDeadline)
		}
	default:
	}
}
func (a *Application) tickQuiet() {
	if a.quietBusy {
		return
	}
	s := a.quiet.Lease
	expired := s.Token != "" && !s.Until.IsZero() && !time.Now().Before(s.Until)
	if (a.handles["dnd"] != 0 || s.Token != "") && (time.Since(a.quietChecked) > 10*time.Second || (expired && time.Since(a.quietChecked) > time.Second)) {
		a.requestQuiet("inspect", time.Time{})
	}
}

type quietLayout struct {
	Presets            [3]pickerRect
	Edit, Custom, Stop pickerRect
}

func quietGeometry(w int) quietLayout {
	g := quietLayout{}
	gap := 6
	bw := (w - 36 - 2*gap) / 3
	for i := range g.Presets {
		g.Presets[i] = pickerRect{18 + i*(bw+gap), 144, bw, 35}
	}
	g.Edit = pickerRect{18, 193, 78, 31}
	g.Custom = pickerRect{103, 192, w - 121, 33}
	g.Stop = pickerRect{18, 151, w - 36, 42}
	return g
}
func (a *Application) layoutQuietEdit(hwnd uintptr, w int) {
	r := quietGeometry(w).Edit
	if a.quietEdit == 0 {
		inst, _, _ := pGetModuleHandle.Call(0)
		a.quietEdit = makeChildEdit(hwnd, r.X, r.Y, r.W, r.H, false, inst, "勿擾結束時間 HH:mm")
		if a.quietEdit != 0 {
			pSetWindowText.Call(a.quietEdit, uintptr(unsafe.Pointer(str(time.Now().Add(time.Hour).Format("15:04")))))
			pPostMessage.Call(a.quietEdit, WM_SETFONT, getFont(13, false), 1)
		}
	} else {
		moveChildEdit(a.quietEdit, r.X, r.Y, r.W, r.H)
	}
	if a.quiet.Lease.Token != "" {
		pShowWindow.Call(a.quietEdit, SW_HIDE)
	}
}

func (a *Application) drawDND(p *Canvas) {
	w := p.W
	g := quietGeometry(w)
	active := a.quiet.Lease.Token != ""
	p.rounded(17, 68, w-34, 65, 12, card)
	title, detail := "Windows 通知", "點選下方時間，立即開啟勿擾"
	if a.quietBusy {
		detail = "正在確認 Windows 通知狀態…"
	}
	if !a.quietBusy && !a.quietChecked.IsZero() && !a.quiet.Enabled && a.quiet.Err == nil {
		title = "Windows 通知已關閉"
	}
	if active {
		title = "勿擾中"
		detail = "直到手動結束"
		if u := a.quiet.Lease.Until; !u.IsZero() {
			detail = "預計 " + u.Local().Format("01/02 15:04") + " 還原通知"
		}
	}
	p.text(title, 30, 76, w-60, 26, 18, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	p.text(detail, 30, 103, w-60, 21, 12, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	if active {
		r := g.Stop
		button(p, r.X, r.Y, r.W, r.H, "結束勿擾 · 還原原設定", true)
	} else {
		for i, label := range []string{"30 分鐘", "1 小時", "直到手動結束"} {
			r := g.Presets[i]
			button(p, r.X, r.Y, r.W, r.H, label, i == 0)
		}
		r := g.Edit
		p.rounded(r.X-1, r.Y-1, r.W+2, r.H+2, 7, cardAlt)
		r = g.Custom
		button(p, r.X, r.Y, r.W, r.H, "勿擾至指定時間", false)
	}
	if a.quietError != "" {
		p.text(a.quietError, 18, 232, w-36, 35, 11, red, false, DT_LEFT|0x10)
	}
}
func (a *Application) clickQuiet(w, x, y int) {
	g := quietGeometry(w)
	if a.quiet.Lease.Token != "" {
		if g.Stop.contains(x, y) {
			a.requestQuiet("stop", time.Time{})
		}
		return
	}
	now := time.Now()
	for i, r := range g.Presets {
		if r.contains(x, y) {
			var end time.Time
			if i < 2 {
				end = now.Add([]time.Duration{30 * time.Minute, time.Hour}[i]).Truncate(time.Second)
			}
			a.requestQuiet("start", end)
			return
		}
	}
	if g.Custom.contains(x, y) {
		input := strings.TrimSpace(windowText(a.quietEdit))
		t, err := time.Parse("15:04", input)
		if err != nil {
			a.quietError = "請輸入 24 小時制時間，例如 22:30"
			invalidate(a.handles["dnd"])
			return
		}
		end := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, now.Location())
		if !end.After(now) {
			end = end.AddDate(0, 0, 1)
		}
		a.requestQuiet("start", end)
	}
}
