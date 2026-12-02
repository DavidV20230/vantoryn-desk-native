//go:build windows

package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

const petDialogueClass = "VantorynDeskMimiDialogue"

var petDlg struct {
	h, cb, edit, brush            uintptr
	hot, press, scroll, scrollMax int
	measuredReply                 string
	anchor                        POINT
	tailSide, tailAt              int
	passive                       bool
	awaitingTimer                 bool
	weatherQuestion               mimiWeatherQuestion
	weatherContext                bool
	companion                     bool
	companionHistory              []mimiPair
	expires, nextPulse            time.Time
	user, reply                   string
	last                          string
	choices                       []string
	turn                          int
}

func (a *Application) openMimiControlsHelp() {
	a.openPetDialogue(POINT{})
	if petDlg.h == 0 || petDlg.passive {
		return
	}
	// Do not erase unsent text in the edit control.
	petDlg.reply = mimiMouseControls()
	petDlg.scroll = 0
	petDlg.measuredReply = ""
	invalidate(petDlg.h)
}

func mimiMouseControls() string {
	return uiPick(
		"左鍵聊天，右鍵選擇動作或散步。\n按住拖曳可移動位置；右鍵也可以鎖定位置。",
		"左键聊天，右键选择动作或散步。\n按住拖动可移动位置；右键也可以锁定位置。",
		"Click to chat; right-click to choose an action or a walk.\nDrag to move Mimi, or lock the position in the menu.",
		"クリックで会話、右クリックでしぐさと散歩を選択。\nドラッグで移動、右クリックのメニューで位置を固定できます。",
	)
}

func closePetDialogue() {
	if petDlg.h != 0 {
		pDestroyWindow.Call(petDlg.h)
	}
}

func (a *Application) openPetDialogue(_ POINT) {
	p := &a.mimiPet
	if !p.showing {
		return
	}
	reply := ""
	if petDlg.h != 0 {
		if !petDlg.passive {
			pSetForegroundWindow.Call(petDlg.h)
			pSetFocus.Call(petDlg.edit)
			return
		}
		reply = petDlg.reply
		closePetDialogue()
	}
	if reply == "" {
		reply = a.mimiInitiativeLine(time.Now(), false)
	}
	now := time.Now()
	p.stopWalk(now)
	p.deferIdle(now)
	p.lastInput = now
	p.resetStrokes()
	if p.mode == petNap {
		p.reactAt(petWake, now)
	}
	p.mimiWelcome = false
	p.mimiTalkAt = now.Add(mimiPromptCooldown)
	a.showMimiSpeech(reply, false)
}

func (a *Application) showMimiSpeech(reply string, passive bool) bool {
	p := &a.mimiPet
	if !p.showing || petDlg.h != 0 {
		return false
	}
	if petDlg.cb == 0 {
		cb := syscall.NewCallback(petDialogueProc)
		if winClass(petDialogueClass, cb) != nil {
			return false
		}
		petDlg.cb = cb
	}
	area := mimiWorkAreaAt(p.h, p.petCenter())
	w, h := 394, 216
	if passive {
		w, h = 282, 84
	}
	w, h = min(w, int(area.Right-area.Left)-16), min(h, int(area.Bottom-area.Top)-16)
	if w < 247 || h < 70 || (!passive && h < 175) {
		return false
	}
	loc := mimiSpeechPlacement(area, p.pos, p.extent(), w, h)
	petDlg.tailSide, petDlg.tailAt = loc.side, loc.tailAt
	petDlg.hot, petDlg.press, petDlg.scroll, petDlg.scrollMax = 0, 0, 0, 0
	petDlg.measuredReply = ""
	petDlg.anchor = mimiSpeechAnchor(p.pos, p.extent())
	petDlg.user, petDlg.reply = "", reply
	petDlg.last, petDlg.choices, petDlg.turn, petDlg.awaitingTimer = "", nil, 0, false
	petDlg.passive = passive
	petDlg.expires = time.Time{}
	style := uintptr(WS_EX_TOPMOST | WS_EX_TOOLWINDOW)
	if passive {
		style |= 0x08000000 // WS_EX_NOACTIVATE: only a deliberate reply takes input.
		petDlg.expires = time.Now().Add(12 * time.Second)
	}
	petDlg.h = makeWindow(petDialogueClass, uiPick("咪咪 · 桌邊對話", "咪咪 · 桌边对话", "Mimi · Desktop chat", "ミミ・デスクの会話"), loc.x, loc.y, w, h, style, WS_POPUP, p.h)
	if petDlg.h == 0 {
		return false
	}
	shapePetDialogue(petDlg.h, w, h)
	if passive {
		pShowWindow.Call(petDlg.h, 4) // SW_SHOWNOACTIVATE
	} else {
		r := petChatInput(w, h)
		if !createMimiChatEdit(r.X, r.Y, r.W, r.H) {
			closePetDialogue()
			return false
		}
		pShowWindow.Call(petDlg.h, SW_SHOW)
		pSetForegroundWindow.Call(petDlg.h)
		pSetFocus.Call(petDlg.edit)
	}
	pUpdateWindow.Call(petDlg.h)
	return true
}

func petChatBody(w, h int) pickerRect {
	b, _, _ := petDialogueShape(w, h, petDlg.tailSide, petDlg.tailAt)
	return b
}
func petChatClose(w, h int) pickerRect {
	b := petChatBody(w, h)
	return pickerRect{b.X + b.W - 33, b.Y + 7, 23, 21}
}
func petChatCompanion(w, h int) pickerRect {
	b := petChatBody(w, h)
	return pickerRect{b.X + b.W - 160, b.Y + 7, 120, 22}
}
func petChatSend(w, h int) pickerRect {
	b := petChatBody(w, h)
	return pickerRect{b.X + b.W - 73, b.Y + b.H - 38, 60, 27}
}
func petChatInput(w, h int) pickerRect {
	b := petChatBody(w, h)
	return pickerRect{b.X + 19, b.Y + b.H - 34, b.W - 102, 22}
}

const mimiChatChoiceBase = 10

// A short row within the speech bubble, rather than a separate choice panel.
func petChatChoiceRects(w, h, count int) []pickerRect {
	if count < 1 || count > 3 {
		return nil
	}
	b := petChatBody(w, h)
	x, span := b.X+15, b.W-30
	out := make([]pickerRect, count)
	for i := range out {
		left, right := x+i*span/count, x+(i+1)*span/count
		out[i] = pickerRect{left, b.Y + b.H - 76, right - left - 5, 30}
	}
	return out
}

func petDialogueProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	if themedPopupMessage(h, uintptr(msg), l) {
		return 1
	}
	switch msg {
	case WM_MOUSEWHEEL:
		if !petDlg.passive {
			scrollMimiReply(-int(int16(HIWORD(w))) / 120 * 38)
		}
		return 0
	case WM_RBUTTONUP:
		if !petDlg.passive {
			petDialoguePopup(h)
		}
		return 0
	case 0x0021: // WM_MOUSEACTIVATE
		if petDlg.passive {
			return 3
		} // MA_NOACTIVATE, preserve the click.
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		paintDoubleBuffered(h, paintPetDialogue, nil)
		return 0
	case 0x317, 0x318:
		cw, ch := getClient(h)
		if w != 0 {
			paintPetDialogue(&Canvas{HDC: w, W: cw, H: ch})
		}
		return 0
	case WM_CTLCOLOREDIT:
		if l == petDlg.edit {
			pSetTextColor.Call(w, comicPaper)
			pSetBkColor.Call(w, mimiBubbleInputColor())
			return petDlg.brush
		}
	case mimiChatSubmitMessage:
		if w == 0 {
			submitMimiChat()
		} else if i := int(w) - 1; app != nil && i >= 0 && i < len(petDlg.choices) {
			submitMimiChatText(fmt.Sprint(w), app.mimiChoiceTitle(petDlg.choices[i]))
		}
		return 0
	case WM_MOUSEMOVE, WM_LBUTTONDOWN, WM_LBUTTONUP:
		cw, ch := getClient(h)
		x, y := int(int16(l)), int(int16(l>>16))
		hit := 0
		if petChatClose(cw, ch).contains(x, y) {
			hit = 1
		} else if !petDlg.passive && petChatCompanion(cw, ch).contains(x, y) {
			hit = 3
		} else if (petDlg.passive && petChatBody(cw, ch).contains(x, y)) || (!petDlg.passive && petChatSend(cw, ch).contains(x, y)) {
			hit = 2
		}
		if hit == 0 && !petDlg.passive {
			for i, r := range petChatChoiceRects(cw, ch, len(petDlg.choices)) {
				if r.contains(x, y) {
					hit = mimiChatChoiceBase + i
					break
				}
			}
		}
		switch msg {
		case WM_LBUTTONDOWN:
			petDlg.press = hit
			pSetCapture.Call(h)
		case WM_LBUTTONUP:
			pressed := petDlg.press
			petDlg.press = 0
			pReleaseCapture.Call()
			if pressed == hit {
				if i := hit - mimiChatChoiceBase; i >= 0 && i < len(petDlg.choices) && app != nil {
					title := app.mimiChoiceTitle(petDlg.choices[i])
					submitMimiChatText(fmt.Sprint(i+1), title)
				}
				if hit == 1 {
					closePetDialogue()
				}
				if hit == 3 {
					toggleMimiCompanion()
				}
				if hit == 2 {
					if petDlg.passive {
						if app != nil {
							app.openPetDialogue(petDlg.anchor)
						}
					} else {
						if !mimiStopReply(h) {
							submitMimiChat()
						}
					}
				}
			}
		case WM_MOUSEMOVE:
			if hit != petDlg.hot {
				petDlg.hot = hit
				invalidate(h)
				track := trackMouseEvent{Size: uint32(unsafe.Sizeof(trackMouseEvent{})), Flags: TME_LEAVE, Hwnd: h}
				pTrackMouse.Call(uintptr(unsafe.Pointer(&track)))
			}
		}
		return 0
	case WM_MOUSELEAVE:
		petDlg.hot = 0
		invalidate(h)
		return 0
	case 0x215, 0x1f:
		petDlg.press = 0
		return 0
	case WM_KEYDOWN:
		if w == 27 {
			closePetDialogue()
		}
		return 0
	case WM_CLOSE:
		closePetDialogue()
		return 0
	case WM_DESTROY:
		if app != nil {
			if m := app.comic[h]; m != nil {
				m.studio.stop(h)
				m.studio.free()
				delete(app.comic, h)
			}
		}
		if petDlg.h == h {
			mimiCancelModel(h)
			if petDlg.brush != 0 {
				pDeleteObject.Call(petDlg.brush)
			}
			cb := petDlg.cb
			petDlg.h, petDlg.edit, petDlg.brush = 0, 0, 0
			petDlg.cb = cb
			petDlg.user, petDlg.reply, petDlg.last = "", "", ""
			petDlg.choices, petDlg.awaitingTimer = nil, false
			petDlg.companion, petDlg.companionHistory = false, nil
			petDlg.weatherContext = false
			petDlg.weatherQuestion = mimiWeatherQuestion{}
			petDlg.passive = false
			petDlg.expires, petDlg.nextPulse = time.Time{}, time.Time{}
		}
		return 0
	}
	return callDefault(h, msg, w, l)
}

func paintPetDialogue(p *Canvas) {
	w, h := p.W, p.H
	b, tail, inner := petDialogueShape(w, h, petDlg.tailSide, petDlg.tailAt)
	p.fill(0, 0, w, h, comicTrim)
	bg := mimiBubbleBodyColor()
	p.rounded(b.X+2, b.Y+2, b.W-4, b.H-4, max(5, mimiBubbleRadius(studioStyle)-2), bg)
	p.comicPoly(tail[:], comicTrim)
	p.comicPoly(inner[:], bg)
	paintMimiBubbleAccents(p, b, petDlg.passive)
	paintMimiChatButton(p, petChatClose(w, h), "×", 1)
	if petDlg.passive {
		p.rawText(petDlg.reply, b.X+15, b.Y+10, b.W-52, b.H-36, 15, comicPaper, false, DT_LEFT|0x10|DT_END_ELLIPSIS)
		re := uiPick("回覆 ›", "回复 ›", "Reply ›", "返信 ›")
		if petDlg.hot == 2 {
			p.rounded(b.X+b.W-78, b.Y+b.H-23, 63, 17, 8, comicBlue)
		}
		p.text(re, b.X+b.W-80, b.Y+b.H-22, 65, 16, 11, comicMint, true, DT_RIGHT|DT_SINGLELINE|DT_VCENTER)
		return
	}
	companionLabel := uiPick("本機陪聊", "本机陪聊", "Local chat", "ローカル会話")
	if petDlg.companion {
		companionLabel = "✓ " + companionLabel
	}
	paintMimiChatButton(p, petChatCompanion(w, h), companionLabel, 3)
	paintGuidePaw(p, b.X+14, b.Y+9, comicMint)
	p.text(uiPick("咪咪", "咪咪", "Mimi", "ミミ"), b.X+36, b.Y+7, max(1, b.W-180), 20, 15, comicMint, true, DT_LEFT|DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
	if petDlg.user != "" {
		userWidth := min(b.W-45, max(100, 20+10*len([]rune(petDlg.user))))
		x := b.X + b.W - userWidth - 17
		p.rounded(x, b.Y+30, userWidth, 23, 10, comicBlue)
		p.rawText(petDlg.user, x+9, b.Y+31, userWidth-18, 20, 14, comicPaper, false, DT_LEFT|DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
	}
	replyY := b.Y + 34
	if petDlg.user != "" {
		replyY = b.Y + 59
	}
	replyBottom := b.Y + b.H - 43
	choices := petChatChoiceRects(w, h, len(petDlg.choices))
	if len(choices) > 0 && app != nil {
		replyY = min(replyY, b.Y+b.H-87)
		replyBottom = choices[0].Y - 2
		for i, r := range choices {
			title := app.mimiChoiceTitle(petDlg.choices[i])
			paintMimiChatButton(p, r, fmt.Sprintf("%d %s", i+1, title), mimiChatChoiceBase+i)
		}
	}
	paintMimiScrollableReply(p, pickerRect{b.X + 16, replyY, b.W - 32, max(1, replyBottom-replyY)})
	r := petChatInput(w, h)
	studioBox(p, studioStyle, pickerRect{r.X - 6, r.Y - 4, r.W + 12, r.H + 6}, mimiBubbleInputColor())
	send := uiPick("送出", "发送", "Send", "送信")
	if _, working := mimiModelRequests[petDlg.h]; working {
		if b.W >= 300 {
			step := int(time.Now().UnixMilli()/140) % 3
			if !comicMotionAllowed() {
				step = 1
			}
			for i := 0; i < 3; i++ {
				c := mixComic(comicBlue, comicMint, 42)
				if i == step {
					c = comicMint
				}
				p.rounded(b.X+69+i*9, b.Y+14, 5, 5, 3, c)
			}
		}
		send = uiPick("停止", "停止", "Stop", "中止")
	}
	paintMimiChatButton(p, petChatSend(w, h), send, 2)
}

func paintMimiChatButton(p *Canvas, r pickerRect, label string, id int) {
	c := comicBlue
	if petDlg.hot == id {
		c = comicBlueHi
	}
	studioBox(p, studioStyle, r, mixComic(c, comicTrim, 70))
	studioBox(p, studioStyle, pickerRect{r.X + 1, r.Y + 1, r.W - 2, r.H - 2}, c)
	paintMimiChatLabel(p, r, label, id >= mimiChatChoiceBase)
}
