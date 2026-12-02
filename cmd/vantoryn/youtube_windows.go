//go:build windows

package main

import (
	"strings"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func youtubeCaption() string {
	return uiPick("桌面影音 · 自訂網站", "桌面影音 · 自定义网站", "Desktop video · Website widget", "デスクトップ動画・サイトウィジェット")
}

func (a *Application) localizeYouTubeSearch(edit uintptr) {
	if edit == 0 {
		return
	}
	name := uiPick("YouTube 搜尋或影片連結", "YouTube 搜索或视频链接", "YouTube search or video link", "YouTube 動画検索またはリンク")
	nameAccessibleWindow(edit, name)
	hint := uiPick("搜尋影片或貼上連結", "搜索视频或粘贴链接", "Search or paste a video link", "動画を検索・リンクを入力")
	pSendMessage.Call(edit, 0x1501, 1, uintptr(unsafe.Pointer(str(hint))))
}

func (a *Application) layoutYouTubeSearch(id string, hwnd uintptr, w int) {
	if !a.store.Snapshot().IsYouTubeWidget(id) {
		return
	}
	if a.webEditors == nil {
		a.webEditors = make(map[string]uintptr)
	}
	r := youtubeLayout(w, 0).field
	edit := a.webEditors[id]
	if edit == 0 {
		inst, _, _ := pGetModuleHandle.Call(0)
		edit = makeChildEdit(hwnd, r.X+7, r.Y, r.W-14, r.H, false, inst, "YouTube")
		if edit == 0 {
			return
		}
		a.webEditors[id] = edit
		pSendMessage.Call(edit, 0x00c5, 256, 0) // EM_SETLIMITTEXT
		a.localizeYouTubeSearch(edit)
	} else {
		moveChildEdit(edit, r.X+7, r.Y, r.W-14, r.H)
	}
	pShowWindow.Call(edit, 4) // SW_SHOWNOACTIVATE
}

func (a *Application) submitYouTubeEdit(edit uintptr) bool {
	for id, h := range a.webEditors {
		if edit != 0 && h == edit {
			a.runYouTubeSearch(a.handles[id], id)
			return true
		}
	}
	return false
}

func (a *Application) runYouTubeSearch(hwnd uintptr, id string) {
	q := strings.TrimSpace(windowText(a.webEditors[id]))
	if q == "" {
		pSetFocus.Call(a.webEditors[id])
		return
	}
	dest, ok := youtubeInputDestination(q)
	if !ok {
		message(hwnd, "YouTube", uiPick("請輸入搜尋詞，或貼上公開的 YouTube 影片或播放清單連結。", "请输入搜索词，或粘贴公开的 YouTube 视频或播放列表链接。", "Enter a search term or paste a public YouTube video or playlist link.", "検索語句を入力するか、公開 YouTube 動画や再生リストのリンクを貼り付けてください。"))
		return
	}
	if _, playing := youtubePlayerDestination(dest, uiLanguage()); !playing {
		goToURL(dest)
		return
	}
	a.navigateYouTube(id, dest)
}

func (a *Application) navigateYouTube(id, dest string) {
	v := a.webViews[id]
	if v == nil {
		a.startEmbeddedWebView(id)
		v = a.webViews[id]
	}
	if v == nil {
		return
	}
	v.url = dest
	if v.core != 0 {
		a.showYouTubePlayer(id)
	} else {
		invalidate(v.hwnd)
	}
}

func (a *Application) clickYouTubeToolbar(hwnd uintptr, id string, w, x, y int) bool {
	_, h := getClient(hwnd)
	g := youtubeLayout(w, h)
	v := a.webViews[id]
	if v != nil && v.youtubeNavError != 0 && youtubeBrowserFallback(g.body).contains(x, y) {
		if dest, ok := youtubeAddress(v.url); ok {
			goToURL(dest)
		}
		return true
	}
	switch {
	case g.home.contains(x, y):
		if e := a.webEditors[id]; e != 0 {
			pSetWindowText.Call(e, uintptr(unsafe.Pointer(str(""))))
		}
		a.navigateYouTube(id, state.YouTubeHome)
	case g.reload.contains(x, y):
		a.reloadEmbeddedWebView(id)
	case g.account.contains(x, y):
		dest := state.YouTubeSubscriptions
		if v != nil {
			if _, playing := youtubePlayerDestination(v.url, uiLanguage()); playing {
				dest = v.url
			}
		}
		goToURL(dest)
	case g.submit.contains(x, y):
		a.runYouTubeSearch(hwnd, id)
	default:
		return false
	}
	return true
}
func (a *Application) drawYouTube(p *Canvas, id string) {
	g := youtubeLayout(p.W, p.H)
	ytButton := func(r pickerRect, label string, active bool) {
		pickerButton(p, pickerGeometry{Zoom: 1}, r.X, r.Y, r.W, r.H, label, active)
	}
	ytButton(g.home, uiPick("首頁", "首页", "Home", "ホーム"), false)
	ytButton(g.reload, "↻", false)
	v := a.webViews[id]
	accountLabel := uiPick("我的 YouTube ↗", "我的 YouTube ↗", "My YouTube ↗", "マイ YouTube ↗")
	playing := false
	if v != nil {
		_, playing = youtubePlayerDestination(v.url, uiLanguage())
	}
	if playing {
		accountLabel = uiPick("瀏覽器開啟 ↗", "浏览器打开 ↗", "Open video ↗", "動画を開く ↗")
	}
	ytButton(g.account, accountLabel, false)
	p.rounded(g.field.X, g.field.Y, g.field.W, g.field.H, 7, cardAlt)
	ytButton(g.submit, uiPick("前往", "前往", "Go", "開く"), true)
	p.rounded(g.body.Left-1, g.body.Top-1, g.body.Right-g.body.Left+2, g.body.Bottom-g.body.Top+2, 10, cardAlt)
	if v != nil && v.youtubePageReady && v.errorText == "" {
		return
	}
	b := g.body
	w, h := b.Right-b.Left, b.Bottom-b.Top
	if w < 1 || h < 1 {
		return
	}
	p.rounded(b.Left, b.Top, w, h, 11, cardAlt)
	action := youtubeBrowserFallback(b)
	showAction := v != nil && v.errorText != ""
	top := b.Top + 9
	if h >= 154 {
		badge := dRGB(196, 35, 58)
		p.rounded(b.Left+w/2-21, b.Top+16, 42, 29, 8, badge)
		drawToolIcon(p, "play", b.Left+w/2, b.Top+30, 18, comicPaper)
		top = b.Top + 53
	}
	textBottom := b.Bottom - 6
	if showAction {
		textBottom = action.Y - 5
	}
	message := uiPick("貼上影片或播放清單連結，在桌面直接看。\n輸入關鍵字則到 YouTube 搜尋 ↗", "粘贴视频或播放列表链接，在桌面直接观看。\n输入关键词则到 YouTube 搜索 ↗", "Paste a video or playlist link to watch here.\nEnter keywords to search on YouTube ↗", "動画・再生リストのリンクを貼ると、ここで再生できます。\nキーワード検索は YouTube で開きます ↗")
	if playing {
		message = uiPick("正在準備播放器…", "正在准备播放器…", "Opening player…", "プレーヤーを準備中…")
	}
	if showAction {
		message = uiText(a.webviewMessage(id))
	}
	if showAction && v.youtubeNavError != 0 {
		message = youtubeConnectionMessage(v.youtubeNavError)
	}
	if tw, th := w-28, textBottom-top; tw > 0 && th > 0 {
		const flags = DT_CENTER | 0x10 // DT_WORDBREAK
		size := fitInterfaceFont(p.HDC, message, tw, th, 10, preferredInterfaceFont(14), true, flags)
		p.drawTextAtSize(message, b.Left+14, top, tw, th, size, ink, true, flags)
	}
	if showAction && h >= 75 {
		label, active := "重試", false
		switch {
		case v.youtubeNavError != 0:
			label, active = uiPick("用瀏覽器開啟 ↗", "用浏览器打开 ↗", "Open in browser ↗", "ブラウザーで開く ↗"), true
		case missingWebLoader(v) || strings.Contains(v.errorText, "元件安裝失敗"):
			label = "安裝 WebView2 元件"
		}
		ytButton(action, label, active)
	}
}
