//go:build windows

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var pGetSaveFileName = comdlg32.NewProc("GetSaveFileNameW")

func selectJSONPath(owner uintptr, save bool) string {
	filter := utf16.Encode([]rune("Vantoryn 設定 (*.json)\x00*.json\x00\x00"))
	buf := make([]uint16, 2048)
	if save {
		copy(buf, syscall.StringToUTF16("VantorynDesk-settings.json"))
	}
	dlg := OPENFILENAMEW{Size: uint32(unsafe.Sizeof(OPENFILENAMEW{})), Owner: owner, Filter: &filter[0], FilterIndex: 1, File: &buf[0], MaxFile: uint32(len(buf)), Flags: 0x00080000 | 0x00000800 | 0x00001000, Title: str("Vantoryn Desk 設定"), DefaultExt: str("json")}
	if save {
		dlg.Flags |= 0x00000002
	} // OFN_OVERWRITEPROMPT
	var ret uintptr
	if save {
		ret, _, _ = pGetSaveFileName.Call(uintptr(unsafe.Pointer(&dlg)))
	} else {
		ret, _, _ = pGetOpenFileName.Call(uintptr(unsafe.Pointer(&dlg)))
	}
	runtime.KeepAlive(filter)
	runtime.KeepAlive(buf)
	if ret == 0 {
		return ""
	}
	path := strings.TrimSpace(syscall.UTF16ToString(buf))
	if !strings.EqualFold(filepath.Ext(path), ".json") {
		message(owner, "設定", "請使用 .json 格式")
		return ""
	}
	return path
}

func (a *Application) exportConfig() {
	path := selectJSONPath(a.hwnd, true)
	if path == "" {
		return
	}
	c := a.store.Snapshot()
	if a.noteEdit != 0 {
		c.NoteText = windowText(a.noteEdit)
	}
	b, e := json.MarshalIndent(c, "", "  ")
	if e == nil {
		e = os.WriteFile(path, b, 0600)
	}
	if e != nil {
		message(a.hwnd, "匯出設定失敗", e.Error())
		return
	}
	message(a.hwnd, "Vantoryn Desk", "已匯出設定")
}

func (a *Application) importConfig() {
	path := selectJSONPath(a.hwnd, false)
	if path == "" {
		return
	}
	imported, e := state.ReadJSON(path)
	if e != nil {
		message(a.hwnd, "匯入失敗", e.Error())
		return
	}
	// Import only on explicit user action, with rollback via the Store.
	if e = a.store.ReplaceConfig(imported); e != nil {
		message(a.hwnd, "匯入失敗", e.Error())
		return
	}
	setInterfaceFontPercent(imported.UIFontPercent)
	a.refreshStudioPalette(a.store.Config.ComicTheme)
	purple = colorhex(a.store.Config.AccentHex)
	if a.noteEdit != 0 {
		pSetWindowText.Call(a.noteEdit, uintptr(unsafe.Pointer(str(imported.NoteText))))
	}
	for id, hwnd := range a.handles {
		if ed := a.edge[id]; ed != nil {
			a.undockWidget(id)
		}
		cfg := a.store.Snapshot().Widgets[id]
		pMoveWindow.Call(hwnd, signed(cfg.X), signed(cfg.Y), uintptr(cfg.Width), uintptr(cfg.Height), 1)
		a.layoutEditor(id, hwnd)
		invalidate(hwnd)
	}
	a.setPickerZoom(imported.QuickPresetScale)
	invalidate(a.hwnd)
	message(a.hwnd, "Vantoryn Desk", "已匯入設定")
}
