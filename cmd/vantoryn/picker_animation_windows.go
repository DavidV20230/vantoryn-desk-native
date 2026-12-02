//go:build windows

package main

import "unsafe"

// Animating the full vector control center on every resize frame repeatedly
// creates GDI brushes/fonts and forces the Windows window manager to lay out
// a large layered surface. Capture the last rendered frame once and stretch
// it during the 250 ms transition; perform the accurate vector repaint at end.
func (a *Application) snapshotPickerFrame() {
	a.releasePickerFrame()
	if a.hwnd == 0 {
		return
	}
	w, h := getClient(a.hwnd)
	if w < 1 || h < 1 {
		return
	}
	hdc, _, _ := pGetDC.Call(a.hwnd)
	if hdc == 0 {
		return
	}
	defer pReleaseDC.Call(a.hwnd, hdc)
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	if mem == 0 {
		return
	}
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
	if bmp == 0 {
		pDeleteDC.Call(mem)
		return
	}
	old, _, _ := pSelectObject.Call(mem, bmp)
	if old == 0 {
		pDeleteObject.Call(bmp)
		pDeleteDC.Call(mem)
		return
	}
	pBitBlt.Call(mem, 0, 0, uintptr(w), uintptr(h), hdc, 0, 0, SRCCOPY)
	a.zoomSnapshotDC, a.zoomSnapshotBitmap, a.zoomSnapshotOld = mem, bmp, old
	a.zoomSnapshotWidth, a.zoomSnapshotHeight = w, h
}

func (a *Application) paintPickerSnapshot(p *Canvas) bool {
	if a.zoomSnapshotDC == 0 || a.zoomSnapshotWidth < 1 || a.zoomSnapshotHeight < 1 {
		return false
	}
	// COLORONCOLOR keeps the temporary snapshot fast; final frame is drawn
	// with normal high quality GDI text and rounded cards.
	pSetStretchBltMode.Call(p.HDC, 3)
	ok, _, _ := pStretchBlt.Call(p.HDC, 0, 0, uintptr(p.W), uintptr(p.H), a.zoomSnapshotDC, 0, 0, uintptr(a.zoomSnapshotWidth), uintptr(a.zoomSnapshotHeight), SRCCOPY)
	return ok != 0
}

func (a *Application) releasePickerFrame() {
	if a.zoomSnapshotDC != 0 {
		if a.zoomSnapshotOld != 0 {
			pSelectObject.Call(a.zoomSnapshotDC, a.zoomSnapshotOld)
		}
		if a.zoomSnapshotBitmap != 0 {
			pDeleteObject.Call(a.zoomSnapshotBitmap)
		}
		pDeleteDC.Call(a.zoomSnapshotDC)
	}
	a.zoomSnapshotDC, a.zoomSnapshotBitmap, a.zoomSnapshotOld = 0, 0, 0
	a.zoomSnapshotWidth, a.zoomSnapshotHeight = 0, 0
}

// During preset zoom use the captured bitmap DIRECTLY in WM_PAINT. The old
// path allocated a full-size temporary GDI bitmap and BitBlt'd it on every
// 16-ms timer tick, which caused very visible jank on large monitors.
func (a *Application) paintPickerSnapshotDirect(hwnd uintptr) bool {
	if a.zoomSnapshotDC == 0 || a.zoomSnapshotWidth < 1 || a.zoomSnapshotHeight < 1 {
		return false
	}
	var ps PAINTSTRUCT
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return false
	}
	w, h := getClient(hwnd)
	a.paintPickerSnapshot(&Canvas{HDC: hdc, W: w, H: h})
	pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	return true
}
