//go:build windows

package main

import "unsafe"

var youtubeNavigationIID = webGUID{0xd33a35bf, 0x1c49, 0x4f98, [8]byte{0x93, 0xab, 0x00, 0x6e, 0x05, 0x33, 0xfe, 0x1c}}

func (a *Application) onYouTubeNavigation(id string, sender, args uintptr) {
	v := a.webViews[id]
	if v == nil || v.core != sender || args == 0 {
		return
	}
	var ok int32
	if webFailed(comWebCall(args, 3, uintptr(unsafe.Pointer(&ok)))) {
		return
	}
	if ok != 0 {
		v.youtubePageReady = true
		v.errorText = ""
		v.youtubeNavError = 0
		a.resizeEmbeddedWebView(id)
		invalidate(v.hwnd)
		return
	}
	var code int32
	comWebCall(args, 4, uintptr(unsafe.Pointer(&code)))
	if code == 14 {
		return
	} // Another navigation replaced this one.
	if code == 0 {
		code = -1
	}
	v.youtubeNavError = code
	a.setWebError(id, "YouTube 網頁無法載入")
}

func youtubeConnectionMessage(code int32) string {
	switch code {
	case 1, 2, 4, 5:
		return uiPick("無法驗證 YouTube 的安全連線。", "无法验证 YouTube 的安全连接。", "YouTube’s secure connection could not be verified.", "YouTube への安全な接続を確認できませんでした。")
	default:
		return uiPick("YouTube 暫時無法載入。", "YouTube 暂时无法加载。", "YouTube couldn’t load.", "YouTube を読み込めませんでした。")
	}
}

func youtubeBrowserFallback(b webViewport) pickerRect {
	w := min(200, max(0, b.Right-b.Left-20))
	return pickerRect{b.Left + (b.Right-b.Left-w)/2, b.Bottom - 38, w, 30}
}

var youtubePopupIID = webGUID{0xd4c185fe, 0xc81c, 0x4989, [8]byte{0x97, 0xaf, 0x2d, 0x3f, 0xa7, 0xab, 0x56, 0x51}}

// ICoreWebView2NewWindowRequestedEventArgs::put_Handled.
// Same-tab navigation remains available; window.open/target=_blank don't spawn a window.
func (a *Application) blockYouTubePopup(id string, sender, args uintptr) uintptr {
	v := a.webViews[id]
	if v == nil || v.core != sender || args == 0 {
		return 0
	}
	result := comWebCall(args, 6, 1)
	if !webFailed(result) {
		v.youtubePopupBlocked++
	}
	return result
}
