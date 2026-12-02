//go:build windows

package main

import (
	"fmt"
	"runtime"
	"testing"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestLocaleNativeFixedLabelsAtMinimum(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old, prior := uiLanguage(), int(interfaceFontPercent.Load())
	defer func() { uiSetLanguage(old); setInterfaceFontPercent(prior) }()
	a, pix := openFrameAtlas(0, 320, 180)
	if pix == nil {
		t.Fatal("GDI offscreen bitmap unavailable")
	}
	defer a.clear()
	for _, lang := range languageCodes {
		uiSetLanguage(lang)
		for _, pref := range interfaceFontPresets {
			setInterfaceFontPercent(pref)
			for _, row := range []struct {
				label      string
				w, h, size int
				bold       bool
			}{
				{"Vantoryn Desk", 319, 21, 18, true},
				{"300:00", 222, 40, 37, true},
				{"99:59", 222, 40, 37, true},
				{uiText("專注階段"), 180, 19, 13, true},
				{uiText("工作分鐘"), 82, 14, 10, false},
				{uiText("短休分鐘"), 82, 14, 10, false},
				{uiText("長休分鐘"), 82, 14, 10, false},
				{uiText("VRAM 已使用"), 105, 13, 12, true},
				{fmt.Sprintf(uiText("音量 %d%%"), 100), 72, 25, 10, true},
				{compactHeaderTitle(state.Defaults(), "stocks"), 38, 27, 10, true},
				{compactHeaderTitle(state.Defaults(), "system"), 46, 27, 10, true},
				{uiText("尚無報價"), 135, 32, 16, true},
				{workbenchOnOff(true), 30, 25, 11, true},
				{workbenchOnOff(false), 30, 25, 11, true},
			} {
				box := pickerRect{W: row.w, H: row.h}
				size := singleLineInterfaceFont(a.dc, row.label, box, row.size, preferredInterfaceFont(row.size), row.bold)
				if size < 8 || !nativeLabelFits(a.dc, row.label, box, size, row.bold) {
					t.Errorf("%s font %d: %q at size %d clips %dx%d", lang, pref, row.label, size, box.W, box.H)
				}
			}
			w, h := widgetMinSize(state.YouTubeWidgetID, false)
			b := youtubeLayout(int(w), int(h)).body
			action := youtubeBrowserFallback(b)
			box := RECT{Right: int32(b.Right - b.Left - 28)}
			top := b.Top + 9 // minimum uses the minimal badge-free layout
			if action.Y <= top || action.Y+action.H > b.Bottom {
				t.Fatalf("YouTube recovery hitbox is out of bounds: %+v / %+v", action, b)
			}
			for _, s := range []string{youtubeConnectionMessage(4), uiText("缺少 WebView2 元件，點擊安裝")} {
				const flags = DT_CENTER | 0x10
				sz := fitInterfaceFont(a.dc, s, int(box.Right), action.Y-top-5, 10, preferredInterfaceFont(14), true, flags)
				oldFont, _, _ := pSelectObject.Call(a.dc, getFont(sz, true))
				text := str(s)
				r := box
				n, _, _ := pDrawText.Call(a.dc, uintptr(unsafe.Pointer(text)), signed(-1), uintptr(unsafe.Pointer(&r)), flags|DT_NOPREFIX|0x400)
				pSelectObject.Call(a.dc, oldFont)
				if n == 0 || int(n) > action.Y-top-5 || r.Right > box.Right {
					t.Errorf("%s font %d: YouTube message clipped above action: %q (%+v)", lang, pref, s, r)
				}
			}
		}
	}
}
