package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"unsafe"
)

var windowLongStyle = user32.NewProc("GetWindowLongW")
var layerModes = [...]string{"top", "follow", "bottom"}

func widgetLayer(cfg state.WidgetConfig) string {
	if cfg.LayerMode != "" {
		return cfg.LayerMode
	}
	return "top"
}
func isPinned(hwnd uintptr) bool {
	style, _, _ := windowLongStyle.Call(hwnd, ^uintptr(19))
	return style&WS_EX_TOPMOST != 0
}
func applyLayer(hwnd uintptr, mode string) bool {
	if hwnd == 0 {
		return false
	}
	z := HWND_NOTOPMOST
	switch mode {
	case "top":
		z = HWND_TOPMOST
	case "bottom":
		if after, _, ok := desktopLayerPlacement(snapshotDesktopLayer(), hwnd, nil); ok {
			return placeWidgetAboveDesktop(hwnd, after)
		}
		// Explorer may briefly be absent during its restart. Remain
		// non-topmost and let the normal tick place the widget later.
	}
	ok, _, _ := pSetWindowPos.Call(hwnd, z, 0, 0, 0, 0, widgetLayerPositionFlags)
	return ok != 0 && isPinned(hwnd) == (mode == "top")
}
func layerMenuFlags(mode string, index int) uintptr {
	if layerModes[index] == mode {
		return MF_STRING | 8
	} // MF_CHECKED
	return MF_STRING
}
func (a *Application) chooseLayer(hwnd uintptr, id string) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	cfg, _ := a.store.Widget(id)
	labels := []string{"最上層（置頂）", "一般層（跟隨目前程式）", "最下層"}
	if id == "gaming" {
		labels[1] = uiPick("跟隨遊戲", "跟随游戏", "Follow game", "ゲームに追従")
	}
	for i, label := range labels {
		pAppendMenu.Call(menu, layerMenuFlags(widgetLayer(cfg), i), uintptr(i+1), uintptr(unsafe.Pointer(str(uiText(label)))))
	}
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	choice, _, _ := pTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	if choice >= 1 && choice <= 3 {
		a.setWidgetLayer(id, layerModes[choice-1])
	}
}
