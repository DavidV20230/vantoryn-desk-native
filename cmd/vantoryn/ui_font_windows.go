//go:build windows

package main

import (
	"sync/atomic"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var interfaceFontPercent atomic.Int32

func setInterfaceFontPercent(percent int) {
	interfaceFontPercent.Store(int32(state.NormalizeUIFontPercent(percent)))
}

func preferredInterfaceFont(size int) int {
	pct := int(interfaceFontPercent.Load())
	if pct <= 100 || size <= 0 {
		return size
	}
	return (size*pct + 50) / 100
}

type interfaceFontFitKey struct {
	label              string
	w, h, base, target int
	bold               bool
	flags              uint32
}

// The preference is a maximum: the native renderer measures each actual
// string inside its own rectangle so larger text never invades its neighbor.
var interfaceFontFits = make(map[interfaceFontFitKey]int)

func fitInterfaceFont(dc uintptr, label string, w, h, base, target int, bold bool, flags uint32) int {
	if target <= base || base <= 0 {
		return base
	}
	if flags&DT_SINGLELINE != 0 {
		for size := target; size > base; size-- {
			if nativeLabelFits(dc, label, pickerRect{W: w, H: h}, size, bold) {
				return size
			}
		}
		return base
	}
	k := interfaceFontFitKey{label, w, h, base, target, bold, flags}
	if size, ok := interfaceFontFits[k]; ok {
		return size
	}
	size := target
	// Strip vertical placement, ellipsis and no-clip for the measurement;
	// keep the original wrapping and line-break rules.
	const endOrPathEllipsisOrWordEllipsis = 0x4000 | DT_END_ELLIPSIS | 0x40000
	const noClip = 0x100
	measure := (flags &^ (DT_VCENTER | 8 | noClip | endOrPathEllipsisOrWordEllipsis)) | DT_NOPREFIX | 0x400
	t := str(label)
	for ; size > base; size-- {
		old, _, _ := pSelectObject.Call(dc, getFont(size, bold))
		rect := RECT{Right: int32(w)}
		height, _, _ := pDrawText.Call(dc, uintptr(unsafe.Pointer(t)), signed(-1), uintptr(unsafe.Pointer(&rect)), uintptr(measure))
		pSelectObject.Call(dc, old)
		if height > 0 && int(height) <= h && rect.Right-rect.Left <= int32(w) {
			break
		}
	}
	if len(interfaceFontFits) >= 4096 {
		clear(interfaceFontFits)
	}
	interfaceFontFits[k] = size
	return size
}

func (a *Application) showInterfaceFontMenu(hwnd uintptr, r pickerRect) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	const first = 5600
	current := state.NormalizeUIFontPercent(a.store.Snapshot().UIFontPercent)
	for i, percent := range interfaceFontPresets {
		flags := uintptr(MF_STRING)
		if percent == current {
			flags |= 0x8 // MF_CHECKED
		}
		pAppendMenu.Call(menu, flags, uintptr(first+i), uintptr(unsafe.Pointer(str(interfaceFontLabel(percent)))))
	}
	pt := POINT{int32(r.X), int32(r.Y + r.H)}
	pStudioClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	choice, _, _ := pTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_RETURNCMD, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	if choice >= first && choice < first+uintptr(len(interfaceFontPresets)) {
		a.applyInterfaceFontPercent(hwnd, interfaceFontPresets[choice-first])
	}
}

func (a *Application) applyInterfaceFontPercent(owner uintptr, percent int) bool {
	current := state.NormalizeUIFontPercent(a.store.Snapshot().UIFontPercent)
	percent = state.NormalizeUIFontPercent(percent)
	if err := a.store.Update(func(c *state.Config) { c.UIFontPercent = percent }); err != nil {
		a.store.Mutate(func(c *state.Config) { c.UIFontPercent = current })
		message(owner, uiPick("無法儲存字體大小", "无法保存字体大小", "Couldn't save text size", "文字サイズを保存できません"), err.Error())
		return false
	}
	setInterfaceFontPercent(percent)
	for h, id := range a.windows {
		if m := a.comic[h]; m != nil {
			m.studio.pending = pickerRect{}
		}
		a.refreshInterfaceEditorFont(id)
		a.syncSelectorControls(h, id)
		invalidate(h)
	}
	for _, h := range []uintptr{languageWindow, gallery.h, petDlg.h} {
		if h != 0 {
			invalidate(h)
		}
	}
	return true
}

func (a *Application) refreshInterfaceEditorFont(id string) {
	set := func(h uintptr, base int) {
		if h == 0 {
			return
		}
		_, height := getClient(h)
		size := max(base, min(preferredInterfaceFont(base), height-7))
		font := getFont(size, false)
		const wmGetFont = 0x31
		prior, _, _ := pSendMessage.Call(h, wmGetFont, 0, 0)
		if font != prior {
			pSendMessage.Call(h, WM_SETFONT, font, 1)
		}
	}
	if edit := a.webEditors[id]; edit != 0 {
		set(edit, 13)
	}
	switch id {
	case "calendar":
		set(a.calendarEventEdit, 12)
	case "clock":
		set(a.clockAlarmEdit, 14)
	case "focus":
		set(a.focusTaskEdit, 13)
		for _, h := range a.focusDurationEdits {
			set(h, 13)
		}
	case "stocks":
		set(a.stockEdit, 13)
	case "crypto":
		set(a.cryptoEdit, 13)
	case "weather":
		set(a.weatherEdit, 14)
	case "news":
		set(a.newsEdit, 13)
	case "todo":
		set(a.todoEdit, 14)
	}
}
