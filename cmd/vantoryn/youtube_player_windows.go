//go:build windows

package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"
)

//go:embed youtube_player/*
var youtubePlayerFiles embed.FS

var iidWebView3 = webGUID{0xa0d6df20, 0x3b92, 0x416d, [8]byte{0xaa, 0x0c, 0x43, 0x7a, 0x9c, 0x72, 0x78, 0x57}}

func mapYouTubePlayer(v *embeddedWebView) error {
	if v.youtubeMapped {
		return nil
	}
	root, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "VantorynDesk", "YouTubePlayer")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	for _, f := range []string{"index.html", "player.css", "player.js"} {
		b, err := youtubePlayerFiles.ReadFile("youtube_player/" + f)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(dir, f), b, 0600); err != nil {
			return err
		}
	}
	var core3 uintptr
	if hr := comWebCall(v.core, 0, uintptr(unsafe.Pointer(&iidWebView3)), uintptr(unsafe.Pointer(&core3))); webFailed(hr) || core3 == 0 {
		return fmt.Errorf("WebView2_3: %s", hresultString(hr))
	}
	defer comWebCall(core3, 2)
	// ICoreWebView2_3::SetVirtualHostNameToFolderMapping; deny all cross-origin access.
	if hr := comWebCall(core3, 71, uintptr(unsafe.Pointer(str(youtubePlayerHost))), uintptr(unsafe.Pointer(str(dir))), 0); webFailed(hr) {
		return fmt.Errorf("player mapping: %s", hresultString(hr))
	}
	v.youtubeMapped = true
	return nil
}

func (a *Application) showYouTubePlayer(id string) {
	v := a.webViews[id]
	if v == nil || v.core == 0 {
		return
	}
	v.errorText = ""
	v.youtubeNavError = 0
	v.youtubePageReady = false
	v.youtubePageShown = false
	a.resizeEmbeddedWebView(id)
	dest, ok := youtubePlayerDestination(v.url, uiLanguage())
	if !ok {
		if v.youtubeMapped { // Idle startup needs no navigation or network connection.
			comWebCall(v.core, 43)
			comWebCall(v.core, 5, uintptr(unsafe.Pointer(str("about:blank"))))
		}
		invalidate(v.hwnd)
		return
	}
	if err := mapYouTubePlayer(v); err != nil {
		v.youtubeNavError = -1
		a.setWebError(id, "YouTube 播放器無法啟動")
		return
	}
	if hr := comWebCall(v.core, 5, uintptr(unsafe.Pointer(str(dest)))); webFailed(hr) {
		v.youtubeNavError = -1
		a.setWebError(id, "YouTube 播放器無法啟動")
	}
	invalidate(v.hwnd)
}
