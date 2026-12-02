//go:build windows

package main

import "unsafe"

const fittedTextFlags = DT_SINGLELINE | DT_VCENTER | DT_END_ELLIPSIS

type localizedExtentKey struct {
	label string
	size  int
	bold  bool
}

// Stable labels are measured by the same Win32 font and flags used for output.
// Capped to avoid accumulating personal filenames or incoming widget titles.
var localizedExtents = make(map[localizedExtentKey]POINT)

func nativeLabelExtent(dc uintptr, label string, size int, bold bool) POINT {
	k := localizedExtentKey{label, size, bold}
	if r, ok := localizedExtents[k]; ok {
		return r
	}
	old, _, _ := pSelectObject.Call(dc, getFont(size, bold))
	var r RECT
	pDrawText.Call(dc, uintptr(unsafe.Pointer(str(label))), signed(-1), uintptr(unsafe.Pointer(&r)), DT_SINGLELINE|DT_NOPREFIX|0x400)
	pSelectObject.Call(dc, old)
	out := POINT{r.Right - r.Left, r.Bottom - r.Top}
	if len(localizedExtents) >= 4096 {
		clear(localizedExtents)
	}
	localizedExtents[k] = out
	return out
}

func nativeFittedSize(dc uintptr, label string, box pickerRect, preferred, floor int, bold bool) int {
	floor = min(floor, preferred)
	for size := preferred; size >= floor; size-- {
		if nativeLabelFits(dc, label, box, size, bold) {
			return size
		}
	}
	return floor
}

func nativeLabelFits(dc uintptr, label string, box pickerRect, size int, bold bool) bool {
	r := nativeLabelExtent(dc, label, size, bold)
	return int(r.X) <= box.W && int(r.Y) <= box.H
}

func (p *Canvas) fitLabel(label string, box pickerRect, preferred, floor int, color uintptr, bold bool, align uint32) {
	if label == "" || box.W < 1 || box.H < 1 {
		return
	}
	size := nativeFittedSize(p.HDC, label, box, preferredInterfaceFont(preferred), floor, bold)
	p.drawTextAtSize(label, box.X, box.Y, box.W, box.H, size, color, bold, align|fittedTextFlags)
}

func singleLineInterfaceFont(dc uintptr, label string, box pickerRect, base, target int, bold bool) int {
	floor := min(base, max(8, base*3/4))
	return nativeFittedSize(dc, label, box, min(target, max(floor, box.H)), floor, bold)
}
