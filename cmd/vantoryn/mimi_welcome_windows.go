//go:build windows

package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

const guideSteps = 5
const guideClass = "VantorynMimiWelcomeC130"
const mimiStartupGuideMessage = 0x8000 + 0x4a2
const guideSettleMessage = 0x8000 + 0x4a1 // refresh the visual overlay after changing page

var guideCallback, guideButtonCallback uintptr
var guideNativeFocus = user32.NewProc("GetFocus")
var guideSetWindowRegion = user32.NewProc("SetWindowRgn")
var guide *mimiGuide

type guideText [4]string

func (s guideText) text() string { return uiPick(s[0], s[1], s[2], s[3]) }

type guideCopy struct{ title, body, tip guideText }

var guidePages = [guideSteps]guideCopy{
	{guideText{"嗨，我是咪咪！", "嗨，我是咪咪！", "Hi, I’m Mimi!", "こんにちは、ミミだよ！"},
		guideText{"我會帶你認識 Vantoryn Desk。把常用工具搬上桌面，其他的等需要再開。", "我会带你认识 Vantoryn Desk。把常用工具放到桌面，其他的需要时再打开。", "Let’s set up Vantoryn Desk. Keep your go-to tools on the desktop and open the rest when you need them.", "Vantoryn Desk を案内するね。よく使うツールをデスクトップへ。残りは必要なときに開けば大丈夫。"},
		guideText{"隨時跳過，也能按 F1 重看。", "随时跳过，也能按 F1 重看。", "Skip whenever you like. Press F1 to come back.", "いつでもスキップできるよ。F1 でまた見られるよ。"}},
	{guideText{"挑一張工具卡", "选一张工具卡", "Pick a widget", "ツールを選ぼう"},
		guideText{"在主畫面勾選工具卡，再按「開啟已選」。先在這裡玩玩看，不會動到桌面。", "在主界面勾选工具卡，再点“打开所选”。先在这里试试，不会改动桌面。", "Select a widget card, then choose Open selected. This practice won’t change your desktop.", "カードにチェックを入れて「選択したツールを開く」。ここで練習しても、デスクトップは変わらないよ。"},
		guideText{"試試看：先按筆記，再按開啟。", "试试看：先点笔记，再点打开。", "Try it: select Notes, then open it.", "試してみよう。メモを選んでから、開いてね。"}},
	{guideText{"桌面留一點空間", "给桌面留点空间", "Make room on your desk", "デスクトップをすっきり"},
		guideText{"按小工具的縮小鈕，可收成圖示；點圖示就展開。部分小工具也有精簡面板。", "点小工具的缩小按钮可收成图标，点图标即可展开。部分小工具也有迷你面板。", "Collapse a widget to an icon and click the icon to restore it. Some tools also offer a compact panel.", "ツールをアイコンに縮小し、アイコンをクリックして戻せるよ。コンパクト表示があるツールもあるよ。"},
		guideText{"有時想保留資訊，有時只想留一個圖示。", "有时想保留信息，有时只想留一个图标。", "Keep the info you need, or clear space with an icon.", "見たい情報を残したり、アイコンにして場所を空けたりできるよ。"}},
	{guideText{"換成你的風格", "换成你的风格", "Make it yours", "自分のスタイルに"},
		guideText{"在「主題與背景」整套更換，或自由搭配按鈕和背景。語言可以另外切，跟你住哪裡無關。", "在“主题与背景”整套更换，或自由搭配按钮和背景。语言可以单独切换，和所在地区无关。", "Use Themes & Backgrounds to switch the whole look or mix buttons and backgrounds. Language is separate from your region.", "「テーマと背景」で全体を変えたり、ボタンと背景を組み合わせたりできるよ。表示言語は地域とは別に選べるよ。"},
		guideText{"下方只預覽配色，不會修改你的主題。", "下方只预览配色，不会更改你的主题。", "The preview below won’t change your theme.", "下の配色プレビューで、実際のテーマは変わらないよ。"}},
	{guideText{"接下來，交給你了", "接下来，交给你了", "Your desk is ready", "これで準備完了"},
		guideText{"點主畫面的咪咪可以叫我到桌面；對我按右鍵，就有聊天和操作說明。按 F1 或「導覽」可重看。", "点主界面的咪咪可叫我到桌面；右键点我可以聊天或看操作说明。按 F1 或“导览”可以重看。", "Click Mimi on the main window to bring me to your desktop. Right-click me to chat or see controls. F1 reopens this tour.", "メイン画面のミミを押すとデスクに呼べるよ。右クリックで会話や操作ガイド。F1 でこの案内をもう一度見られるよ。"},
		guideText{"入門配置：控制中心、時鐘、天氣、待辦、筆記、專注。", "入门布局：控制中心、时钟、天气、待办、笔记、专注。", "Starter layout: Control Center, Clock, Weather, To-dos, Notes and Focus.", "入門レイアウト：操作センター、時計、天気、タスク、メモ、集中タイマー。"}},
}

const (
	guideSkip = 1
	guideBack = 2
	guideNext = 3
	guideTry  = 4
	guideTry2 = 5
)

type guideRects struct {
	main, hero, title, body, tip, practice pickerRect
	b                                      [6]pickerRect
}

func guideLayout(w, h int) guideRects {
	m := clamp(w/30, 12, 24)
	gap := max(9, m/2)
	heroW := clamp(w/4, 86, 180)
	x := m + heroW + gap
	tw := w - x - m
	r := guideRects{main: pickerRect{m, 64, w - 2*m, h - 125}, hero: pickerRect{m + 10, 93, heroW - 20, heroW - 20}, title: pickerRect{x + 12, 78, tw - 24, 38}, body: pickerRect{x + 12, 122, tw - 24, min(98, h-281)}, practice: pickerRect{x + 12, h - 149, tw - 24, 44}, tip: pickerRect{x + 12, h - 102, tw - 24, 37}}
	r.b[guideSkip] = pickerRect{m, h - 49, clamp(w/5, 78, 146), 33}
	r.b[guideNext] = pickerRect{w - m - clamp(w/5, 90, 150), h - 49, clamp(w/5, 90, 150), 33}
	n := clamp(w/7, 63, 110)
	r.b[guideBack] = pickerRect{r.b[guideNext].X - n - 8, h - 49, n, 33}
	r.b[guideTry] = pickerRect{r.practice.X, r.practice.Y, r.practice.W, 32}
	r.b[guideTry2] = r.b[guideTry]
	r.b[guideTry].W = (r.practice.W - gap) / 2
	r.b[guideTry2].X = r.b[guideTry].X + r.b[guideTry].W + gap
	r.b[guideTry2].W = r.practice.W - r.b[guideTry].W - gap
	return r
}

type mimiGuide struct {
	clock                                *mimiFrameClock
	spot                                 *guideSpotlight
	art, spotSurface                     studioBuffer
	artPix                               []uint32
	spotSurfaceW, spotSurfaceH           int
	greetCursor                          mimiMotionCursor
	greetTick                            int
	a                                    *Application
	h                                    uintptr
	b                                    [6]uintptr
	controlSize                          [6]pickerRect
	controlLabel                         [6]string
	controlVisible                       [6]bool
	settleQueued                         bool
	step                                 int
	started                              time.Time
	pose                                 mimiMotion
	selected, open, collapsed, alternate bool
}

func guideName() string {
	return uiPick("咪咪帶路", "咪咪带路", "Meet Mimi", "ミミの案内")
}
func guideFreshSelection(c *state.Config) {
	for id, v := range c.Widgets {
		v.Visible = id == "dock"
		c.Widgets[id] = v
	}
}

func guideStarter(c *state.Config) {
	for _, id := range state.PickerOrder(*c) {
		if state.IsWebID(id) || id == "web_add" {
			continue
		}
		v, ok := c.Widgets[id]
		if !ok {
			continue
		}
		switch id {
		case "dock", "clock", "weather", "todo", "note", "focus":
			v.Visible = true
		default:
			v.Visible = false
		}
		c.Widgets[id] = v
	}
}
func (a *Application) showMimiGuide() {
	if a.exiting || a.hwnd == 0 {
		return
	}
	if guide != nil {
		if guide.spot != nil {
			guide.syncSpotlight(time.Now())
		} else {
			pSetForegroundWindow.Call(guide.h)
		}
		return
	}
	if a.windows[a.hwnd] == "_picker" {
		if visible, _, _ := guideWindowVisible.Call(a.hwnd); visible == 0 {
			a.revealPicker(false)
		}
	}
	if guideCallback == 0 {
		cb := syscall.NewCallback(guideProc)
		if winClass(guideClass, cb) != nil {
			return
		}
		guideCallback = cb
	}
	wa := workArea(a.hwnd)
	w, h := min(720, int(wa.Right-wa.Left)-28), min(440, int(wa.Bottom-wa.Top)-28)
	// Keep essential controls reachable on compact work areas without truncating.
	if w < 430 || h < 360 {
		return
	}
	x, y := int(wa.Left)+(int(wa.Right-wa.Left)-w)/2, int(wa.Top)+(int(wa.Bottom-wa.Top)-h)/2
	g := &mimiGuide{a: a, started: time.Now()}
	inPicker := a.windows[a.hwnd] == "_picker"
	ex, style := uintptr(WS_EX_TOOLWINDOW), uintptr(WS_POPUP|WS_CLIPCHILDREN)
	if inPicker {
		x, y = 0, 0
		ex, style = 0, WS_CHILD|0x04000000 /* WS_CLIPSIBLINGS */
	}
	hnd := makeWindow(guideClass, guideName(), x, y, w, h, ex, style, a.hwnd)
	if hnd == 0 {
		return
	}
	g.h = hnd
	guide = g
	g.initSpotlight()
	setRounded(hnd, w, h)
	inst, _, _ := pGetModuleHandle.Call(0)
	if g.spot != nil && guideButtonCallback == 0 {
		guideButtonCallback = syscall.NewCallback(guideButtonProc)
	}
	for i := guideSkip; i <= guideTry2; i++ {
		b, _, _ := pCreateWindow.Call(0, uintptr(unsafe.Pointer(str("BUTTON"))), uintptr(unsafe.Pointer(str(""))), 0x4001000b, 0, 0, 1, 1, hnd, uintptr(i), inst, 0)
		if b == 0 {
			pDestroyWindow.Call(hnd)
			return
		}
		g.b[i] = b
		if g.spot != nil {
			pSetSelectorSubclass.Call(b, guideButtonCallback, 2, hnd)
		}
	}
	if g.spot != nil {
		g.syncSpotlight(time.Now())
		g.refresh()
		if g.spot.active {
			pSetFocus.Call(g.b[guideNext])
		}
		g.clock = newMimiFrameClock(hnd, mimiSuspendedFrame)
		warmMimiApproved()
	} else {
		g.refresh()
		pShowWindow.Call(hnd, SW_SHOW)
		pSetForegroundWindow.Call(hnd)
		pSetFocus.Call(g.b[guideNext])
		pSetTimer.Call(hnd, 1, 33, 0)
	}
}
func (g *mimiGuide) label(id int) string {
	if g.spot != nil {
		return g.focusLabel(id)
	}
	switch id {
	case guideSkip:
		return uiPick("跳過導覽", "跳过导览", "Skip tour", "スキップ")
	case guideBack:
		if g.step > 0 {
			return uiPick("上一步", "上一步", "Back", "戻る")
		}
	case guideNext:
		if g.step == 0 {
			return uiPick("開始導覽", "开始导览", "Start tour", "案内を始める")
		}
		if g.step == guideSteps-1 {
			return uiPick("開始使用", "开始使用", "Done", "完了")
		}
		return uiPick("下一步", "下一步", "Next", "次へ")
	case guideTry:
		switch g.step {
		case 1:
			if g.selected {
				return uiPick("✓ 筆記", "✓ 笔记", "✓ Notes", "✓ メモ")
			}
			return uiPick("＋ 筆記", "＋ 笔记", "+ Notes", "＋ メモ")
		case 2:
			if g.collapsed {
				return uiPick("點圖示展開", "点图标展开", "Restore widget", "元に戻す")
			}
			return uiPick("縮成圖示", "缩成图标", "Collapse to icon", "アイコンに縮小")
		case 3:
			return uiPick("切換配色預覽", "切换配色预览", "Switch preview colors", "配色を試す")
		case 4:
			return uiPick("套用入門配置", "应用入门布局", "Use starter layout", "入門レイアウトを使う")
		}
	case guideTry2:
		if g.step == 1 {
			return uiPick("開啟已選", "打开所选", "Open selected", "選択したツールを開く")
		}
	}
	return ""
}

// Windows clips owned buttons to the same pill as our paint. Besides removing
// square focus corners, an empty corner no longer captures a pointer click.
func guidePillRegion(h uintptr, w, height int) {
	if h == 0 || w < 2 || height < 2 {
		return
	}
	d := min(w, height)
	region, _, _ := pCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(height+1), uintptr(d), uintptr(d))
	if region != 0 {
		if ok, _, _ := guideSetWindowRegion.Call(h, region, 0); ok == 0 {
			pDeleteObject.Call(region)
		}
	}
}

func (g *mimiGuide) queueSpotlight() {
	if g.spot == nil || g.settleQueued {
		return
	}
	ok, _, _ := pPostMessage.Call(g.h, guideSettleMessage, 0, 0)
	if ok != 0 {
		g.settleQueued = true
	} else {
		g.syncSpotlight(time.Now())
	}
}

func (g *mimiGuide) refresh() {
	w, h := getClient(g.h)
	r := g.guideRects(w, h)
	for i := guideSkip; i <= guideTry2; i++ {
		ctrl, t := g.b[i], g.label(i)
		v := r.b[i]
		if i == guideTry && (g.spot != nil || g.step != 1) {
			v.W = r.practice.W
		}
		if old := g.controlSize[i]; old != v {
			pMoveWindow.Call(ctrl, signed(v.X), signed(v.Y), uintptr(v.W), uintptr(v.H), 0)
			if old.W != v.W || old.H != v.H {
				guidePillRegion(ctrl, v.W, v.H)
			}
			g.controlSize[i] = v
		}
		if g.controlLabel[i] != t {
			pSetWindowText.Call(ctrl, uintptr(unsafe.Pointer(str(t))))
			g.controlLabel[i] = t
		}
		if g.controlVisible[i] != (t != "") {
			pShowWindow.Call(ctrl, uintptr(guideInt(t != "", SW_SHOW, 0)))
			g.controlVisible[i] = t != ""
		}
		if t != "" && i == guideTry2 {
			guideEnableWindow.Call(ctrl, uintptr(guideInt(g.selected, 1, 0)))
		}
	}
	cap := fmt.Sprintf("%s · %d/%d · %s", guideName(), g.step+1, g.totalPages(), g.guidePage().title.text())
	pSetWindowText.Call(g.h, uintptr(unsafe.Pointer(str(cap))))
	invalidate(g.h)
}
func (g *mimiGuide) close(apply bool) {
	firstRun := g.a.store.Snapshot().WelcomeGuidePending && g.spot != nil
	if err := g.a.store.Update(func(c *state.Config) {
		c.WelcomeGuidePending = false
		if apply {
			guideStarter(c)
		}
	}); err != nil {
		message(g.h, guideName(), uiPick("無法儲存導覽設定，請再試一次。", "无法保存导览设置，请重试。", "Could not save tour settings. Please try again.", "案内設定を保存できませんでした。もう一度お試しください。"))
		return
	}
	a := g.a
	pDestroyWindow.Call(g.h)
	if !a.exiting {
		if firstRun && a.handles["dock"] == 0 {
			a.showWidget("dock")
			a.revealPicker(true)
		}
		a.syncSelectorControls(a.hwnd, "_picker")
		invalidate(a.hwnd)
		pSetFocus.Call(a.hwnd)
	}
}
func (g *mimiGuide) action(id int) {
	if g.label(id) == "" {
		return
	}
	if g.spot != nil {
		g.focusAction(id)
		return
	}
	switch id {
	case guideSkip:
		g.close(false)
		return
	case guideNext:
		if g.step == guideSteps-1 {
			g.close(false)
			return
		}
		g.step++
		g.started = time.Now()
	case guideBack:
		g.step--
		g.started = time.Now()
	case guideTry:
		switch g.step {
		case 1:
			g.selected = !g.selected
			if !g.selected {
				g.open = false
			}
		case 2:
			g.collapsed = !g.collapsed
		case 3:
			g.alternate = !g.alternate
		case 4:
			g.close(true)
			return
		}
	case guideTry2:
		if g.selected {
			g.open = true
		}
	}
	g.syncSpotlight(time.Now())
	g.refresh()
	f, _, _ := guideNativeFocus.Call()
	for i, b := range g.b {
		if i > 0 && f == b && (g.label(i) == "" || i == guideTry2 && !g.selected) {
			pSetFocus.Call(g.b[guideNext])
			break
		}
	}
}

func guideIntercept(m MSG) bool {
	g := guide
	if g == nil || m.Message != WM_KEYDOWN {
		return false
	}
	isHere := m.Hwnd == g.h
	for i := guideSkip; i <= guideTry2; i++ {
		isHere = isHere || m.Hwnd == g.b[i]
	}
	inPicker := g.spot != nil && g.spot.active && (m.Hwnd == g.a.hwnd || g.a.selectorByHandle(g.a.hwnd, m.Hwnd) != nil)
	if inPicker && !isHere && g.a.guideAllowsSelection() && m.WParam != VK_ESCAPE {
		return false
	}
	if !isHere && !inPicker {
		return false
	}
	if m.WParam == VK_ESCAPE {
		g.close(false)
		return true
	}
	if m.WParam == vkTab {
		order := []int{guideTry, guideTry2, guideSkip, guideBack, guideNext}
		var tabs []uintptr
		for _, i := range order {
			if g.label(i) != "" && (i != guideTry2 || g.selected) {
				tabs = append(tabs, g.b[i])
			}
		}
		if len(tabs) == 0 {
			return false
		}
		if g.a.guideAllowsSelection() && isHere {
			pSetFocus.Call(g.a.hwnd)
			return true
		}
		where := 0
		for i, b := range tabs {
			if b == m.Hwnd {
				where = i
				break
			}
		}
		dir := 1
		if raw, _, _ := pGetKeyState.Call(vkShift); int16(raw) < 0 {
			dir = -1
		}
		pSetFocus.Call(tabs[(where+dir+len(tabs))%len(tabs)])
		return true
	}
	if m.WParam == vkEnter {
		for i := guideSkip; i <= guideTry2; i++ {
			if m.Hwnd == g.b[i] {
				g.action(i)
				return true
			}
		}
	}
	// A focus return to the selector after Alt+Tab must not activate a
	// dimmed widget via Enter/Space. Tab moves into the tour first.
	return inPicker
}

// Native BUTTON still owns input, focus, labels and accessible controls.
// All visual state is composited in the bubble, not asynchronously painted by
// BUTTON below the new child window.
func guideButtonProc(h, msg, w, l, subID, bubble uintptr) uintptr {
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		pValidateSelector.Call(h, 0)
		return 0
	case 0x317, 0x318: // WM_PRINT, WM_PRINTCLIENT
		return 0
	}
	r, _, _ := pDefSelectorSubclass.Call(h, msg, w, l)
	switch msg {
	case WM_SETFOCUS, WM_KILLFOCUS, WM_LBUTTONDOWN, WM_LBUTTONUP, WM_KEYDOWN, 0x0101, 0x00f3, 0x000a:
		invalidate(bubble)
	}
	return r
}
func guideProc(h, msg, w, l uintptr) uintptr {
	g := guide
	if g == nil || g.h != h {
		return callDefault(h, uint32(msg), w, l)
	}
	switch msg {
	case WM_PAINT:
		var ps PAINTSTRUCT
		dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			ww, hh := getClient(h)
			if g.spot != nil && (g.spotSurfaceW != ww || g.spotSurfaceH != hh) {
				g.spotSurface.clear()
				g.spotSurfaceW, g.spotSurfaceH = ww, hh
			}
			if g.spot != nil && g.spotSurface.open(dc, ww, hh) {
				g.paint(&Canvas{HDC: g.spotSurface.dc, W: ww, H: hh})
				pBitBlt.Call(dc, 0, 0, uintptr(ww), uintptr(hh), g.spotSurface.dc, 0, 0, SRCCOPY)
			} else {
				g.paint(&Canvas{HDC: dc, W: ww, H: hh})
			}
		}
		pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_ERASEBKGND:
		return 1
	case guideSettleMessage:
		g.settleQueued = false
		g.syncSpotlight(time.Now())
		return 0
	case mimiFrameMessage:
		if g.spot != nil && g.clock.consume(w) {
			g.syncSpotlight(time.Now())
		}
		return 0
	case WM_TIMER:
		now := time.Now()
		if g.spot != nil {
			g.syncSpotlight(now)
			return 0
		}
		pose := mimiLivePose(now, g.started, guideInt(now.Sub(g.started) < 2200*time.Millisecond, mimiHappy, mimiIdle), 0, comicMotionAllowed())
		_, tick := g.greetingFrame(now)
		if g.pose != pose || tick != g.greetTick {
			g.pose = pose
			g.greetTick = tick
			w0, h0 := getClient(h)
			invalidateMimiRect(h, guideLayout(w0, h0).hero)
		}
		return 0
	case WM_COMMAND:
		if HIWORD(w) == 0 {
			g.action(LOWORD(w))
			return 0
		}
	case 0x002b: // Owner-drawn native BUTTON: keeps its accessible name and keyboard action.
		if g.spot != nil {
			// Paint child button visuals with the rest of the bubble. Otherwise
			// a selector repaint between moving HWNDs and WM_DRAWITEM can leave
			// a pill-shaped hole until every individual child is repainted.
			invalidate(h)
			return 1
		}
		if l != 0 {
			q := (*popupDrawItem)(unsafe.Pointer(l))
			id := int(w)
			if id >= guideSkip && id <= guideTry2 {
				g.paintButton(&Canvas{HDC: q.dc}, pickerRect{int(q.rect.Left), int(q.rect.Top), int(q.rect.Right - q.rect.Left), int(q.rect.Bottom - q.rect.Top)}, id, q.flags)
				return 1
			}
		}
	case WM_CLOSE:
		g.close(false)
		return 0
	case WM_DESTROY:
		stopMimiFrameClock(&g.clock)
		pKillTimer.Call(h, 1)
		g.art.clear()
		g.spotSurface.clear()
		if g.spot != nil {
			g.a.pickerGridHidden = g.spot.oldHidden
			g.a.pickerScroll = g.spot.oldScroll
			g.a.pickerLeftScroll = g.spot.oldLeft
			g.spot.sprite.clear()
			g.spot.shade.clear()
			invalidate(g.a.hwnd)
		}
		guide = nil
		return 0
	}
	return callDefault(h, uint32(msg), w, l)
}

// Warm printed guide palette with a separate preview card and real font layout.
func (g *mimiGuide) paint(p *Canvas) {
	if g.spot != nil {
		g.paintSpotBubble(p)
		for i := guideSkip; i <= guideTry2; i++ {
			if !g.controlVisible[i] {
				continue
			}
			btn := g.b[i]
			flags := uint32(0)
			st, _, _ := pSendMessage.Call(btn, 0x00f2, 0, 0) // BM_GETSTATE
			if st&4 != 0 {                                   // BST_PUSHED
				flags |= 1
			}
			if f, _, _ := guideNativeFocus.Call(); f == btn {
				flags |= 16
			}
			if i == guideTry2 && !g.selected {
				flags |= 4
			}
			g.paintButton(p, g.controlSize[i], i, flags)
		}
		return
	}
	w, h := p.W, p.H
	r := g.guideRects(w, h)
	base := dRGB(23, 20, 37)
	paper := dRGB(247, 238, 253)
	sub := dRGB(213, 198, 232)
	accent := dRGB(216, 166, 255)
	panel := dRGB(46, 35, 62)
	p.fill(0, 0, w, h, base)
	p.fitLabel(guideName(), pickerRect{r.main.X, 16, w / 2, 26}, 18, 11, paper, true, DT_LEFT)
	counter := fmt.Sprintf("%02d / %02d", g.step+1, guideSteps)
	p.fitLabel(counter, pickerRect{w - 105, 15, 82, 28}, 17, 11, accent, true, DT_RIGHT)
	seg := (r.main.W - 4*5) / guideSteps
	for i := 0; i < guideSteps; i++ {
		c := dRGB(70, 54, 87)
		if i <= g.step {
			c = accent
		}
		p.rounded(r.main.X+i*(seg+5), 49, seg, 5, 2, c)
	}
	p.rounded(r.main.X, r.main.Y, r.main.W, r.main.H, 16, panel)
	hero := r.hero
	p.rounded(hero.X-4, hero.Y-5, hero.W+8, hero.H+10, 13, dRGB(93, 70, 124))
	g.paintGuideMimi(p, hero)
	p.fitLabel(uiPick("你的桌面管家", "你的桌面管家", "Your desktop guide", "デスクの案内役"), pickerRect{hero.X - 1, hero.Y + hero.H + 12, hero.W + 2, 24}, 13, 9, accent, true, DT_CENTER)
	page := guidePages[g.step]
	p.fitLabel(page.title.text(), r.title, 26, 14, paper, true, DT_LEFT)
	paintGuideParagraph(p, page.body.text(), r.body, 17, 12, paper)
	tip := page.tip.text()
	if g.step == 1 && g.open {
		tip = uiPick("練習完成！真正的筆記工具會開到你的桌面。", "练习完成！真正的笔记工具会打开到桌面。", "Nice! The real Notes widget opens on your desktop.", "できたね！本物のメモはデスクトップに開くよ。")
	}
	if g.step == 2 {
		if g.collapsed {
			tip = uiPick("✓ 已收成圖示。再按一次就還原。", "✓ 已收成图标。再次点击可还原。", "✓ Collapsed. Click again to restore.", "✓ アイコンに縮小したよ。もう一度押すと戻るよ。")
		} else {
			tip = uiPick("展開中：按上方按鈕試試縮小。", "已展开：点上方按钮试试缩小。", "Expanded. Try the button above to collapse it.", "展開中。上のボタンで縮小を試せるよ。")
		}
	}
	if g.step == 3 {
		colors := []uintptr{dRGB(119, 89, 207), dRGB(174, 134, 230), accent}
		if g.alternate {
			colors = []uintptr{dRGB(38, 131, 130), dRGB(101, 177, 155), dRGB(237, 209, 144)}
		}
		for i, c := range colors {
			p.rounded(hero.X+i*(hero.W/3), hero.Y+hero.H+43, hero.W/3-3, 12, 3, c)
		}
	}
	g.paintPracticeIllustration(p, r)
	paintGuideParagraph(p, tip, r.tip, 13, 10, sub)
}
func paintGuideParagraph(p *Canvas, s string, r pickerRect, large, small int, c uintptr) {
	n := guideParagraphSize(p.HDC, s, r, large, small)
	p.rawText(s, r.X, r.Y, r.W, r.H, n, c, false, 0x10|DT_LEFT)
}
func guideParagraphSize(dc uintptr, s string, r pickerRect, large, small int) int {
	for n := large; n >= small; n-- {
		old, _, _ := pSelectObject.Call(dc, getFont(n, false))
		box := RECT{0, 0, int32(r.W), 0}
		pDrawText.Call(dc, uintptr(unsafe.Pointer(str(s))), signed(-1), uintptr(unsafe.Pointer(&box)), 0x400|0x10|DT_NOPREFIX)
		pSelectObject.Call(dc, old)
		if int(box.Bottom) <= r.H && int(box.Right) <= r.W {
			return n
		}
	}
	return small
}
func (g *mimiGuide) paintButton(p *Canvas, r pickerRect, id int, flags uint32) {
	fill := dRGB(71, 54, 95)
	ink := dRGB(249, 240, 255)
	edge := dRGB(133, 110, 159)
	if id == guideNext {
		fill = dRGB(205, 151, 248)
		ink = dRGB(25, 16, 37)
		edge = dRGB(231, 192, 254)
	}
	if g.spot != nil {
		fill, ink, edge = dRGB(239, 224, 248), dRGB(91, 53, 123), dRGB(224, 199, 239)
		if id == guideNext {
			fill, ink, edge = dRGB(108, 65, 156), dRGB(255, 249, 255), dRGB(95, 50, 144)
		}
		if id == guideSkip {
			fill, edge = dRGB(251, 244, 255), dRGB(244, 231, 251)
		}
	}
	if flags&1 != 0 {
		fill = mixComic(fill, ink, 45)
	}
	if flags&4 != 0 {
		fill = dRGB(53, 43, 67)
		ink = dRGB(172, 160, 186)
	}
	// GDI wants the radius; use half the height for a pill. Paint a
	// matching focus ring rather than the old rectangular focus rectangle.
	rad := min(r.W, r.H) / 2
	p.rounded(r.X, r.Y, r.W, r.H, rad, edge)
	p.rounded(r.X+1, r.Y+1, r.W-2, r.H-2, rad-1, fill)
	if flags&16 != 0 {
		p.rounded(r.X+3, r.Y+3, r.W-6, r.H-6, rad-3, ink)
		p.rounded(r.X+4, r.Y+4, r.W-8, r.H-8, rad-4, fill)
	}
	p.fitLabel(g.label(id), pickerRect{r.X + 5, r.Y + 1, r.W - 10, r.H - 2}, guideInt(g.spot != nil, 17, 14), 9, ink, true, DT_CENTER)
}

func guideInt(b bool, x, y int) int {
	if b {
		return x
	}
	return y
}

func (g *mimiGuide) paintPracticeIllustration(p *Canvas, r guideRects) {
	hero := r.hero
	x, y, w := hero.X, hero.Y+hero.H+43, hero.W
	neutral := dRGB(77, 58, 99)
	light := dRGB(218, 174, 255)
	dark := dRGB(39, 32, 55)
	if g.step == 0 {
		labels := []string{uiPick("工具", "工具", "Widgets", "ツール"), uiPick("整理", "整理", "Tidy", "整理"), uiPick("主題", "主题", "Themes", "テーマ")}
		for i, label := range labels {
			x := r.practice.X + i*(r.practice.W+12)/3
			width := (r.practice.W - 24) / 3
			p.rounded(x, r.practice.Y+3, width, 29, 8, neutral)
			p.fitLabel(label, pickerRect{x + 5, r.practice.Y + 3, width - 10, 29}, 13, 9, light, true, DT_CENTER)
		}
		p.rounded(hero.X+hero.W-42, hero.Y+6, 35, 22, 9, light)
		p.fitLabel(uiPick("喵！", "喵！", "Meow!", "にゃ！"), pickerRect{hero.X + hero.W - 40, hero.Y + 6, 31, 22}, 11, 8, dark, true, DT_CENTER)
	}
	if g.step == 1 && g.open || g.step == 2 {
		if g.step == 2 && g.collapsed {
			p.rounded(x+(w-34)/2, y, 34, 34, 7, neutral)
			cx := x + w/2
			p.line(cx-6, y+11, cx+6, y+11, light, 2)
			p.line(cx-6, y+16, cx+4, y+16, light, 2)
			p.line(cx-6, y+21, cx+6, y+21, light, 2)
			return
		}
		p.rounded(x, y, w, 36, 7, neutral)
		p.fitLabel(uiPick("筆記", "笔记", "Notes", "メモ"), pickerRect{x + 7, y + 2, w - 14, 16}, 11, 8, light, true, DT_LEFT)
		p.line(x+7, y+22, x+w-10, y+22, light, 1)
		p.line(x+7, y+27, x+w*4/5, y+27, light, 1)
	}
}

func (g *mimiGuide) greetingFrame(now time.Time) (*mimiMotionClip, int) {
	if g.step != 0 && g.step != g.totalPages()-1 || g.started.IsZero() || !comicMotionAllowed() {
		return nil, -1
	}
	b := mimiMotionData.Load()
	if b == nil {
		return nil, -1
	}
	c := b.clips["catPerk"]
	if c == nil {
		return nil, -1
	}
	age := now.Sub(g.started)
	if age < 0 || age > mimiClipDuration(c) {
		return nil, -1
	}
	return c, mimiTickIndex(age, len(c.frames))
}
func (g *mimiGuide) paintGuideMimi(p *Canvas, hero pickerRect) {
	c, tick := g.greetingFrame(time.Now())
	if c != nil {
		if g.art.dc == 0 {
			g.art, g.artPix = openFrameAtlas(p.HDC, petSize, petSize)
		}
		if len(g.artPix) > 0 && g.greetCursor.draw(c, tick, unsafe.Slice((*byte)(unsafe.Pointer(&g.artPix[0])), len(g.artPix)*4)) {
			p.rounded(hero.X, hero.Y, hero.W, hero.H, 10, dRGB(77, 93, 130))
			pPanelAlphaBlend.Call(p.HDC, signed(hero.X), signed(hero.Y), uintptr(hero.W), uintptr(hero.H), g.art.dc, 0, 0, petSize, petSize, 0x01ff0000)
			return
		}
	}
	paintMimiPortrait(p, hero.X, hero.Y-g.pose.lift, hero.W, g.pose, true)
}
