//go:build windows

package main

const guideResumePracticeMessage = 0x8000 + 0x5d0

var (
	guideGetWindowRgn     = user32.NewProc("GetWindowRgn")
	guideOffsetRgn        = gdi32.NewProc("OffsetRgn")
	guideExtSelectClipRgn = gdi32.NewProc("ExtSelectClipRgn")
)

func (a *Application) guideOwnsPicker(hwnd uintptr) bool {
	return hwnd == a.hwnd && guide != nil && guide.a == a && guide.spot != nil && guide.spot.active
}

// Each bubble is an opaque child within the app. On Win32 a parent without
// WS_CLIPCHILDREN can otherwise blit over it on every frame of Mimi's walk.
// Subtract just this child's shaped region; the other native child controls
// still need the custom background supplied by the application.
func (a *Application) clipGuideChild(parent, dc uintptr) {
	clip := func(h uintptr, r pickerRect) {
		if !guideHostVisible(h) || r.W <= 0 || r.H <= 0 {
			return
		}
		rg, _, _ := pCreateRoundRectRgn.Call(0, 0, uintptr(r.W+1), uintptr(r.H+1), 24, 24)
		if rg == 0 {
			return
		}
		defer pDeleteObject.Call(rg)
		if n, _, _ := guideGetWindowRgn.Call(h, rg); n == 0 {
			return
		}
		guideOffsetRgn.Call(rg, signed(r.X), signed(r.Y))
		guideExtSelectClipRgn.Call(dc, rg, 4) // RGN_DIFF
	}
	if a.guideOwnsPicker(parent) {
		clip(guide.h, guide.spot.bubble)
	}
	if p := practiceActive; p != nil && p.a == a && p.parent == parent && p.visible {
		clip(p.hwnd, p.layout)
	}
}
