//go:build windows

package main

import (
	"fmt"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var noteBrushes [5]uintptr

func notePaper(index int) (background, foreground uintptr) {
	switch index {
	case 1:
		return dRGB(255, 245, 220), dRGB(45, 39, 54)
	case 2:
		return dRGB(211, 242, 224), dRGB(34, 53, 48)
	case 3:
		return dRGB(229, 218, 252), dRGB(48, 39, 63)
	case 4:
		return dRGB(38, 48, 66), dRGB(246, 245, 255)
	default:
		return cardAlt, ink
	}
}

func noteBrush(index int) uintptr {
	index = clamp(index, 0, len(noteBrushes)-1)
	if noteBrushes[index] == 0 {
		color, _ := notePaper(index)
		noteBrushes[index], _, _ = pCreateSolidBrush.Call(color)
	}
	return noteBrushes[index]
}

func releaseNoteBrushes() {
	for i, brush := range noteBrushes {
		if brush != 0 {
			pDeleteObject.Call(brush)
			noteBrushes[i] = 0
		}
	}
}

func (a *Application) drawNote(p *Canvas, c state.Config) {
	w, h := p.W, p.H
	g := noteToolbarLayout(w, h)
	background, _ := notePaper(c.NoteColor)
	p.rounded(g.paper.X, g.paper.Y, g.paper.W, g.paper.H, 12, background)
	p.rounded(g.tray.X, g.tray.Y, g.tray.W, g.tray.H, 12, card)
	status, col := "已儲存", muted
	if a.notePending {
		status, col = "待儲存", teal
	}
	if a.noteSaveError != "" {
		status, col = "未儲存 · 按儲存重試", red
	}
	r := g.status
	p.text(status, r.X, r.Y, r.W, r.H, 11, col, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	r = g.fontSize
	p.text(fmt.Sprintf("字級 %d", c.NoteFontSize), r.X, r.Y, r.W, r.H, 11, muted, false, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	for i, r := range g.colors {
		x, y := r.X+r.W/2, r.Y+r.H/2
		color, _ := notePaper(i)
		if c.NoteColor == i {
			p.circle(x, y, 9, ink)
		}
		p.circle(x, y, 7, color)
	}
	for i, r := range g.actions {
		comicButton(p, r.X, r.Y, r.W, r.H, []string{"日期", "A−", "A+", "儲存"}[i], i == 3 && a.notePending, 12)
	}
}

func (a *Application) clickNoteToolbar(x, y, w, h int) bool {
	g := noteToolbarLayout(w, h)
	for i, r := range g.colors {
		if !r.contains(x, y) {
			continue
		}
		a.update(func(c *state.Config) { c.NoteColor = i })
		if a.noteEdit != 0 {
			invalidate(a.noteEdit)
		}
		return true
	}
	for i, r := range g.actions {
		if !r.contains(x, y) {
			continue
		}
		switch i {
		case 0:
			if a.noteEdit != 0 {
				stamp := fmt.Sprintf("\r\n%s ", time.Now().Format("2006/01/02 15:04"))
				pSendMessage.Call(a.noteEdit, 0x00C2, 1, uintptr(unsafe.Pointer(str(stamp))))
				pSetFocus.Call(a.noteEdit)
			}
		case 1, 2:
			delta := 2*i - 3
			a.update(func(c *state.Config) { c.NoteFontSize = clamp(c.NoteFontSize+delta, 12, 24) })
			if a.noteEdit != 0 {
				pSendMessage.Call(a.noteEdit, WM_SETFONT, getFont(a.store.Snapshot().NoteFontSize, false), 1)
			}
		case 3:
			_ = a.saveCurrentNote()
		}
		return true
	}
	return false
}
