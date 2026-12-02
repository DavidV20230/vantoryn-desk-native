//go:build windows

package main

import (
	"strings"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// An in-picker form. A website is not a widget until the owner presses 建立.
// This is intentionally NOT one of the independent floating tool windows.

func (a *Application) addWebsiteRect() addWebsiteRect {
	w, h := getClient(a.hwnd)
	aw := min(560, w-50)
	ah := 310
	return addWebsiteRect{x: (w - aw) / 2, y: (h - ah) / 2, w: aw, h: ah}
}
func (a *Application) openAddWebsiteUI() {
	if a.webAddOpen {
		return
	}
	a.webAddOpen = true
	a.webAddIcon = "web"
	inst, _, _ := pGetModuleHandle.Call(0)
	if a.webAddNameEdit == 0 {
		a.webAddNameEdit = makeChildEdit(a.hwnd, 0, 0, 200, 30, false, inst, "網站名稱")
	}
	if a.webAddURLEdit == 0 {
		a.webAddURLEdit = makeChildEdit(a.hwnd, 0, 0, 200, 30, false, inst, "網站網址")
	}
	pSetWindowText.Call(a.webAddNameEdit, uintptr(unsafe.Pointer(str(""))))
	pSetWindowText.Call(a.webAddURLEdit, uintptr(unsafe.Pointer(str(""))))
	pPostMessage.Call(a.webAddNameEdit, WM_SETFONT, getFont(14, false), 1)
	pPostMessage.Call(a.webAddURLEdit, WM_SETFONT, getFont(14, false), 1)
	a.layoutAddWebsiteEditors()
	a.syncSelectorControls(a.hwnd, "_picker")
	pSetFocus.Call(a.webAddNameEdit)
	invalidate(a.hwnd)
}
func (a *Application) closeAddWebsiteUI() {
	a.webAddOpen = false
	if a.webAddNameEdit != 0 {
		pShowWindow.Call(a.webAddNameEdit, SW_HIDE)
	}
	if a.webAddURLEdit != 0 {
		pShowWindow.Call(a.webAddURLEdit, SW_HIDE)
	}
	a.syncSelectorControls(a.hwnd, "_picker")
	if entry := a.selectorNative.controls[a.hwnd]["widget-web_add"]; entry != nil {
		pSetFocus.Call(entry.hwnd)
	}
	invalidate(a.hwnd)
}
func (a *Application) layoutAddWebsiteEditors() {
	if !a.webAddOpen {
		return
	}
	r := a.addWebsiteRect()
	if a.webAddNameEdit != 0 {
		moveChildEdit(a.webAddNameEdit, r.x+24, r.y+85, r.w-48, 32)
		pShowWindow.Call(a.webAddNameEdit, SW_SHOW)
	}
	if a.webAddURLEdit != 0 {
		moveChildEdit(a.webAddURLEdit, r.x+24, r.y+151, r.w-48, 32)
		pShowWindow.Call(a.webAddURLEdit, SW_SHOW)
	}
}
func (a *Application) paintAddWebsiteOverlay(p *Canvas) {
	if !a.webAddOpen {
		return
	}
	r := a.addWebsiteRect()
	p.rounded(r.x-4, r.y-4, r.w+8, r.h+8, 18, border)
	p.rounded(r.x, r.y, r.w, r.h, 15, sidebar)
	p.text("新增網站", r.x+24, r.y+12, r.w-48, 34, 18, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	p.text("名稱", r.x+24, r.y+60, r.w-48, 22, 12, muted, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	p.rounded(r.x+22, r.y+83, r.w-44, 36, 7, cardAlt)
	p.text("網址", r.x+24, r.y+127, r.w-48, 22, 12, muted, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	p.rounded(r.x+22, r.y+149, r.w-44, 36, 7, cardAlt)
	p.text("小工具圖案", r.x+24, r.y+193, r.w-48, 19, 12, muted, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	var iconBatch pickerIconBatch
	defer iconBatch.close()
	for i, option := range websiteIconOptions {
		icon := option.id
		x := r.x + 24 + i*47
		p.rounded(x, r.y+215, 39, 39, 8, ternaryColor(a.webAddIcon == icon, purple, purpleLow))
		drawToolGlyph(p, &iconBatch, icon, x+6, r.y+221, 27, ink)
	}
	button(p, r.x+24, r.y+259, (r.w-58)/2, 39, "取消", false)
	button(p, r.x+34+(r.w-58)/2, r.y+259, (r.w-58)/2, 39, "建立", true)
	focused, _, _ := user32GetFocus.Call()
	if c := a.selectorByHandle(a.hwnd, focused); c != nil {
		rr := c.spec.rect
		p.focusRect(rr.X, rr.Y, rr.W, rr.H, 2, ink)
	}
}
func (a *Application) clickAddWebsite(x, y int) {
	r := a.addWebsiteRect()
	if y >= r.y+215 && y < r.y+254 {
		for i, option := range websiteIconOptions {
			icon := option.id
			left := r.x + 24 + i*47
			if x >= left && x < left+39 {
				a.webAddIcon = icon
				invalidate(a.hwnd)
				return
			}
		}
	}
	if y < r.y+259 || y >= r.y+301 || x < r.x || x > r.x+r.w {
		return
	}
	if x < r.x+r.w/2 {
		a.closeAddWebsiteUI()
		return
	}
	name := strings.TrimSpace(windowText(a.webAddNameEdit))
	addr := strings.TrimSpace(windowText(a.webAddURLEdit))
	next := a.store.Snapshot()
	id, err := next.AddWebsiteWithIcon(name, addr, a.webAddIcon)
	if err != nil {
		message(a.hwnd, "新增網站", err.Error())
		return
	}
	if err = a.store.ReplaceConfig(next); err != nil {
		message(a.hwnd, "新增網站", err.Error())
		return
	}
	a.closeAddWebsiteUI()
	a.showWidget(id)
	invalidate(a.hwnd)
}
func (a *Application) removeWebsite(id string) {
	if state.WebNumber(id) == 0 {
		return
	}
	hwnd := a.handles[id]
	if hwnd != 0 {
		pDestroyWindow.Call(hwnd)
	}
	_ = a.store.Update(func(c *state.Config) { delete(c.WebTools, id); delete(c.Widgets, id) })
	a.pickerScroll = 0
	invalidate(a.hwnd)
}
