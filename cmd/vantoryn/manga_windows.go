//go:build windows

package main

import (
	"time"
	"unsafe"
)

const comicFXTimer = 31

var (
	comicInk      = dRGB(9, 11, 21)
	comicBase     = dRGB(19, 24, 46)
	comicBlue     = dRGB(35, 48, 85)
	comicBlueHi   = dRGB(51, 66, 109)
	comicTrim     = dRGB(112, 139, 198)
	comicPaper    = dRGB(250, 241, 222)
	comicGold     = dRGB(255, 201, 93)
	comicPink     = dRGB(243, 108, 158)
	comicMint     = dRGB(116, 231, 213)
	comicPolygon  = gdi32.NewProc("Polygon")
	comicSysParam = user32.NewProc("SystemParametersInfoW")
)

func (p *Canvas) comicPoly(vertices []POINT, c uintptr) {
	if len(vertices) < 3 {
		return
	}
	brush, _, _ := pCreateSolidBrush.Call(c)
	if brush == 0 {
		return
	}
	defer pDeleteObject.Call(brush)
	pen, _, _ := pCreatePen.Call(PS_SOLID, 1, c)
	if pen == 0 {
		return
	}
	defer pDeleteObject.Call(pen)
	ob, _, _ := pSelectObject.Call(p.HDC, brush)
	op, _, _ := pSelectObject.Call(p.HDC, pen)
	comicPolygon.Call(p.HDC, uintptr(unsafe.Pointer(&vertices[0])), uintptr(len(vertices)))
	pSelectObject.Call(p.HDC, op)
	pSelectObject.Call(p.HDC, ob)
}
func (p *Canvas) comicCut(x, y, w, h, k int, c uintptr) {
	if w < 2 || h < 2 {
		return
	}
	k = max(1, min(k, min(w-1, h-1)/2))
	r, b := x+w-1, y+h-1
	p.comicPoly([]POINT{{int32(x + k), int32(y)}, {int32(r), int32(y)}, {int32(r), int32(b - k)}, {int32(r - k), int32(b)}, {int32(x), int32(b)}, {int32(x), int32(y + k)}}, c)
}
func comicPanel(p *Canvas, x, y, w, h int, fill, outline uintptr) {
	if w < 8 || h < 8 {
		return
	}
	shadow := 3
	if studioStyle == "linen" {
		shadow = 1
	}
	studioShape(p, x+shadow, y+shadow+1, w-shadow, h-shadow-1, 8, comicInk)
	studioShape(p, x, y, w-shadow, h-shadow-1, 8, outline)
	studioShape(p, x+2, y+2, w-shadow-4, h-shadow-5, 6, fill)
}

type studioInput struct {
	hot, down      bool
	enter, release float64 // enter settles at 1, release is -1 when inactive
}

func (p *Canvas) comicInput(r pickerRect) studioInput {
	v := studioInput{enter: 1, release: -1}
	if p.motion == nil {
		return v
	}
	clip := p.motionClip
	if r.Y >= p.motionHeader {
		r.Y -= p.motionOffset
		clip = intersectComicRect(clip, pickerRect{0, p.motionHeader, p.W, clip.H})
	}
	r = intersectComicRect(r, clip)
	if r.W < 2 || r.H < 2 {
		return v
	}
	m := p.motion
	m.zones = append(m.zones, r)
	v.hot, v.down = m.hot == r, m.held == r && m.hot == r
	if v.hot {
		if t, ok := motionProgress(p.motionAt, m.hoverAt, m.hoverFor); ok {
			v.enter = t
		}
	}
	if r == m.flash {
		if t, ok := motionProgress(p.motionAt, m.start, m.releaseFor); ok {
			v.release = t
		}
	}
	return v
}
func (p *Canvas) comicZone(r pickerRect) (bool, bool, int) {
	v := p.comicInput(r)
	if v.release >= 0 {
		return v.hot, v.down, 12 - int(v.release*12)
	}
	return v.hot, v.down, 0
}
func comicButton(p *Canvas, x, y, w, h int, label string, active bool, size int) {
	if w < 14 || h < 12 {
		return
	}
	r := pickerRect{x, y, w, h}
	drawStudioButton(p, r, label, active, size, p.comicInput(r))
}
func comicBand(p *Canvas, w, h int, big bool, color uintptr) {
	if h < 18 || w < 38 {
		return
	}
	studioShape(p, 2, 2, w-4, h-5, 10, comicBase)
	if studioStyle == "linen" {
		p.line(9, h-4, w-10, h-4, comicTrim, 1)
		return
	}
	p.line(9, h-4, w-10, h-4, color, 2)
	// Sparse dot screen sits behind the title area, never under body data.
	var edge int
	if big {
		edge = w - 218
	} else {
		edge = w - 127
	}
	left := max(50, edge-79)
	if key := studioTextureKey(studioStyle); key != "" {
		paintStudioTexture(p, key, max(52, edge-195), 5, min(195, edge-52), h-10, comicBlueHi)
		return
	}
	for y := 7; y < h-9; y += 7 {
		for x := left + (y%2)*3; x < edge; x += 8 {
			p.fill(x, y, 2, 2, comicBlueHi)
		}
	}
	if big && edge-left >= 60 {
		for i := 0; i < 3; i++ {
			ctx := edge - 9 - i*12
			p.line(ctx-17, h-11, ctx-2, h-30, color, 1)
		}
	}
}

func comicMotionAllowed() bool {
	var allow int32
	ok, _, _ := comicSysParam.Call(0x1042, 0, uintptr(unsafe.Pointer(&allow)), 0)
	return ok == 0 || allow != 0
}

func (a *Application) comicFor(hwnd uintptr) *comicMotion {
	if a.comic == nil {
		a.comic = make(map[uintptr]*comicMotion)
	}
	m := a.comic[hwnd]
	if m == nil {
		m = &comicMotion{}
		a.comic[hwnd] = m
	}
	return m
}
func (a *Application) comicBegin(p *Canvas, hwnd uintptr) {
	p.motion = a.comicFor(hwnd)
	p.motion.zones = p.motion.zones[:0]
	p.motionClip = pickerRect{0, 0, p.W, p.H}
	p.motionHeader = p.H + 1
	p.motionAt = time.Now()
	if hwnd == a.hwnd {
		p.trackFrameOrnaments("_picker")
	} else {
		p.trackFrameOrnaments(a.windows[hwnd])
	}
}
func (a *Application) comicMove(hwnd uintptr, x, y int) {
	m := a.comic[hwnd]
	if m == nil || a.sizingWindow == hwnd {
		return
	}
	if !m.tracking && len(m.zones) > 0 {
		// Only ask Windows to track a real cursor. Queued mouse messages on
		// a disconnected desktop can still be painted, but tracking a
		// non-existent cursor generates an immediate spurious leave.
		var cursor POINT
		if ok, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok != 0 {
			e := trackMouseEvent{Flags: 2, Hwnd: hwnd}
			e.Size = uint32(unsafe.Sizeof(e))
			ok, _, _ := pTrackMouse.Call(uintptr(unsafe.Pointer(&e)))
			m.tracking = ok != 0
		}
	}
	if m.move(x, y) {
		if m.hot.W > 0 && comicMotionAllowed() {
			m.hoverAt = time.Now()
			m.hoverFor = studioTiming(studioStyle).hover
			a.armStudioTimer(hwnd, m)
		}
		invalidate(hwnd)
	}
}
func (a *Application) armStudioTimer(hwnd uintptr, m *comicMotion) {
	if !m.timer {
		id, _, _ := pSetTimer.Call(hwnd, comicFXTimer, 17, 0)
		m.timer = id != 0
	}
}
func (a *Application) comicLeave(hwnd uintptr) {
	if m := a.comic[hwnd]; m != nil {
		redraw := m.hot.W > 0 || m.held.W > 0
		m.hot, m.held, m.tracking = pickerRect{}, pickerRect{}, false
		m.hoverAt = time.Time{}
		if redraw {
			invalidate(hwnd)
		}
	}
}
func (a *Application) comicClick(hwnd uintptr, x, y int, down bool) {
	m := a.comic[hwnd]
	if m == nil {
		return
	}
	if down {
		if m.press(x, y) {
			invalidate(hwnd)
		}
		return
	}
	redraw, animate := m.release(x, y, time.Now(), m.held.W > 0 && comicMotionAllowed())
	if animate {
		m.releaseFor = studioTiming(studioStyle).release
		a.armStudioTimer(hwnd, m)
	}
	if redraw {
		invalidate(hwnd)
	}
}
func (a *Application) comicKeyboardClick(hwnd uintptr, x, y int) {
	m := a.comic[hwnd]
	if m == nil || !comicMotionAllowed() {
		return
	}
	if r := comicHit(m.zones, x, y); r.W > 0 {
		m.flash, m.start = r, time.Now()
		m.releaseFor = studioTiming(studioStyle).release
		a.armStudioTimer(hwnd, m)
		invalidate(hwnd)
	}
}
func (a *Application) comicTick(hwnd uintptr) {
	m := a.comic[hwnd]
	if m == nil {
		pKillTimer.Call(hwnd, comicFXTimer)
		return
	}
	now := time.Now()
	_, hover := motionProgress(now, m.hoverAt, m.hoverFor)
	_, release := motionProgress(now, m.start, m.releaseFor)
	if !hover && !release {
		pKillTimer.Call(hwnd, comicFXTimer)
		m.timer = false
		m.flash, m.start, m.hoverAt = pickerRect{}, time.Time{}, time.Time{}
	}
	invalidate(hwnd)
}

func comicToolColor(id string) uintptr {
	switch id {
	case "clock", "calendar", "weather", "news":
		return comicGold
	case "stocks", "crypto", "market", "system", "cleaner":
		return comicMint
	case "gaming", "report", "dock", "dnd":
		return comicPink
	default:
		return comicTrim
	}
}
func comicToolLabel(id string) string {
	switch id {
	case "clock", "calendar", "weather", "news":
		return "LIFE  /  日常"
	case "stocks", "crypto", "market":
		return "MARKET  /  行情"
	case "gaming", "report":
		return "PLAY  /  遊戲"
	case "todo", "note", "focus":
		return "STUDIO  /  工作"
	default:
		return "DESK  /  工具"
	}
}

func comicPreviewEmpty(p *Canvas) {
	w, h := p.W, p.H
	p.fill(0, 0, w, h, comicBase)
	cx, cy := w/2, h/2-8
	r := min(31, min(w, h)/4)
	if r < 12 {
		return
	}
	for row := 9; row < h-24; row += 9 {
		for col := 8 + (row/9%2)*4; col < w-5; col += 9 {
			if (col-cx)*(col-cx)+(row-cy)*(row-cy) > r*r {
				p.fill(col, row, 2, 2, comicBlueHi)
			}
		}
	}
	p.line(cx-r-11, cy+r/2, cx+r+11, cy-r/2, comicPink, 2)
	p.circle(cx, cy, r+4, comicBlue)
	p.circle(cx, cy, r, comicGold)
	cat := []POINT{{int32(cx - r/2), int32(cy - r/4)}, {int32(cx - r/2), int32(cy - 3*r/4)}, {int32(cx - r/5), int32(cy - r/2)}, {int32(cx + r/5), int32(cy - r/2)}, {int32(cx + r/2), int32(cy - 3*r/4)}, {int32(cx + r/2), int32(cy + r/4)}, {int32(cx + r/4), int32(cy + r/2)}, {int32(cx - r/4), int32(cy + r/2)}, {int32(cx - r/2), int32(cy + r/4)}}
	p.comicPoly(cat, comicInk)
	for _, delta := range []int{-r / 5, r / 5} {
		p.circle(cx+delta, cy-r/10, max(1, r/13), comicMint)
	}
	p.fill(cx-1, cy+r/9, 3, 2, comicPink)
	if h > 125 {
		p.text("尚未設定背景", 1, cy+r+10, w-2, 16, 10, comicPaper, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
}
func comicCardCorners(p *Canvas, x, y, w, h int) {
	if p.motion == nil || w < 120 || h < 54 || studioStyle == "linen" || studioStyle == "mochi" {
		return
	}
	c := comicTrim
	p.line(x+3, y+12, x+3, y+4, c, 1)
	p.line(x+3, y+4, x+13, y+4, c, 1)
	p.line(x+w-4, y+h-14, x+w-4, y+h-5, c, 1)
	p.line(x+w-4, y+h-5, x+w-14, y+h-5, c, 1)
}
