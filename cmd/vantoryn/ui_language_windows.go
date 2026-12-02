//go:build windows

package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/news"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"syscall"
	"unsafe"
)

const languageClass = "VantorynDeskLanguageChooser"
const languageWidth, languageHeight = 250, 224

var languageWindow, languageCallback, languageOwner uintptr
var languageFocus int
var languageCodes = []string{"zh-TW", "zh-CN", "en", "ja"}
var languageLabels = []string{"繁體中文", "简体中文", "English", "日本語"}

func (a *Application) showLanguageChooser(parent uintptr, r pickerRect) {
	if languageWindow != 0 {
		pSetForegroundWindow.Call(languageWindow)
		return
	}
	if languageCallback == 0 {
		languageCallback = syscall.NewCallback(languageChooserProc)
		if winClass(languageClass, languageCallback) != nil {
			languageCallback = 0
			return
		}
	}
	pt := POINT{int32(r.X + r.W - languageWidth), int32(r.Y + r.H + 4)}
	pStudioClientToScreen.Call(parent, uintptr(unsafe.Pointer(&pt)))
	area := workArea(parent)
	x := clamp(int(pt.X), int(area.Left)+4, int(area.Right)-languageWidth-4)
	y := clamp(int(pt.Y), int(area.Top)+4, int(area.Bottom)-languageHeight-4)
	languageFocus = 0
	for i, s := range languageCodes {
		if s == uiLanguage() {
			languageFocus = i
		}
	}
	languageOwner = parent
	languageWindow = makeWindow(languageClass, uiText("選擇語言"), x, y, languageWidth, languageHeight, WS_EX_TOOLWINDOW, WS_POPUP, parent)
	if languageWindow == 0 {
		return
	}
	setRounded(languageWindow, languageWidth, languageHeight)
	pShowWindow.Call(languageWindow, SW_SHOW)
	pSetForegroundWindow.Call(languageWindow)
	pSetFocus.Call(languageWindow)
	invalidate(languageWindow)
}

func langRow(i int) pickerRect { return pickerRect{12, 63 + i*37, languageWidth - 24, 32} }
func paintLanguageChooser(p *Canvas) {
	p.fill(0, 0, p.W, p.H, comicTrim)
	p.rounded(2, 2, p.W-4, p.H-4, 15, comicBase)
	p.text("選擇語言", 14, 8, p.W-28, 28, 17, comicPaper, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	p.text("選取語言後立即套用", 14, 38, p.W-28, 17, 11, comicPaper, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	for i, label := range languageLabels {
		r := langRow(i)
		c := comicInk
		if i == languageFocus {
			c = comicBlueHi
		}
		p.rounded(r.X, r.Y, r.W, r.H, 9, c)
		p.rawText(label, r.X+13, r.Y, r.W-93, r.H, 15, comicPaper, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		if languageCodes[i] == uiLanguage() {
			p.text("目前選擇", r.X+r.W-84, r.Y, 59, r.H, 10, comicMint, true, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
			cx, cy := r.X+r.W-14, r.Y+r.H/2
			p.line(cx-5, cy, cx-1, cy+4, comicMint, 2)
			p.line(cx-1, cy+4, cx+6, cy-4, comicMint, 2)
		}
	}
}
func languageChooserProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		paintDoubleBuffered(hwnd, paintLanguageChooser, nil)
		return 0
	case 0x317, 0x318:
		if wp != 0 {
			paintLanguageChooser(&Canvas{HDC: wp, W: languageWidth, H: languageHeight})
		}
		return 0
	case WM_MOUSEMOVE, WM_LBUTTONUP:
		for i := range languageLabels {
			if langRow(i).contains(int(int16(lp)), int(int16(lp>>16))) {
				if msg == WM_LBUTTONUP {
					chooseLanguage(hwnd, i)
				} else if languageFocus != i {
					languageFocus = i
					invalidate(hwnd)
				}
				break
			}
		}
		return 0
	case WM_KEYDOWN:
		switch wp {
		case 27:
			closeLanguageChooser(hwnd)
		case 9, 40, 38:
			step := 1
			if wp == 38 {
				step = -1
			} else if wp == 9 {
				if shift, _, _ := pGetKeyState.Call(vkShift); int16(shift) < 0 {
					step = -1
				}
			}
			languageFocus = (languageFocus + step + len(languageCodes)) % len(languageCodes)
			invalidate(hwnd)
		case 13, 32:
			chooseLanguage(hwnd, languageFocus)
		}
		return 0
	case WM_CLOSE:
		closeLanguageChooser(hwnd)
		return 0
	case WM_DESTROY:
		if hwnd == languageWindow {
			languageWindow, languageOwner = 0, 0
		}
		return 0
	}
	return callDefault(hwnd, msg, wp, lp)
}
func closeLanguageChooser(hwnd uintptr) {
	owner := languageOwner
	fg, _, _ := getForegroundWindow.Call()
	pDestroyWindow.Call(hwnd)
	if owner != 0 && fg == hwnd {
		pSetForegroundWindow.Call(owner)
		pSetFocus.Call(owner)
	}
}

func chooseLanguage(hwnd uintptr, index int) {
	if app == nil || index < 0 || index >= len(languageCodes) {
		return
	}
	oldLanguage := uiLanguage()
	prior := app.store.Snapshot()
	oldQueryLabel := newsQueryDisplay(prior.NewsQuery)
	code := languageCodes[index]
	if code == oldLanguage {
		closeLanguageChooser(hwnd)
		return
	}
	if err := app.store.Update(func(c *state.Config) { c.Language = code }); err != nil {
		_ = app.store.Update(func(c *state.Config) { c.Language = prior.Language })
		message(hwnd, "語言未能儲存", err.Error())
		return
	}
	uiSetLanguage(code)
	refreshMimiChatLanguage()
	closeLanguageChooser(hwnd)
	c := app.store.Snapshot()
	if app.newsEdit != 0 && windowText(app.newsEdit) == oldQueryLabel {
		pSetWindowText.Call(app.newsEdit, uintptr(unsafe.Pointer(str(newsQueryDisplay(c.NewsQuery)))))
	}
	if app.handles["news"] != 0 && news.ResolveEdition(oldLanguage, c.NewsRegion) != news.ResolveEdition(code, c.NewsRegion) {
		app.newsOffset = 0
		app.fetchNews(c.NewsQuery)
	}
	if app.handles["weather"] != 0 {
		if app.weatherEdit != 0 && windowText(app.weatherEdit) != c.WeatherQuery {
			app.weatherQueryChanged()
		} else {
			app.fetchWeather(c.WeatherQuery)
		}
	}
	for h, id := range app.windows {
		if id != "_picker" {
			title := state.WidgetTitle(c, id)
			if !state.IsWebID(id) {
				title = uiText(title)
			}
			pSetWindowText.Call(h, uintptr(unsafe.Pointer(str(title))))
		}
		app.syncSelectorControls(h, id)
		if m := app.comic[h]; m != nil {
			m.studio.pending = pickerRect{}
		}
		invalidate(h)
		pUpdateWindow.Call(h)
	}
	for _, field := range []struct {
		hwnd       uintptr
		name, hint string
	}{
		{app.stockEdit, "搜尋名稱或代號", "搜尋名稱或代號"},
		{app.cryptoEdit, "搜尋加密貨幣", "搜尋加密貨幣"},
		{app.weatherEdit, "搜尋天氣地點", "搜尋縣市或座標"},
		{app.newsEdit, "搜尋新聞", "輸入新聞關鍵字"},
		{app.mimiEdit, "輸入咪咪指令", "例如：新增待辦 買牛奶"},
		{app.calendarEventEdit, "日期標註", ""},
		{app.clockAlarmEdit, "鬧鐘時間", ""},
		{app.focusTaskEdit, "目前任務", ""},
		{app.noteEdit, "筆記內容", ""},
		{app.todoEdit, "新增待辦事項", ""},
	} {
		if field.hwnd == 0 {
			continue
		}
		nameAccessibleWindow(field.hwnd, uiText(field.name))
		if field.hint != "" {
			pSendMessage.Call(field.hwnd, 0x1501, 1, uintptr(unsafe.Pointer(str(uiText(field.hint)))))
		}
	}
	for _, edit := range app.webEditors {
		app.localizeYouTubeSearch(edit)
	}
	for i, edit := range app.focusDurationEdits {
		if edit != 0 {
			nameAccessibleWindow(edit, uiText([...]string{"工作分鐘", "短休分鐘", "長休分鐘"}[i]))
		}
	}
	if petDlg.edit != 0 {
		nameAccessibleWindow(petDlg.edit, uiText("想對咪咪說什麼"))
		hint := uiPick("例如：幫我開月曆", "例如：帮我开日历", "Try: Open my calendar", "例：カレンダーを開いて")
		pSendMessage.Call(petDlg.edit, 0x1501, 1, uintptr(unsafe.Pointer(str(hint))))
	}
	if petDlg.h != 0 {
		invalidate(petDlg.h)
	}
	if gallery.h != 0 {
		pSetWindowText.Call(gallery.h, uintptr(unsafe.Pointer(str("Vantoryn Desk · "+uiText("主題與背景")))))
		invalidate(gallery.h)
		pUpdateWindow.Call(gallery.h)
	}
	invalidate(app.hwnd)
}

func uiCompactWidget(c state.Config, id string) string {
	if id == "workbench" {
		return uiPick("效能工作台", "性能工作台", "Performance Workbench", "パフォーマンス設定")
	}
	name := state.WidgetTitle(c, id)
	if state.IsWebID(id) {
		return name
	}
	if label, ok := uiShortWidgets[id]; ok {
		return uiPick(name, uiText(name), label[0], label[1])
	}
	return uiText(name)
}

var uiShortWidgets = map[string][2]string{
	"dock": {"Controls", "操作パネル"}, "clock": {"Clock", "時計"},
	"crypto": {"Crypto", "暗号資産"}, "weather": {"Weather", "天気予報"},
	"news": {"News", "ニュース"}, "system": {"System", "システム"},
	"gaming":  {"Game Stats", "ゲーム性能"},
	"cleaner": {"Cleanup", "クリーンアップ"}, "todo": {"Tasks", "タスク"},
	"note": {"Quick Notes", "メモ"}, "focus": {"Focus Timer", "集中タイマー"},
	"calendar": {"Calendar", "カレンダー"}, "dnd": {"Do Not Disturb", "おやすみ"},
	"stocks": {"Stocks", "株価"}, "web_add": {"＋ Website", "＋ サイト"},
}
