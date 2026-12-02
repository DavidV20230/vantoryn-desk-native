//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestLanguageChooserNativeSwitch(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldApp, oldLanguage := app, uiLanguage()
	t.Cleanup(func() { app = oldApp; uiSetLanguage(oldLanguage) })
	uiSetLanguage("zh-TW")
	picker := makeWindow("STATIC", "Locale QA picker", 12, 12, 1050, 650, gameOverlayNoActivate, WS_POPUP, 0)
	if picker == 0 {
		t.Fatal("could not create picker test host")
	}
	defer pDestroyWindow.Call(picker)
	game := makeWindow("STATIC", "Gaming QA", 12, 12, 430, 460, gameOverlayNoActivate, WS_POPUP, 0)
	if game == 0 {
		t.Fatal("could not create gaming test host")
	}
	defer pDestroyWindow.Call(game)
	inst, _, _ := pGetModuleHandle.Call(0)
	edit := makeChildEdit(picker, 12, 12, 180, 25, false, inst, "搜尋名稱或代號")
	if edit == 0 {
		t.Fatal("could not create editor test host")
	}
	pSendMessage.Call(edit, 0x00c5, 180, 0)
	userText := "private note 看書"
	pSetWindowText.Call(edit, uintptr(unsafe.Pointer(str(userText))))
	c := state.Defaults()
	p := filepath.Join(t.TempDir(), "config.json")
	app = &Application{
		hwnd: picker, store: &state.Store{Path: p, Config: c},
		windows:   map[uintptr]string{picker: "_picker", game: "gaming"},
		handles:   map[string]uintptr{"gaming": game},
		stockEdit: edit,
	}
	a := app
	a.syncSelectorControls(picker, "_picker")
	open := func() uintptr {
		t.Helper()
		g := a.pickerUI(1050, 650)
		a.showLanguageChooser(picker, g.languageButtonRect())
		if languageWindow == 0 {
			t.Fatal("chooser never opened")
		}
		return languageWindow
	}
	defer func() {
		if languageWindow != 0 {
			closeLanguageChooser(languageWindow)
		}
	}()
	check := func(code, title, caption string) {
		t.Helper()
		if languageWindow != 0 {
			t.Fatal("chooser did not close after apply")
		}
		if uiLanguage() != code || a.store.Snapshot().Language != code {
			t.Fatalf("UI/store locale didn't switch to %s (was %s/%s)", code, uiLanguage(), a.store.Snapshot().Language)
		}
		saved, err := state.ReadJSON(p)
		if err != nil || saved.Language != code {
			t.Fatalf("disk locale = %q, %v; want %q", saved.Language, err, code)
		}
		if got := windowText(game); got != title {
			t.Fatalf("open gaming window title = %q; want %q", got, title)
		}
		child := a.selectorNative.controls[picker]["locale-0"]
		if child == nil || child.spec.name != caption {
			t.Fatalf("selector language control not updated to %q: %+v", caption, child)
		}
		if got := windowText(edit); got != userText {
			t.Fatalf("language switch overwrote input: %q", got)
		}
	}
	mouse := func(h uintptr, row int) {
		r := langRow(row)
		pSendMessage.Call(h, WM_LBUTTONUP, 0, uintptr((r.X+10)|((r.Y+r.H/2)<<16)))
	}
	h := open()
	if languageFocus != 0 {
		t.Fatal("traditional Chinese should start focused")
	}
	mouse(h, 2)
	check("en", "Game Performance", "Language")
	h = open()
	if languageFocus != 2 {
		t.Fatal("English should start focused")
	}
	pSendMessage.Call(h, WM_KEYDOWN, 40, 0)
	pSendMessage.Call(h, WM_KEYDOWN, 13, 0)
	check("ja", "ゲームパフォーマンス", "言語を切り替え")
	h = open()
	mouse(h, 1)
	check("zh-CN", "游戏性能专家", "更换语言")
	h = open()
	pSendMessage.Call(h, WM_KEYDOWN, 38, 0)
	pSendMessage.Call(h, WM_KEYDOWN, 32, 0)
	check("zh-TW", "遊戲效能專家", "更換語言")
}
