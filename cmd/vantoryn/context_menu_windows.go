//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

const (
	themedMeasure = 0x002c
	themedDraw    = 0x002b
)

var (
	menuItemCount   = user32.NewProc("GetMenuItemCount")
	menuItemInfoGet = user32.NewProc("GetMenuItemInfoW")
	menuItemInfoSet = user32.NewProc("SetMenuItemInfoW")
	menuInfoSet     = user32.NewProc("SetMenuInfo")
	menuWindowDPI   = user32.NewProc("GetDpiForWindow")
	menuContrast    = user32.NewProc("SystemParametersInfoW")
	menuMeasureDC   = user32.NewProc("GetDC")
	menuReleaseDC   = user32.NewProc("ReleaseDC")
	popupRows       = map[uintptr]popupRow{} // Read and written only on the UI thread.
	popupRowKey     uintptr
)

type popupItemInfo struct {
	size, mask, kind, flags, id   uint32
	sub, checked, unchecked, data uintptr
	text                          *uint16
	count                         uint32
	bitmap                        uintptr
}
type popupMenuInfo struct {
	size, mask, style, maxHeight uint32
	brush                        uintptr
	context                      uint32
	data                         uintptr
}
type popupMeasureItem struct {
	kind, control, id, width, height uint32
	data                             uintptr
}
type popupDrawItem struct {
	kind, control, id, action, flags uint32
	item, dc                         uintptr
	rect                             RECT
	data                             uintptr
}
type popupRow struct {
	label, tool, theme                string
	unit                              int
	first, last, sub, divider, danger bool
}

func (r popupRow) dp(n int) int { return (r.unit*n + 48) / 96 }

func themedPopup(menu, flags uintptr, pt POINT, owner uintptr, tool string) uintptr {
	dpi := 96
	if menuWindowDPI.Find() == nil {
		if n, _, _ := menuWindowDPI.Call(owner); n >= 72 && n <= 480 {
			dpi = int(n)
		}
	}
	contrast := struct {
		size, flags uint32
		scheme      uintptr
	}{}
	contrast.size = uint32(unsafe.Sizeof(contrast))
	ok, _, _ := menuContrast.Call(0x0042, uintptr(contrast.size), uintptr(unsafe.Pointer(&contrast)), 0)
	if ok != 0 && contrast.flags&1 != 0 {
		id, _, _ := pTrackPopupMenu.Call(menu, flags, signed(int(pt.X)), signed(int(pt.Y)), 0, owner, 0)
		return id
	}
	brush, _, _ := pCreateSolidBrush.Call(comicBase)
	var keys []uintptr
	defer func() {
		for _, key := range keys {
			delete(popupRows, key)
		}
		if brush != 0 {
			pDeleteObject.Call(brush)
		}
	}()
	var decorate func(uintptr)
	decorate = func(h uintptr) {
		if brush != 0 {
			info := popupMenuInfo{size: uint32(unsafe.Sizeof(popupMenuInfo{})), mask: 2, brush: brush}
			menuInfoSet.Call(h, uintptr(unsafe.Pointer(&info)))
		}
		n, _, _ := menuItemCount.Call(h)
		for i := 0; i < int(int32(n)); i++ {
			var buf [512]uint16
			info := popupItemInfo{size: uint32(unsafe.Sizeof(popupItemInfo{})), mask: 0x100 | 0x40 | 0x4 | 0x2, text: &buf[0], count: uint32(len(buf))}
			if got, _, _ := menuItemInfoGet.Call(h, uintptr(i), 1, uintptr(unsafe.Pointer(&info))); got == 0 {
				continue
			}
			if info.sub != 0 {
				decorate(info.sub)
			}
			popupRowKey++
			key := popupRowKey
			row := popupRow{label: syscall.UTF16ToString(buf[:]), tool: tool, theme: studioStyle, unit: dpi,
				first: i == 0, last: i == int(n)-1, sub: info.sub != 0, divider: info.kind&0x800 != 0,
				danger: (tool == "mimi" && info.id == 6) || (tool == "mimi-chat" && info.id == 2) || info.id == 1005 || info.id == 1015}
			info.mask, info.kind, info.data = 0x100|0x20, info.kind|0x100, key
			if set, _, _ := menuItemInfoSet.Call(h, uintptr(i), 1, uintptr(unsafe.Pointer(&info))); set != 0 {
				popupRows[key] = row
				keys = append(keys, key)
			}
		}
	}
	decorate(menu)
	id, _, _ := pTrackPopupMenu.Call(menu, flags, signed(int(pt.X)), signed(int(pt.Y)), 0, owner, 0)
	return id
}

func themedPopupMessage(hwnd, msg, lp uintptr) bool {
	if lp == 0 || len(popupRows) == 0 {
		return false
	}
	switch msg {
	case themedMeasure:
		m := (*popupMeasureItem)(unsafe.Pointer(lp))
		r, found := popupRows[m.data]
		if m.kind != 1 || !found {
			return false
		}
		w := len([]rune(r.label)) * r.dp(13)
		if dc, _, _ := menuMeasureDC.Call(hwnd); dc != 0 {
			old, _, _ := pSelectObject.Call(dc, getFont(r.dp(15), true))
			var rect RECT
			pDrawText.Call(dc, uintptr(unsafe.Pointer(str(r.label))), signed(-1), uintptr(unsafe.Pointer(&rect)), DT_SINGLELINE|DT_NOPREFIX|0x400)
			pSelectObject.Call(dc, old)
			menuReleaseDC.Call(hwnd, dc)
			w = max(r.dp(30), int(rect.Right))
		}
		m.width, m.height = uint32(max(r.dp(206), w+r.dp(105))), uint32(r.dp(34))
		if r.first && !r.divider {
			m.height += uint32(r.dp(8))
		}
		if r.divider {
			m.height = uint32(r.dp(9))
		}
		return true
	case themedDraw:
		d := (*popupDrawItem)(unsafe.Pointer(lp))
		r, found := popupRows[d.data]
		if d.kind != 1 || !found {
			return false
		}
		r.draw(d)
		return true
	}
	return false
}

func (r popupRow) draw(d *popupDrawItem) {
	x, y, w, h := int(d.rect.Left), int(d.rect.Top), int(d.rect.Right-d.rect.Left), int(d.rect.Bottom-d.rect.Top)
	p := &Canvas{HDC: d.dc}
	if w < 8 || h < 3 {
		return
	}
	accent := toolAccent(widgetDesign(r.tool))
	if r.tool == "mimi" || r.tool == "mimi-chat" {
		accent = comicGold
	}
	if r.danger {
		accent = mixComic(comicPink, dRGB(255, 143, 157), 100)
	}
	rim := mixComic(comicBase, comicTrim, 142)
	p.fill(x, y, w, h, comicBase)
	p.fill(x, y, r.dp(1), h, rim)
	p.fill(x+w-r.dp(1), y, r.dp(1), h, rim)
	if r.divider {
		p.line(x+r.dp(10), y+h/2, x+w-r.dp(10), y+h/2, rim, 1)
		return
	}
	if r.first && h >= r.dp(32) {
		// The material header has dedicated space, never overlays a label.
		hh := r.dp(8)
		p.fill(x+r.dp(2), y, w-r.dp(4), hh, mixComic(comicBase, comicTrim, 41))
		drawFrameOrnament(d.dc, pickerRect{x + r.dp(13), y, r.dp(90), hh}, r.theme, studioLane{}, .34, 0)
		drawFrameOrnament(d.dc, pickerRect{x + w - r.dp(97), y, r.dp(84), hh}, r.theme, studioLane{}, .64, 1)
		y += hh
		h -= hh
	}
	hot := d.flags&1 != 0
	disabled := d.flags&6 != 0
	if hot {
		a, b, c, e := x+r.dp(4), y+r.dp(2), w-r.dp(8), h-r.dp(4)
		studioShape(p, a, b, c, e, r.dp(8), mixComic(cardAlt, accent, 103))
		studioShape(p, a+r.dp(2), b+r.dp(1), c-r.dp(4), e-r.dp(2), r.dp(6), mixComic(comicBase, accent, 65))
	} else if r.first || r.last {
		yy := y
		if r.last {
			yy += h - r.dp(1)
		}
		p.fill(x, yy, w, r.dp(1), rim)
	}
	cy := y + h/2
	glyph := x + r.dp(20)
	fg := comicPaper
	if disabled {
		fg = muted
	}
	if r.danger && !disabled {
		fg = mixComic(comicPaper, accent, 95)
	}
	if d.flags&8 != 0 {
		p.line(glyph-r.dp(5), cy, glyph-r.dp(1), cy+r.dp(4), accent, r.dp(2))
		p.line(glyph-r.dp(1), cy+r.dp(4), glyph+r.dp(6), cy-r.dp(4), accent, r.dp(2))
	} else if r.danger {
		p.line(glyph-r.dp(4), cy-r.dp(4), glyph+r.dp(5), cy+r.dp(5), accent, r.dp(2))
		p.line(glyph-r.dp(4), cy+r.dp(4), glyph+r.dp(5), cy-r.dp(5), accent, r.dp(2))
	} else if r.tool == "mimi" || r.tool == "mimi-chat" {
		p.rounded(glyph-r.dp(5), cy-r.dp(3), r.dp(11), r.dp(9), r.dp(4), accent)
		for _, dx := range []int{-5, -1, 3} {
			p.circle(glyph+r.dp(dx), cy-r.dp(5), r.dp(1), accent)
		}
	} else {
		drawToolIcon(p, r.tool, glyph, cy, r.dp(15), accent)
	}
	right := r.dp(54)
	if r.sub {
		right = r.dp(45)
	}
	p.rawText(r.label, x+r.dp(36), y, w-r.dp(36)-right, h, r.dp(15), fg, hot, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
	if hot && !r.sub {
		drawFrameOrnament(d.dc, pickerRect{x + w - r.dp(45), cy - r.dp(4), r.dp(38), r.dp(8)}, r.theme, studioLane{}, .48, 1)
	} else if r.sub {
		x0 := x + w - r.dp(19)
		p.line(x0-r.dp(4), cy-r.dp(4), x0, cy, fg, r.dp(2))
		p.line(x0, cy, x0-r.dp(4), cy+r.dp(4), fg, r.dp(2))
	}
}

func (a *Application) mimiPickerPopup(hwnd uintptr) {
	if a.webAddOpen {
		return
	}
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	label := mimiDesktopToggleLabel(a.mimiPet.showing)
	if a.mimiPet.showing {
		label = mimiCloseMenuLabel()
	}
	cmd := uintptr(7)
	if a.mimiPet.showing {
		cmd = 6
	}
	pAppendMenu.Call(menu, MF_STRING, cmd, uintptr(unsafe.Pointer(str(label))))
	pAppendMenu.Call(menu, MF_STRING, 1, uintptr(unsafe.Pointer(str(uiPick("開啟咪咪助手", "开启咪咪助手", "Open Mimi assistant", "ミミのアシスタントを開く")))))
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	switch themedPopup(menu, TPM_RETURNCMD|TPM_RIGHTBUTTON, pt, hwnd, "mimi") {
	case 6, 7:
		a.toggleMimiPet()
	case 1:
		a.openMimiAssistant()
	}
}
func mimiCloseMenuLabel() string {
	return uiPick("關閉桌面咪咪", "关闭桌面咪咪", "Close desktop Mimi", "デスクトップのミミを閉じる")
}
