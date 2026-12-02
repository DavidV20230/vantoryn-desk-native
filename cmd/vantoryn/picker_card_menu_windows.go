//go:build windows

package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"unsafe"
)

func (a *Application) pickerCardMenu(parent uintptr, id string) {
	if a.webAddOpen {
		return
	}
	cfg, exists := a.store.Widget(id)
	if !exists {
		return
	}
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	for i, label := range []string{"開啟 / 展開這個小工具", "變更這個小工具的背景", ternary(cfg.Visible, "從已選清單取消", "加入已選清單")} {
		pAppendMenu.Call(menu, MF_STRING, uintptr(i+1), uintptr(unsafe.Pointer(str(uiText(label)))))
	}
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	selection := themedPopup(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, pt, parent, id)
	switch selection {
	case 1:
		if !cfg.Visible {
			a.update(func(c *state.Config) { v := c.Widgets[id]; v.Visible = true; c.Widgets[id] = v })
		}
		if _, collapsed := a.dockStatus(id); collapsed {
			a.expandDock(id)
		}
		a.showWidget(id)
		invalidate(parent)
	case 2:
		a.setBackground(id)
	case 3:
		a.update(func(c *state.Config) { v := c.Widgets[id]; v.Visible = !v.Visible; c.Widgets[id] = v })
	}
}
