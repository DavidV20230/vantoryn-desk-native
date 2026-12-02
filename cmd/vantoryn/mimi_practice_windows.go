//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// Three concise steps on existing, explicitly chosen widgets, then farewell.
// The coach can be inline or an owned popup. Neither shades other apps.
const mimiPracticeClass = "VantorynMimiWidgetPracticeC158"
const practiceDone = 3

var practiceClassProc uintptr
var practiceActive *mimiWidgetPractice
var practiceGetOwner = user32.NewProc("GetWindow")

type mimiWidgetPractice struct {
	a                         *Application
	hwnd, parent, focusWidget uintptr
	anchor                    uintptr
	clip                      studioBuffer
	clipW, clipH              int
	opened                    []string
	step                      int
	layout, farewellScreen    pickerRect
	visible, detached         bool
}

func (g *mimiGuide) openLivePickerSelection(c state.Config) bool {
	var ids []string
	for _, id := range state.PickerOrder(c) {
		if id != "web_add" && state.PickerWidgetSelected(c, id) {
			ids = append(ids, id)
		}
	}
	return g.openPracticeWidgets(ids)
}

func (g *mimiGuide) openPracticeWidgets(ids []string) bool {
	a := g.a
	if !g.guideForeground() {
		return false
	}
	var opened []string
	for _, id := range practiceLaunchIDs(ids) {
		a.showWidget(id)
		if a.handles[id] != 0 {
			opened = append(opened, id)
			if len(opened) == 1 {
				a.hidePickerToWidgets()
			}
		}
	}
	if len(opened) == 0 {
		return true // nothing opened; do not hide the sole usable window.
	}
	pDestroyWindow.Call(g.h)
	a.hidePickerToWidgets()
	if practiceActive != nil {
		practiceActive.destroy(false)
	}
	if practiceClassProc == 0 {
		cb := syscall.NewCallback(mimiPracticeProc)
		if winClass(mimiPracticeClass, cb) != nil {
			return true
		}
		practiceClassProc = cb
	}
	p := &mimiWidgetPractice{a: a, opened: opened}
	practiceActive = p
	for _, id := range opened {
		h := a.handles[id]
		if p.canHost(id, h) && p.host(h, false) {
			p.focusWidget = h
			p.anchor = h
			pSetForegroundWindow.Call(h) // direct user Launch, not a timer.
			p.sync()
			invalidate(h)
			return true
		}
	}
	p.showDetached(p.preferredAnchor(), true)
	return true
}

func practiceLaunchIDs(ids []string) []string {
	out := []string{"dock"}
	seen := map[string]bool{"dock": true, "web_add": true}
	for _, id := range ids {
		if id != "" && !seen[id] {
			out = append(out, id)
			seen[id] = true
		}
	}
	return out
}

func (p *mimiWidgetPractice) canHost(id string, hwnd uintptr) bool {
	if hwnd == 0 || id == "dock" || id == "gaming" || state.IsWebID(id) || !guideHostVisible(hwnd) {
		return false
	}
	_, collapsed := p.a.dockStatus(id)
	if collapsed {
		return false
	}
	w, h := getClient(hwnd)
	cfg, _ := p.a.store.Widget(id)
	card := practiceLayout(w, h, p.step)
	return practiceReserveDetail(card, id, p.a.practiceWidgetHeader(id, w, h), h, cfg.Compact).H >= 50
}

func (p *mimiWidgetPractice) preferredAnchor() uintptr {
	if p.anchor != 0 && guideHostVisible(p.anchor) {
		return p.anchor
	}
	for _, id := range p.opened {
		if id != "dock" && guideHostVisible(p.a.handles[id]) {
			return p.a.handles[id]
		}
	}
	return p.a.handles["dock"]
}

func (p *mimiWidgetPractice) showDetached(anchor uintptr, activate bool) {
	if anchor == 0 || !p.host(p.a.widgetOwner, true) {
		p.destroy(false)
		return
	}
	p.anchor = anchor
	p.placeDetached()
	if activate {
		pShowWindow.Call(p.hwnd, SW_SHOW)
		p.visible = true
		pSetForegroundWindow.Call(p.hwnd)
		pSetFocus.Call(p.hwnd)
	}
	p.sync()
}

func (p *mimiWidgetPractice) showFarewell() {
	p.step = practiceDone
	// The selector preserves the display where this tour began after it hides.
	p.farewellScreen = guideMonitorRect(p.a.hwnd)
	if !p.host(p.a.widgetOwner, true) {
		p.destroy(false)
		return
	}
	p.setLayout(practiceDetachedRect(pickerRect{}, p.farewellScreen, practiceDone))
	pShowWindow.Call(p.hwnd, SW_SHOW)
	p.visible = true
	pSetForegroundWindow.Call(p.hwnd)
	pSetFocus.Call(p.hwnd)
}

func guideMonitorRect(hwnd uintptr) pickerRect {
	mon, _, _ := pMonitorFromWindow.Call(hwnd, MONITOR_DEFAULTTONEAREST)
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	r := workArea(hwnd)
	if mon != 0 {
		if ok, _, _ := pGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&info))); ok != 0 {
			r = info.Monitor
		}
	}
	return pickerRect{int(r.Left), int(r.Top), int(r.Right - r.Left), int(r.Bottom - r.Top)}
}

func (p *mimiWidgetPractice) host(parent uintptr, detached bool) bool {
	if p.parent == parent && p.hwnd != 0 && p.detached == detached {
		return true
	}
	p.releaseWindow()
	style, ex := uintptr(WS_CHILD|0x04000000), uintptr(0)
	if detached {
		style, ex = WS_POPUP, WS_EX_TOOLWINDOW
	}
	p.hwnd = makeWindow(mimiPracticeClass, uiPick("咪咪共同操作練習", "咪咪通用操作练习", "Mimi widget practice", "ミミとツール操作練習"),
		0, 0, 1, 1, ex, style, parent)
	if p.hwnd == 0 {
		return false
	}
	p.parent, p.detached = parent, detached
	p.layout = pickerRect{}
	pSetTimer.Call(p.hwnd, 1, 75, 0)
	return true
}

func practiceDetachedRect(anchor, work pickerRect, step int) pickerRect {
	w, h := 370, 168
	if step == practiceDone {
		w, h = min(650, work.W-16), min(294, work.H-16)
		if w < 190 || h < 70 {
			return pickerRect{}
		}
		return pickerRect{work.X + (work.W-w)/2, work.Y + (work.H-h)/2, w, h}
	}
	w, h = min(w, work.W-16), min(h, work.H-16)
	if w < 190 || h < 70 {
		return pickerRect{}
	}
	const gap = 12
	candidates := [...]pickerRect{
		{anchor.X + anchor.W + gap, anchor.Y, w, h}, {anchor.X - w - gap, anchor.Y, w, h},
		{anchor.X, anchor.Y + anchor.H + gap, w, h}, {anchor.X, anchor.Y - h - gap, w, h},
	}
	best := candidates[0]
	bestScore := int(^uint(0) >> 1)
	for i, r := range candidates {
		r.X = clamp(r.X, work.X+8, work.X+work.W-w-8)
		r.Y = clamp(r.Y, work.Y+8, work.Y+work.H-h-8)
		score := 10*guideArea(r, anchor) + absMimi(r.X-candidates[i].X) + absMimi(r.Y-candidates[i].Y) + i
		if score < bestScore {
			best, bestScore = r, score
		}
	}
	return best
}

func (p *mimiWidgetPractice) setLayout(r pickerRect) {
	if r == p.layout || r.W <= 0 || r.H <= 0 {
		return
	}
	p.layout = r
	z, flags := uintptr(0), uintptr(SWP_NOACTIVATE)
	if p.detached {
		z, flags = HWND_NOTOPMOST, flags|0x0200 // keep owner Z order unchanged.
	}
	pSetWindowPos.Call(p.hwnd, z, signed(r.X), signed(r.Y), uintptr(r.W), uintptr(r.H), flags)
	if rg, _, _ := pCreateRoundRectRgn.Call(0, 0, uintptr(r.W+1), uintptr(r.H+1), 24, 24); rg != 0 {
		if ok, _, _ := guideSetWindowRegion.Call(p.hwnd, rg, 1); ok == 0 {
			pDeleteObject.Call(rg)
		}
	}
	invalidate(p.hwnd)
}

func (p *mimiWidgetPractice) placeDetached() {
	q := getRect(p.anchor)
	w := workArea(p.anchor)
	p.setLayout(practiceDetachedRect(
		pickerRect{int(q.Left), int(q.Top), int(q.Right - q.Left), int(q.Bottom - q.Top)},
		pickerRect{int(w.Left), int(w.Top), int(w.Right - w.Left), int(w.Bottom - w.Top)},
		p.step))
}

func (p *mimiWidgetPractice) releaseWindow() {
	if h := p.hwnd; h != 0 {
		p.hwnd = 0
		pKillTimer.Call(h, 1)
		pDestroyWindow.Call(h)
	}
	p.clearPaintBuffer()
	p.parent, p.visible = 0, false
}

func (p *mimiWidgetPractice) destroy(finish bool) {
	if practiceActive == p {
		practiceActive = nil
	}
	p.releaseWindow()
	if p.focusWidget != 0 {
		invalidate(p.focusWidget)
	}
	if p.a.exiting {
		return
	}
	if finish {
		// Only an explicit end marks first-run onboarding seen. No widget
		// preference is changed by opening or completing the guide.
		_ = p.a.store.Update(func(c *state.Config) { c.WelcomeGuidePending = false })
	}
}

func practiceForeground(fg, widget uintptr) bool {
	for i := 0; i < 4 && fg != 0; i++ {
		if fg == widget {
			return true
		}
		fg, _, _ = practiceGetOwner.Call(fg, 4) // GW_OWNER, only an owned popup can belong to this widget.
	}
	return false
}

func practiceLayout(w, h, step int) pickerRect {
	if w < 175 || h < 108 {
		return pickerRect{}
	}
	ww, hh := min(352, w-20), min(133, h-55)
	if step == practiceDone {
		ww, hh = min(650, w-30), min(294, h-28)
		return pickerRect{(w - ww) / 2, (h - hh) / 2, ww, hh}
	}
	return pickerRect{(w - ww) / 2, 48, ww, hh}
}

func practiceButtons(w, h, step int) (pickerRect, pickerRect) {
	if step == practiceDone {
		return pickerRect{}, farewellLayout(w, h).done
	}
	wide := min(134, w/2-8)
	return pickerRect{10, h - 39, min(108, w/2-14), 32}, pickerRect{w - wide - 8, h - 39, wide, 32}
}

func (p *mimiWidgetPractice) sync() {
	if p.a.exiting {
		p.destroy(false)
		return
	}
	if p.step == practiceDone {
		return // Closing or moving another widget cannot reposition or hide the farewell.
	}
	fg, _, _ := getForegroundWindow.Call()
	ownFocus := p.detached && fg == p.hwnd
	var match uintptr
	for _, id := range p.opened {
		h := p.a.handles[id]
		if h == 0 || !practiceForeground(fg, h) {
			continue
		}
		ownFocus = true
		if p.step != practiceDone && p.canHost(id, h) {
			match = h
		}
	}
	anchor := p.preferredAnchor()
	if anchor == 0 {
		p.destroy(false)
		return
	}
	if match != 0 && (p.detached || p.parent != match) {
		old := p.focusWidget
		if p.host(match, false) {
			p.focusWidget, p.anchor = match, match
			if old != 0 {
				invalidate(old)
			}
			invalidate(match)
		}
	}
	if p.hwnd == 0 || (!p.detached && !p.canHost(p.a.windows[p.parent], p.parent)) {
		if !p.host(p.a.widgetOwner, true) {
			p.destroy(false)
			return
		}
		p.anchor = anchor
	}
	// Focus switching is not a dismissal. An inline card is safely clipped
	// by its widget; an owned popup stays in place without taking focus.
	show := ownFocus || p.visible
	if p.detached {
		p.placeDetached()
		show = show && p.layout.W > 0
	} else {
		w, h := getClient(p.parent)
		id := p.a.windows[p.parent]
		cfg, _ := p.a.store.Widget(id)
		r := practiceReserveDetail(practiceLayout(w, h, p.step), id, p.a.practiceWidgetHeader(id, w, h), h, cfg.Compact)
		if r.H >= 50 {
			p.setLayout(r)
		} else {
			show = false
		}
	}
	if show != p.visible {
		p.visible = show
		pShowWindow.Call(p.hwnd, uintptr(guideInt(show, 4, SW_HIDE)))
		if p.focusWidget != 0 {
			invalidate(p.focusWidget)
		}
	}
}

func (p *mimiWidgetPractice) next() {
	if p.step == practiceDone {
		p.destroy(true)
		return
	}
	p.step++
	if p.step == practiceDone {
		p.showFarewell()
		return
	}
	p.sync()
	invalidate(p.hwnd)
	if p.focusWidget != 0 {
		invalidate(p.focusWidget)
	}
}

func practiceCopy(page int) (title, body, short string) {
	switch page {
	case 1:
		return uiPick("縮小與還原", "缩小与还原", "Minimize and restore", "縮小と復元"), uiPick("按右上角的「－」收成圖示。點圖示回到原視窗，這一步會等你。", "点右上角的“－”收成图标。点图标回到原窗口，这一步会等你。", "Use the title-bar minus. Click the icon to restore; this step waits for you.", "右上の「－」でアイコンに。アイコンを押せば元に戻り、練習も続けられます。"), uiPick("「－」縮小，點圖示還原。", "“－”缩小，点图标还原。", "Minus hides; icon restores.", "「－」で縮小、アイコンで復元。")
	case 0:
		return uiPick("小圖示切換視窗層級", "窗口层级：上／中／下", "Floating, top and bottom", "通常、最前面と最背面"), uiPick("點右上角的小層級圖示，選「最上層／跟隨／最下層」。遊戲效能專家的「跟隨」會跟著遊戲。「×」只關這一個工具。", "点右上角的小层级图标，选“最上层／跟随／最下层”。游戏性能工具会跟随游戏。“×”只关闭这个工具。", "Click the small layer icon: Top, Follow or Bottom. In Game Performance, Follow tracks the game. × closes just this widget.", "右上の小さな階層アイコンで最前面・追従・最背面を選択。ゲーム性能はゲームに追従します。× はこのツールだけを閉じます。"), uiPick("小圖示：最上層／跟隨／最下層。", "右上角小图标可切换上／中／下。", "Layer icon: Top, Middle or Bottom.", "階層アイコン：上・中・下。")
	case 2:
		return uiPick("詳細檢視與移動", "详细视图与移动", "Detail view and moving", "詳細表示と移動"), uiPick("有「詳細」就能點開；往上移動不會立刻縮小。開啟貼邊自動收合時，支援的面板要拖到螢幕邊緣再放開才會收合。", "有“详细”就能点开；向上移动不会立即缩小。开启贴边自动收合时，支持的面板要拖到屏幕边缘再放开才会收合。", "Details opens a larger view when available. Drag up to move. With auto-dock on, a supported panel collapses on release at a screen edge.", "「詳細」で拡大。上へドラッグしても移動だけです。自動収納がオンなら、対応パネルを画面端で離すと縮小します。"), uiPick("「詳細」展開；往上拖只是移動。", "“详细”展开；向上拖只是移动。", "Details expands; drag up to move.", "「詳細」で拡大、上へドラッグで移動。")
	default:
		return uiPick("使用愉快", "使用愉快", "Enjoy your desktop", "楽しく使ってね"), uiPick("你挑的小工具會留在桌面。要重看，回到選擇器按「導覽」。", "你挑的小工具会留在桌面。要重看，回到选择器点“导览”。", "The widgets you opened stay on your desktop. Open Tour from the picker to revisit.", "開いたツールはそのままです。もう一度見るには選択画面の「案内」を押してください。"), uiPick("已開啟的小工具會留在桌面。", "已开启的小工具会留在桌面。", "Opened widgets stay on your desk.", "開いたツールはそのままです。")
	}
}

func (p *mimiWidgetPractice) paint(c *Canvas) {
	w, h := c.W, c.H
	ink, sub, accent, surface := dRGB(52, 33, 69), dRGB(85, 62, 106), dRGB(110, 65, 156), dRGB(251, 244, 255)
	c.fill(0, 0, w, h, dRGB(193, 156, 218))
	c.rounded(1, 1, w-2, h-2, 12, surface)
	l, r := practiceButtons(w, h, p.step)
	draw := func(v pickerRect, s string, on bool) {
		fill, fg := dRGB(239, 224, 248), ink
		if on {
			fill, fg = accent, dRGB(255, 250, 255)
		}
		c.rounded(v.X, v.Y, v.W, v.H, v.H/2, fill)
		c.fitLabel(s, pickerRect{v.X + 3, v.Y, v.W - 6, v.H}, 16, 9, fg, true, DT_CENTER)
	}
	cancel := uiPick("取消", "取消", "Cancel", "キャンセル")
	var advance string

	title, body, short := practiceCopy(p.step)
	if p.step != practiceDone && p.detached {
		prefix := uiPick("在有這個按鈕的小工具上試試。", "在有这个按钮的小工具上试试。", "Try this on widgets that show the control.", "このボタンがあるツールで試してね。")
		body = prefix + " " + body
	}
	if p.step == practiceDone {
		paintMimiFarewell(c, title)
		return
	} else {
		c.fitLabel(title, pickerRect{9, 3, w - 69, 20}, 15, 10, ink, true, DT_LEFT)
		counter := fmt.Sprintf("%d / %d", p.step+19, practiceDone+19)
		c.fitLabel(counter, pickerRect{w - 61, 4, 51, 18}, 12, 8, accent, true, DT_RIGHT)
		if h < 115 {
			body = short
		}
		paintGuideParagraph(c, body, pickerRect{10, 24, w - 20, max(12, h-64)}, 12, 9, sub)
		cancel = uiPick("結束練習", "结束练习", "End practice", "練習を終了")
		advance = uiPick("下一步", "下一步", "Next", "次へ")
	}
	if l.W > 0 {
		draw(l, cancel, false)
	}
	draw(r, advance, true)
}

func (p *mimiWidgetPractice) clearPaintBuffer() {
	p.clip.clear()
	p.clipW, p.clipH = 0, 0
}

func (p *mimiWidgetPractice) paintBuffered(dc uintptr, w, h int) {
	// Detached practice reuses its native window for the larger farewell.
	// studioBuffer.open retains any existing bitmap, so never use the
	// small practice bitmap to paint and present the farewell client.
	if p.clipW != w || p.clipH != h {
		p.clearPaintBuffer()
	}
	if !p.clip.open(dc, w, h) {
		p.paint(&Canvas{HDC: dc, W: w, H: h})
		return
	}
	p.clipW, p.clipH = w, h
	p.paint(&Canvas{HDC: p.clip.dc, W: w, H: h})
	pBitBlt.Call(dc, 0, 0, uintptr(w), uintptr(h), p.clip.dc, 0, 0, SRCCOPY)
}

func mimiPracticeProc(h, m, w, l uintptr) uintptr {
	p := practiceActive
	if p == nil || p.hwnd != h {
		return callDefault(h, uint32(m), w, l)
	}
	switch m {
	case WM_PAINT:
		var ps PAINTSTRUCT
		dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			ww, hh := getClient(h)
			if ww > 0 && hh > 0 {
				p.paintBuffered(dc, ww, hh)
			}
		}
		pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_TIMER:
		p.sync()
		return 0
	case WM_LBUTTONUP:
		x, y := LOWORD(l), HIWORD(l)
		ww, hh := getClient(h)
		prev, next := practiceButtons(ww, hh, p.step)
		if next.contains(x, y) {
			p.next()
			return 0
		}
		if p.step != practiceDone && prev.contains(x, y) {
			p.destroy(true)
			return 0
		}

		return 0
	case WM_KEYDOWN:
		if w == VK_ESCAPE {
			p.destroy(true)
			return 0
		}
		if w == vkEnter {
			p.next()
			return 0
		}

		return 0
	case WM_DESTROY:
		pKillTimer.Call(h, 1)
		p.hwnd, p.parent = 0, 0
		p.clearPaintBuffer()
		pPostMessage.Call(p.a.hwnd, guideResumePracticeMessage, 0, 0)
		return 0
	}
	return callDefault(h, uint32(m), w, l)
}

func practiceControlBox(id string, headerW, h, step int, compact, collapsed bool) pickerRect {
	if collapsed {
		return pickerRect{3, 3, edgeTabW - 6, edgeTabH - 6}
	}
	switch step {
	case 0:
		return pickerRect{headerW - 119, 14, 30, 27}
	case 1:
		return pickerRect{headerW - 83, 14, 30, 27}
	case 2:
		if !compact {
			if smallPanel(id, headerW, h) {
				_, r := smallActions(headerW, h)
				return r
			}
			if r := smallPanelButton(id, headerW, h); r.W > 0 {
				return r
			}
		}
		return pickerRect{11, 12, max(0, headerW-144), 28} // real draggable title region.
	}
	return pickerRect{}
}

func practiceReserveDetail(card pickerRect, id string, header, h int, compact bool) pickerRect {
	if card.W == 0 || compact || !smallPanel(id, header, h) {
		return card
	}
	_, detail := smallActions(header, h)
	if guideArea(card, detail) > 0 {
		card.H = max(0, min(card.H, detail.Y-card.Y-4))
	}
	return card
}

func (a *Application) practiceWidgetHeader(id string, w, h int) int {
	if a.widgetDocumentHeight(id, w, h) > h && a.widgetDocumentHeight(id, max(80, w-widgetScrollbarGutter), h) > h {
		return max(80, w-widgetScrollbarGutter)
	}
	return w
}

func (a *Application) paintWidgetPracticeFocus(c *Canvas, hwnd uintptr) {
	p := practiceActive
	if p == nil || p.a != a || p.focusWidget != hwnd || p.step < 0 || p.step == practiceDone {
		return
	}
	fg, _, _ := getForegroundWindow.Call()
	if !practiceForeground(fg, hwnd) {
		return
	}
	id := a.windows[hwnd]
	cfg, _ := a.store.Widget(id)
	_, collapsed := a.dockStatus(id)
	header := a.practiceWidgetHeader(id, c.W, c.H)
	r := intersectComicRect(practiceControlBox(id, header, c.H, p.step, cfg.Compact, collapsed), pickerRect{1, 1, c.W - 2, c.H - 2})
	if r.W < 5 || r.H < 5 {
		return
	}
	ink := dRGB(244, 197, 255)
	x, y, u, v := r.X, r.Y, r.X+r.W-1, r.Y+r.H-1
	// Corner ticks don't change click targets or hide the native controls.
	d := min(7, min(r.W, r.H)/3)
	for _, q := range [][4]int{{x, y, 1, 1}, {u, y, -1, 1}, {x, v, 1, -1}, {u, v, -1, -1}} {
		c.line(q[0], q[1], q[0]+q[2]*d, q[1], ink, 2)
		c.line(q[0], q[1], q[0], q[1]+q[3]*d, ink, 2)
	}
}
