//go:build windows

package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var mimiAvatarPNG []byte
var mimiAvatarOnce sync.Once
var mimiAvatar wallBitmap

type mimiPanelRigCache struct {
	layer                     studioBuffer
	pixels                    []byte
	sprite, size, lift, blink int
	valid                     bool
	idleClip                  *mimiMotionClip
	idleTick                  int
	idleCursor                mimiMotionCursor
	idlePixels                []byte
}

var mimiPanelRig mimiPanelRigCache
var mimiSharedArtOnce sync.Once
var mimiSharedArt *mimiPetArt

func sharedMimiArt() *mimiPetArt {
	mimiSharedArtOnce.Do(func() {
		mimiAvatarOnce.Do(func() { mimiAvatar, _ = imagePixels(mimiAvatarPNG, false) })
		mimiSharedArt = newMimiPetArt(mimiAvatar)
	})
	return mimiSharedArt
}

func releaseMimiPortrait() {
	c := &mimiPanelRig
	c.layer.clear()
	*c = mimiPanelRigCache{}
}

func drawMimiPanelRig(p *Canvas, x, y, z int, m mimiMotion, railLarge ...bool) {
	// Fill a size-matched DIB by nearest-neighbor copying. Let Windows blend at
	// 1:1 only; its stretch filter should never soften the pixel art.
	c := &mimiPanelRig
	now := time.Now()
	idx := mimiPanelSprite(now)
	bank := mimiSprites.Load()
	src, crop := mimiFourPawNeutral(), mimiFourPawCrop
	target := pickerRect{z / 8, z / 12, z * 3 / 4, z * 7 / 8}
	if bank != nil && idx >= 0 && idx < len(bank.pixels) && len(bank.pixels[idx]) != 0 && idx != bank.black {
		src, crop, target = bank.pixels[idx], pickerRect{0, 0, petSize, petSize}, pickerRect{0, 0, z, z}
	}
	if len(railLarge) > 0 && railLarge[0] && (bank == nil || idx == bank.black || idx < 0) {
		target = pickerRect{z / 24, 0, z * 11 / 12, z}
	}
	if c.size != z || c.layer.dc == 0 {
		releaseMimiPortrait()
		surface, pixels := openFrameAtlas(p.HDC, z, z)
		if len(pixels) == 0 {
			return
		}
		c.layer, c.pixels, c.size = surface, unsafe.Slice((*byte)(unsafe.Pointer(&pixels[0])), len(pixels)*4), z
	}
	lift := clamp(m.lift, -3, 3)
	idle, tick := mimiCardPreviewFrame(now, idx)
	blink := 0
	if bank != nil && idx == bank.girl && m.blink > 0 && (app == nil || app.mimiPet.spriteStarted.IsZero()) {
		blink = clamp(m.blink, 0, 4)
	}
	if !c.valid || c.sprite != idx || c.lift != lift || blink != c.blink || idle != c.idleClip || tick != c.idleTick {
		if idle != nil {
			if len(c.idlePixels) == 0 {
				c.idlePixels = make([]byte, petSize*petSize*4)
			}
			if c.idleCursor.draw(idle, tick, c.idlePixels) {
				src = c.idlePixels
			}
		}
		c.idleClip, c.idleTick = idle, tick
		clear(c.pixels)
		target.Y -= lift
		if blink > 0 && idle == nil {
			warmMimiIdleArt()
			if len(c.idlePixels) == 0 {
				c.idlePixels = make([]byte, petSize*petSize*4)
			}
			if mimiPaintIdle(c.idlePixels, 1, 0, blink) {
				src = c.idlePixels
			}
		}
		mimiNearestSprite(c.pixels, z, z, target, src, crop)
		c.valid, c.sprite, c.lift, c.blink = len(src) != 0, idx, lift, blink
	}
	pPanelAlphaBlend.Call(p.HDC, signed(x), signed(y), uintptr(z), uintptr(z), c.layer.dc, 0, 0, uintptr(z), uintptr(z), 0x01ff0000)
}

func invalidateMimiRect(hwnd uintptr, r pickerRect) {
	if app != nil {
		if m := app.comic[hwnd]; m != nil {
			m.studio.pending = pickerRect{}
		}
	}
	q := struct{ Left, Top, Right, Bottom int32 }{int32(r.X - 6), int32(r.Y - 8), int32(r.X + r.W + 8), int32(r.Y + r.H + 55)}
	pInvalidateRect.Call(hwnd, uintptr(unsafe.Pointer(&q)), 0)
}
func paintMimiPortrait(p *Canvas, x, y, z int, m mimiMotion, roundedRail bool, railLarge ...bool) {
	if z < 20 {
		return
	}
	if roundedRail {
		radius := min(14, max(5, z/7))
		p.rounded(x-3, y-3, z+6, z+6, radius+3, mixComic(comicTrim, comicBase, 88))
		if saved, _, _ := pSaveDC.Call(p.HDC); saved != 0 {
			defer pRestoreDC.Call(p.HDC, signed(-1))
			if region, _, _ := pCreateRoundRectRgn.Call(signed(x), signed(y), signed(x+z), signed(y+z), uintptr(radius*2), uintptr(radius*2)); region != 0 {
				pExtSelectClipRgn.Call(p.HDC, region, 1)
				pDeleteObject.Call(region)
			}
		}
	} else {
		comicPanel(p, x-4, y-4, z+11, z+12, comicBase, comicTrim)
	}
	drawMimiPanelRig(p, x, y, z, m, railLarge...)
}

func absMimi(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func (a *Application) openMimiAssistant() {
	if a.webAddOpen {
		return
	}
	a.mimiOpen = true
	a.mimiMood(mimiHappy)
	if a.mimiEdit == 0 {
		inst, _, _ := pGetModuleHandle.Call(0)
		a.mimiEdit = makeChildEdit(a.hwnd, 0, 0, 200, 30, false, inst, "輸入咪咪指令")
		if a.mimiEdit == 0 {
			a.mimiOpen = false
			message(a.hwnd, "咪咪", "無法開啟輸入欄。")
			return
		}
		pPostMessage.Call(a.mimiEdit, WM_SETFONT, getFont(14, false), 1)
		pSendMessage.Call(a.mimiEdit, 0xc5, 420, 0)
		pSendMessage.Call(a.mimiEdit, 0x1501, 1, uintptr(unsafe.Pointer(str(uiText("例如：新增待辦 買牛奶")))))
	}
	a.layoutMimiAssistant()
	a.syncSelectorControls(a.hwnd, "_picker")
	pSetFocus.Call(a.mimiEdit)
	invalidate(a.hwnd)
}

var legacyMimiChoices []string

func (a *Application) closeMimiAssistant() {
	mimiCancelModel(a.hwnd)
	legacyMimiChoices = nil
	a.mimiOpen = false
	a.mimiLook = 0
	if a.mimiEdit != 0 {
		pShowWindow.Call(a.mimiEdit, SW_HIDE)
	}
	a.syncSelectorControls(a.hwnd, "_picker")
	pSetFocus.Call(a.hwnd)
	invalidate(a.hwnd)
}
func (a *Application) layoutMimiAssistant() {
	if !a.mimiOpen || a.mimiEdit == 0 {
		return
	}
	w, h := getClient(a.hwnd)
	r := mimiOverlay(w, h).input
	moveChildEdit(a.mimiEdit, r.X, r.Y, r.W, r.H)
	pShowWindow.Call(a.mimiEdit, SW_SHOW)
}
func (a *Application) mimiControls(w, h int) []selectorControl {
	g := mimiOverlay(w, h)
	labels := []string{"今日概覽", "下一件待辦", "專注 25 分"}
	out := make([]selectorControl, 0, 6)
	out = append(out, selectorControl{key: "mimi-avatar", name: "向咪咪打招呼", rect: g.avatar, focus: -1})
	for i, r := range g.quick {
		out = append(out, selectorControl{key: fmt.Sprintf("mimi-quick-%d", i), name: labels[i], rect: r, focus: -1})
	}
	out = append(out, selectorControl{key: "mimi-send", name: "執行咪咪指令", rect: g.send, focus: -1}, selectorControl{key: "mimi-close", name: "關閉咪咪工作台", rect: g.close, focus: -1})
	return out
}
func mimiSpeechBubble(p *Canvas, x, y, w, h int, fill, edge uintptr, tailLeft bool) {
	p.rounded(x+3, y+4, w, h, 12, comicInk)
	p.rounded(x, y, w, h, 12, edge)
	p.rounded(x+1, y+1, w-2, h-2, 12, fill)
	yy := y + 20
	for i := 0; i < 13; i++ {
		if tailLeft {
			p.line(x-i, yy+i/2, x+5, yy+i/2, fill, 1)
		} else {
			p.line(x+w-5, yy+i/2, x+w+i, yy+i/2, fill, 1)
		}
	}
	if tailLeft {
		p.line(x-12, yy+6, x, yy+15, edge, 1)
	} else {
		p.line(x+w+12, yy+6, x+w, yy+15, edge, 1)
	}
}

func (a *Application) paintMimiAssistant(p *Canvas) {
	g := mimiOverlay(p.W, p.H)
	r := g.frame
	comicPanel(p, r.X, r.Y, r.W, r.H, comicBase, comicTrim)
	p.text("咪咪工作台", r.X+18, r.Y+9, r.W-87, 37, 23, comicPaper, true, marketLeft)
	p.text("LOCAL DESK ASSISTANT  /  離線操作", r.X+19, r.Y+44, r.W-70, 19, 10, comicMint, true, marketLeft)
	av := g.avatar
	paintMimiPortrait(p, av.X, av.Y, av.W, a.mimiRig, false)
	status := []string{"咪咪在這裡", "正在聽你說", "正在處理…", "咪咪回覆中", "收到！", "再試一句？"}[a.mimiState]
	p.text(status, av.X, av.Y+av.H+8, av.W, 24, 12, comicMint, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	p.text("點我打招呼", av.X, av.Y+av.H+31, av.W, 19, 10, comicPaper, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	labels := []string{"今日概覽", "下一件待辦", "專注 25 分"}
	for i, q := range g.quick {
		button(p, q.X, q.Y, q.W, q.H, labels[i], false)
	}
	comicPanel(p, g.input.X-4, g.input.Y-2, g.input.W+9, g.input.H+7, cardAlt, comicTrim)
	button(p, g.send.X, g.send.Y, g.send.W, g.send.H, "送出", true)
	button(p, g.close.X, g.close.Y, g.close.W, g.close.H, "×", false)
	rr := g.result
	userW := rr.W * 88 / 100
	ux := rr.X + rr.W - userW
	mimiSpeechBubble(p, ux, rr.Y, userW, 43, cardAlt, comicTrim, false)
	said := a.mimiSaid
	if said == "" {
		said = uiText("試試「咪咪，待辦還有什麼？」")
	}
	p.text("你", ux+11, rr.Y+3, userW-22, 15, 10, comicMint, true, DT_RIGHT|DT_SINGLELINE)
	p.rawText(said, ux+11, rr.Y+18, userW-22, 21, 13, comicPaper, false, DT_RIGHT|DT_SINGLELINE|DT_END_ELLIPSIS)
	const speechPaper = 0xBFE5E9
	const speechInk = 0x212039
	botW := rr.W - 24
	mimiSpeechBubble(p, rr.X, rr.Y+53, botW, 84, speechPaper, 0x90C1C5, true)
	msg := a.mimiResult
	if msg == "" {
		msg = "嗨，我是咪咪。需要我開工具、記筆記，還是幫你計時？"
	}
	if a.mimiState == mimiThinking {
		msg = "收到，我來處理…"
	}
	p.text("咪咪  /  MIMI", rr.X+13, rr.Y+58, botW-26, 18, 11, speechInk, true, DT_LEFT|DT_SINGLELINE)
	p.text(msg, rr.X+13, rr.Y+79, botW-26, 49, 14, speechInk, false, DT_LEFT|0x10|DT_END_ELLIPSIS)
	p.text(uiPick("本機操作 · 可選問本機模型", "本机操作 · 可选问本机模型", "Local tools · optional local model", "ローカル操作・モデル任意"), g.input.X, r.Y+r.H-29, r.W-190, 21, 10, comicMint, true, marketLeft)
}
func (a *Application) clickMimiAssistant(x, y int) {
	w, h := getClient(a.hwnd)
	g := mimiOverlay(w, h)
	if g.avatar.contains(x, y) {
		a.queueMimiAction("你好")
		a.mimiSaid = uiPick("你好", "你好", "Hello", "こんにちは")
		return
	}
	for i, r := range g.quick {
		if r.contains(x, y) {
			a.queueMimiAction([]string{"今日概覽", "下一件待辦", "專注 25 分鐘"}[i])
			a.mimiSaid = uiText([]string{"今日概覽", "下一件待辦", "專注 25 分"}[i])
			return
		}
	}
	if g.close.contains(x, y) {
		a.closeMimiAssistant()
		return
	}
	if g.send.contains(x, y) {
		a.runMimiInput()
	}
}
func (a *Application) runMimiInput() {
	if !a.mimiOpen || a.mimiEdit == 0 {
		return
	}
	a.queueMimiAction(windowText(a.mimiEdit))
	pSetFocus.Call(a.mimiEdit)
}
func (a *Application) mimiOpenTool(id string) bool {
	if id == "report" {
		if !a.mimiOpenTool("gaming") {
			return false
		}
		hwnd := a.handles["gaming"]
		a.gameReportOpen = true
		a.setPanelSize(hwnd, "gaming", state.WidgetDetailSize["gaming"])
		invalidate(hwnd)
		return true
	}
	if id == "web_add" {
		a.closeMimiAssistant()
		a.showPickerFront()
		a.openAddWebsiteUI()
		return a.webAddOpen
	}
	view := ""
	if id == "market" {
		id, view = "stocks", "indices"
	} else if id == "stocks" {
		view = "stocks"
	}
	a.showWidget(id)
	hwnd := a.handles[id]
	if hwnd == 0 {
		return false
	}
	a.mimiRecallWidget(id, true)
	if view != "" && a.store.Snapshot().StockView != view {
		if a.store.Update(func(c *state.Config) { c.StockView = view }) == nil {
			a.stockPage = 0
			if a.stockEdit != 0 {
				pSetWindowText.Call(a.stockEdit, uintptr(unsafe.Pointer(str(""))))
			}
			a.layoutEditor(id, hwnd)
			c := a.store.Snapshot()
			a.fetchVisibleStocks(c)
			a.fetchChart(stockDisplaySymbol(c), c.StockChartRange)
			invalidate(hwnd)
		}
	}
	return true
}
func (a *Application) queueMimiAction(raw string) {
	if !a.mimiDue.IsZero() {
		return
	}
	a.mimiSaid = strings.TrimSpace(raw)
	if a.mimiSaid == "" {
		a.mimiSaid = "功能"
	}
	mimiCancelModel(a.hwnd)
	if question, ok := mimiModelQuestion(raw); ok {
		legacyMimiChoices = nil
		a.mimiMood(mimiSpeaking)
		a.mimiResult = mimiModelPrompt()
		if question != "" {
			if mimiStartModel(a.hwnd, question, func(result mimiModelReply) {
				if a.mimiOpen {
					a.mimiResult = mimiModelStatus(result)
					a.mimiMood(mimiSpeaking)
					invalidate(a.hwnd)
				}
			}) {
				a.mimiResult = mimiModelWaiting()
			} else {
				a.mimiResult = mimiModelStatus(mimiModelReply{err: errMimiModelDown})
			}
		}
		a.clearMimiInput(raw)
		invalidate(a.hwnd)
		return
	}
	a.mimiPending = raw
	a.mimiDue = time.Now().Add(125 * time.Millisecond)
	a.mimiMood(mimiThinking)
	invalidate(a.hwnd)
}
func (a *Application) runMimiAction(raw string) {
	q, normalized, social := mimiDialogueInput(raw, a.focusSeconds)
	a.mimiMood(mimiSpeaking)
	command, parseErr := parseMimiAction(normalized)
	isAppend := parseErr == nil && (command.kind == "note" || command.kind == "todo")
	desk := mimiDeskCommand(normalized)
	handled := true
	switch {
	case chatDoNotExecute(q) && !isAppend && desk.action != "noteFind":
		a.mimiResult = uiPick("好，不更動。", "好，不更动。", "Okay, no changes.", "了解、変更しないよ。")
	case desk.action != "":
		a.mimiResult = a.mimiDeskReply(desk, time.Now())
	case social == "" && chatSocial(normalized) == "clockNow":
		a.mimiResult = mimiChatClock(time.Now())
	case social == "" && chatSocial(normalized) == "dateNow":
		a.mimiResult = mimiChatDate(time.Now())
	case social == "" && chatSocial(normalized) == "agenda":
		a.mimiResult = a.mimiAgendaReply()
	case social == "" && chatSocial(normalized) == "focusLeft":
		a.mimiResult = a.mimiRemainingReply()
	default:
		handled = false
	}
	if handled {
		legacyMimiChoices = nil
		a.clearMimiInput(raw)
		invalidate(a.hwnd)
		return
	}
	if social != "" {
		legacyMimiChoices = nil
		switch social {
		case "greet":
			a.mimiResult = "喵！我在。要不要先看看你今天還有哪些待辦？"
			a.mimiMood(mimiHappy)
		case "thanks":
			a.mimiResult = "不客氣。下次要記東西，直接叫我就好。"
			a.mimiMood(mimiHappy)
		case "list":
			a.mimiResult = mimiPendingTodos(a.store.Snapshot())
		case "remaining":
			if a.focusSeconds <= 0 || a.focusPeriodSeconds <= 0 || (!a.focusRunning && a.focusSeconds == a.focusPeriodSeconds) {
				a.mimiResult = "目前沒有專注倒數。可以說「專注 25 分鐘」。"
			} else {
				phase := "暫停中"
				if a.focusRunning {
					phase = "倒數中"
				}
				a.mimiResult = fmt.Sprintf(uiText("%s，還有 %d:%02d。"), uiText(phase), a.focusSeconds/60, a.focusSeconds%60)
			}
		}
		a.clearMimiInput(raw)
		invalidate(a.hwnd)
		return
	}
	act, err := command, parseErr
	if i := chatOrdinal(q); i >= 0 && i < len(legacyMimiChoices) {
		act, err = mimiAction{kind: "open", arg: legacyMimiChoices[i]}, nil
	}
	if err != nil && chatTimerText(q) == "" && chatTimerText(normalized) == "" {
		ids := chatMatches(q)
		if len(ids) == 1 {
			act, err = mimiAction{kind: "open", arg: ids[0]}, nil
		} else if len(ids) > 1 {
			legacyMimiChoices = ids[:min(3, len(ids))]
			a.mimiResult = a.mimiToolChoicesText(legacyMimiChoices)
			a.clearMimiInput(raw)
			invalidate(a.hwnd)
			return
		}
	}
	legacyMimiChoices = nil
	if err != nil {
		a.mimiResult = uiText(err.Error())
		a.mimiMood(mimiUnsure)
		invalidate(a.hwnd)
		return
	}
	c := a.store.Snapshot()
	clear := true
	switch act.kind {
	case "help":
		a.mimiResult = mimiDeskHelp()
	case "today":
		a.mimiResult = mimiDaySummary(c, time.Now())
	case "next":
		i := nextTodoIndex(c.Todos)
		if i < 0 {
			a.mimiResult = "目前沒有未完成的待辦。"
		} else {
			a.mimiResult = fmt.Sprintf(uiText("下一件：%s"), c.Todos[i].Title)
		}
	case "open":
		if a.mimiOpenTool(act.arg) {
			a.mimiResult = mimiChatOpened(a.mimiToolTitle(act.arg))
		} else {
			a.mimiResult = "這個小工具沒能開啟。"
			clear = false
		}
	case "todo":
		c.Todos = append(c.Todos, state.Todo{Title: act.arg})
		if err := a.store.ReplaceConfig(c); err != nil {
			a.mimiResult = "沒有儲存成功，請重試。"
			clear = false
		} else {
			a.mimiResult = fmt.Sprintf(uiText("已新增待辦：%s"), act.arg)
		}
	case "note":
		if a.noteEdit != 0 {
			c.NoteText = windowText(a.noteEdit)
		}
		if c.NoteText != "" && !strings.HasSuffix(c.NoteText, "\n") {
			c.NoteText += "\r\n"
		}
		c.NoteText += act.arg
		if err := a.store.ReplaceConfig(c); err != nil {
			a.mimiResult = "筆記沒有儲存成功，請重試。"
			clear = false
		} else {
			if a.noteEdit != 0 {
				pSetWindowText.Call(a.noteEdit, uintptr(unsafe.Pointer(str(c.NoteText))))
			}
			a.noteDirty, a.notePending = false, false
			a.noteSaveError = ""
			a.mimiResult = "已加到隨手筆記，不會覆蓋原內容。"
		}
	case "focus":
		if a.mimiFocusInProgress() {
			a.mimiResult = "已有專注計時。我先保留原本的進度。"
			clear = false
			break
		}
		if !a.mimiOpenTool("focus") {
			a.mimiResult = "無法開啟專注計時。"
			clear = false
			break
		}
		a.focusBreak = false
		a.focusPeriodSeconds, a.focusSeconds = act.minutes*60, act.minutes*60
		a.toggleFocusTimer()
		a.mimiResult = fmt.Sprintf(uiText("開始 %d 分鐘專注。"), act.minutes)
	case "pause":
		if a.focusRunning {
			a.toggleFocusTimer()
			a.mimiResult = "已暫停專注，保留剩餘時間。"
		} else {
			a.mimiResult = "目前沒有進行中的計時。"
		}
	case "resume":
		if a.focusRunning {
			a.mimiResult = "專注正在倒數。"
		} else if a.focusSeconds <= 0 {
			a.mimiResult = "請先用「專注 25 分鐘」開始。"
		} else {
			a.toggleFocusTimer()
			a.mimiResult = "繼續專注倒數。"
		}
	}
	if clear {
		a.clearMimiInput(raw)
	} else {
		a.mimiMood(mimiUnsure)
	}
	invalidate(a.hwnd)
	for _, id := range []string{"todo", "note", "focus"} {
		if hwnd := a.handles[id]; hwnd != 0 {
			invalidate(hwnd)
		}
	}
}

func (a *Application) clearMimiInput(raw string) {
	if a.mimiEdit != 0 && windowText(a.mimiEdit) == raw {
		pSetWindowText.Call(a.mimiEdit, uintptr(unsafe.Pointer(str(""))))
	}
}

func (a *Application) mimiKey(hwnd, key uintptr) bool {
	if hwnd != a.hwnd && hwnd != a.mimiEdit && a.selectorByHandle(a.hwnd, hwnd) == nil {
		return false
	}
	switch key {
	case VK_ESCAPE:
		a.closeMimiAssistant()
		return true
	case vkEnter, vkSpace:
		if hwnd == a.mimiEdit && key == vkEnter {
			if todoIMEComposing(hwnd) {
				return false
			}
			a.runMimiInput()
			return true
		}
		if c := a.selectorByHandle(a.hwnd, hwnd); c != nil {
			g := c.spec.rect
			a.clickMimiAssistant(g.X+g.W/2, g.Y+g.H/2)
			return true
		}
	case vkTab:
		order := []uintptr{a.mimiEdit}
		for _, id := range []string{"mimi-send", "mimi-quick-0", "mimi-quick-1", "mimi-quick-2", "mimi-avatar", "mimi-close"} {
			if c := a.selectorNative.controls[a.hwnd][id]; c != nil && c.hwnd != 0 {
				order = append(order, c.hwnd)
			}
		}
		step := 1
		if shift, _, _ := pGetKeyState.Call(16); shift&0x8000 != 0 {
			step = -1
		}
		i := 0
		for j, h := range order {
			if hwnd == h {
				i = j
				break
			}
		}
		pSetFocus.Call(order[(i+step+len(order))%len(order)])
		invalidate(a.hwnd)
		return true
	}
	return false
}
