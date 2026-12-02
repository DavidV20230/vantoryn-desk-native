//go:build windows

package main

const widgetScrollbarGutter = 22

// A fixed titlebar plus an offscreen virtual document gives small widgets an
// accessible content viewport without scaling text to unreadable sizes.
// Widgets containing native EDIT controls use their existing adaptive layout.
func (a *Application) paintWidgetWithScroll(p *Canvas, id string) {
	_, collapsed := a.dockStatus(id)
	docH := a.widgetDocumentHeight(id, p.W, p.H)
	if collapsed || docH <= p.H {
		a.paintWidget(p, id)
		return
	}
	// Reserve a real gutter so the scrollbar never obscures labels.
	const gutter = widgetScrollbarGutter
	contentW := max(80, p.W-gutter)
	docH = a.widgetDocumentHeight(id, contentW, p.H)
	if docH <= p.H {
		a.paintWidget(p, id)
		return
	}
	mem, _, _ := pCreateCompatibleDC.Call(p.HDC)
	if mem == 0 {
		a.paintWidget(p, id)
		return
	}
	defer pDeleteDC.Call(mem)
	bitmap, _, _ := pCreateCompatibleBitmap.Call(p.HDC, uintptr(contentW), uintptr(docH))
	if bitmap == 0 {
		a.paintWidget(p, id)
		return
	}
	old, _, _ := pSelectObject.Call(mem, bitmap)
	defer func() { pSelectObject.Call(mem, old); pDeleteObject.Call(bitmap) }()
	virtual := &Canvas{HDC: mem, W: contentW, H: docH, motion: p.motion, motionAt: p.motionAt, motionClip: pickerRect{0, 0, contentW, p.H}, motionHeader: widgetScrollStart(id), motionOffset: clampScroll(a.scrollOffsets[id], docH, p.H)}
	a.paintWidget(virtual, id)
	// Fixed header keeps close, lock and compact controls reachable while
	// the lower part of the document moves.
	header := widgetScrollStart(id)
	offset := clampScroll(a.scrollOffsets[id], docH, p.H)
	pBitBlt.Call(p.HDC, 0, 0, uintptr(contentW), uintptr(header), mem, 0, 0, SRCCOPY)
	p.fill(contentW, 0, p.W-contentW, header, backdrop)
	pBitBlt.Call(p.HDC, 0, uintptr(header), uintptr(contentW), uintptr(p.H-header), mem, 0, uintptr(header+offset), SRCCOPY)
	p.fill(contentW, header, p.W-contentW, p.H-header, backdrop)
	trackH := p.H - header - 15
	if trackH > 40 {
		trackY := header + 8
		p.rounded(p.W-18, trackY, 4, trackH, 2, cardAlt)
		thumb := (p.H - header) * trackH / (docH - header)
		if thumb < 22 {
			thumb = 22
		}
		if thumb > trackH {
			thumb = trackH
		}
		position := offset * (trackH - thumb) / scrollLimit(docH, p.H)
		p.rounded(p.W-19, trackY+position, 6, thumb, 3, scrollbarThumb(a.store.Snapshot(), purple))
	}
}

// Click or drag in the reserved gutter. The 9px right resize handle remains
// reserved for eight-direction native window resizing.
func (a *Application) scrollWidgetAt(id string, hwnd uintptr, pointerY int) {
	w, h := getClient(hwnd)
	docH := a.widgetDocumentHeight(id, max(80, w-widgetScrollbarGutter), h)
	if docH <= h {
		return
	}
	header := widgetScrollStart(id)
	trackY := header + 8
	trackH := h - header - 15
	if trackH <= 40 {
		return
	}
	thumb := (h - header) * trackH / max(1, docH-header)
	thumb = clamp(thumb, 22, trackH)
	room := trackH - thumb
	offset := clamp((pointerY-trackY-thumb/2)*scrollLimit(docH, h)/max(1, room), 0, scrollLimit(docH, h))
	a.scrollOffsets[id] = offset
	a.layoutEditor(id, hwnd)
	invalidate(hwnd)
}
func (a *Application) scrollGutterHit(id string, hwnd uintptr, x, y int) bool {
	if id == "" || id == "_picker" || id == "news" || id == "todo" {
		return false
	}
	if _, collapsed := a.dockStatus(id); collapsed {
		return false
	}
	w, h := getClient(hwnd)
	if x < w-widgetScrollbarGutter || x >= w-9 || y < widgetScrollStart(id)+3 || y >= h-7 {
		return false
	}
	return a.widgetDocumentHeight(id, max(80, w-widgetScrollbarGutter), h) > h
}
