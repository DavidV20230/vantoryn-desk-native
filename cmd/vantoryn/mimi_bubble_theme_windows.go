//go:build windows

package main

import (
	"time"
	"unsafe"
)

// Each theme has its own bubble silhouette and the same signature used by
// its chapter-card/window artwork. Motifs occupy margins, never the text.
var mimiBubbleCorners = map[string]int{
	"ink": 16, "sakura": 23, "mecha": 7, "print": 5, "manga": 24, "neon": 9,
	"linen": 13, "mochi": 26, "pixel": 5, "prism": 12, "tea": 18, "ticket": 10,
	"tankobon": 21, "pageflip": 14, "ending": 25, "arcade": 6,
	"blockcraft": 4, "music": 20, "shop": 11, "rain": 22,
}

func mimiBubbleRadius(theme string) int {
	if n := mimiBubbleCorners[theme]; n > 0 {
		return n
	}
	return 17
}
func mimiBubbleBodyColor() uintptr  { return mixComic(comicBase, card, 34) }
func mimiBubbleInputColor() uintptr { return mixComic(comicBase, comicInk, 127) }

func paintMimiBubbleAccents(p *Canvas, b pickerRect, passive bool) {
	// Tight, subtle margin at the foot of a passive bubble; on an open chat
	// the ornament lives on its own thin header rail above the transcript.
	if passive {
		s := pickerRect{b.X + 17, b.Y + b.H - 13, min(87, max(1, b.W-116)), 8}
		drawFrameOrnament(p.HDC, s, studioStyle, studioLane{}, .26, 1)
		return
	}
	y := b.Y + 29
	p.line(b.X+16, y, b.X+b.W-16, y, mixComic(comicBase, comicTrim, 91), 1)
	s := pickerRect{b.X + 18, y - 4, min(106, max(1, b.W/3)), 8}
	drawFrameOrnament(p.HDC, s, studioStyle, studioLane{}, .26, 0)
	// Left-edge echoes sit outside the text's 16 px reading gutter.
	if b.H >= 157 {
		s = pickerRect{b.X + 4, b.Y + 63, 7, min(65, b.H-113)}
		drawFrameOrnament(p.HDC, s, studioStyle, studioLane{}, .65, 1)
	}
}

const mimiWrap = DT_LEFT | DT_NOPREFIX | 0x0010 | 0x2000 // DT_WORDBREAK | DT_EDITCONTROL

func mimiReplyTextHeight(dc uintptr, s string, width, font int) int {
	if width <= 0 || s == "" {
		return 0
	}
	old, _, _ := pSelectObject.Call(dc, getFont(font, false))
	defer pSelectObject.Call(dc, old)
	rect := RECT{Right: int32(width)}
	pDrawText.Call(dc, uintptr(unsafe.Pointer(str(s))), signed(-1), uintptr(unsafe.Pointer(&rect)), mimiWrap|0x400)
	return int(rect.Bottom)
}

var mimiClipRect = gdi32.NewProc("IntersectClipRect")

func paintMimiScrollableReply(p *Canvas, r pickerRect) {
	const font = 15
	if r.H < 1 || r.W < 20 {
		return
	}
	width := r.W - 9
	// Use the same shaping/linebreak engine for measuring and painting CJK.
	full := mimiReplyTextHeight(p.HDC, petDlg.reply, width, font)
	if petDlg.reply != petDlg.measuredReply {
		petDlg.measuredReply = petDlg.reply
		petDlg.scroll = 0
	}
	petDlg.scrollMax = max(0, full-r.H)
	petDlg.scroll = clamp(petDlg.scroll, 0, petDlg.scrollMax)
	saved, _, _ := pSaveDC.Call(p.HDC)
	if saved != 0 {
		mimiClipRect.Call(p.HDC, signed(r.X), signed(r.Y), signed(r.X+width), signed(r.Y+r.H))
		p.rawText(petDlg.reply, r.X, r.Y-petDlg.scroll, width, max(r.H, full)+1, font, comicPaper, false, mimiWrap)
		pRestoreDC.Call(p.HDC, saved)
	} else {
		p.rawText(petDlg.reply, r.X, r.Y, width, r.H, font, comicPaper, false, mimiWrap|DT_END_ELLIPSIS)
	}
	if petDlg.scrollMax > 0 {
		h := max(10, r.H*r.H/max(1, full))
		top := r.Y + (r.H-h)*petDlg.scroll/petDlg.scrollMax
		p.rounded(r.X+r.W-3, r.Y, 3, r.H, 2, mixComic(comicBase, comicTrim, 70))
		p.rounded(r.X+r.W-3, top, 3, h, 2, comicTrim)
	}
}

func scrollMimiReply(d int) {
	now := clamp(petDlg.scroll+d, 0, petDlg.scrollMax)
	if now != petDlg.scroll {
		petDlg.scroll = now
		invalidate(petDlg.h)
	}
}
func paintMimiChatLabel(p *Canvas, r pickerRect, label string, multiline bool) {
	r.X += 4
	r.W -= 8
	flags := uint32(DT_CENTER | DT_SINGLELINE | DT_VCENTER | DT_END_ELLIPSIS)
	sz := 14
	if multiline {
		sz = 13
		flags = DT_CENTER | 0x10 | DT_END_ELLIPSIS
		height := mimiReplyTextHeight(p.HDC, label, r.W, sz)
		pad := max(0, (r.H-height)/2)
		r.Y += pad
		r.H -= pad
	}
	p.rawText(label, r.X, r.Y, r.W, r.H, sz, comicPaper, true, flags)
}

func petDialoguePopup(h uintptr) {
	m, _, _ := pCreatePopupMenu.Call()
	if m == 0 {
		return
	}
	defer pDestroyMenu.Call(m)
	top := uiPick("回到回覆開頭", "回到回复开头", "Back to start of reply", "返事の先頭へ")
	if petDlg.scroll > 0 {
		pAppendMenu.Call(m, MF_STRING, 1, uintptr(unsafe.Pointer(str(top))))
	}
	label := uiPick("關閉對話", "关闭对话", "Close conversation", "会話を閉じる")
	pAppendMenu.Call(m, MF_STRING, 2, uintptr(unsafe.Pointer(str(label))))
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	switch themedPopup(m, TPM_RETURNCMD|TPM_RIGHTBUTTON, pt, h, "mimi-chat") {
	case 1:
		scrollMimiReply(-petDlg.scrollMax)
	case 2:
		closePetDialogue()
	}
}

func refreshMimiChatSkin() {
	h := petDlg.h
	if h == 0 {
		return
	}
	if petDlg.edit != 0 {
		if br, _, _ := pCreateSolidBrush.Call(mimiBubbleInputColor()); br != 0 {
			old := petDlg.brush
			petDlg.brush = br
			if old != 0 {
				pDeleteObject.Call(old)
			}
		}
		invalidate(petDlg.edit)
	}
	w, hgt := getClient(h)
	shapePetDialogue(h, w, hgt)
	invalidate(h)
}

func refreshMimiChatLanguage() {
	if petDlg.h == 0 {
		return
	}
	title := uiPick("咪咪 · 桌邊對話", "咪咪 · 桌边对话", "Mimi · Desktop chat", "ミミ・デスクの会話")
	pSetWindowText.Call(petDlg.h, uintptr(unsafe.Pointer(str(title))))
	if petDlg.edit != 0 {
		placeholder := uiPick("例如：幫我開月曆", "例如：帮我开日历", "Try: Open my calendar", "例：カレンダーを開いて")
		pSendMessage.Call(petDlg.edit, 0x1501, 1, uintptr(unsafe.Pointer(str(placeholder))))
		nameAccessibleWindow(petDlg.edit, uiPick("想對咪咪說什麼", "想对咪咪说什么", "Say something to Mimi", "ミミに話す"))
	}
	if petDlg.turn == 0 && app != nil && app.store != nil {
		petDlg.reply = app.mimiInitiativeLine(time.Now(), false)
	}
	invalidate(petDlg.h)
}
