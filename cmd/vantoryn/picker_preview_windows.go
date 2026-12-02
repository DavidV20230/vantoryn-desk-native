//go:build windows

package main

// A real background preview, never an unrelated fixed portrait. Drawing into
// a small memory surface means the thumbnail respects original aspect ratio
// without leaking the wallpaper outside its card.
func drawPickerWallpaperPreview(p *Canvas, g pickerGeometry, r pickerRect, pattern, path string) {
	if r.W < 8 || r.H < 8 {
		return
	}
	dc, _, _ := pCreateCompatibleDC.Call(p.HDC)
	if dc == 0 {
		return
	}
	defer pDeleteDC.Call(dc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(p.HDC, uintptr(r.W), uintptr(r.H))
	if bmp == 0 {
		return
	}
	old, _, _ := pSelectObject.Call(dc, bmp)
	defer func() { pSelectObject.Call(dc, old); pDeleteObject.Call(bmp) }()
	b := studioPhotoButton(r)
	footerH := b.H
	if r.H-footerH < 2 {
		return
	}
	thumb := &Canvas{HDC: dc, W: r.W, H: r.H - footerH}
	thumb.fill(0, 0, thumb.W, thumb.H, cardAlt)
	if pattern != "" {
		drawContainedStudioScene(thumb, pickerRect{0, 0, thumb.W, thumb.H}, pattern, 255, cardAlt)
	} else if path != "" && path != "none" {
		drawWallpaperWithAlpha(thumb, path, 255)
	} else {
		comicPreviewEmpty(thumb)
	}
	// Visible interaction target instead of Preview 16's nearly invisible +.

	pBitBlt.Call(p.HDC, uintptr(r.X), uintptr(r.Y), uintptr(r.W), uintptr(thumb.H), dc, 0, 0, SRCCOPY)
	label := uiPick("背景預覽", "背景预览", "Preview", "背景プレビュー")
	pickerRailButton(p, g, b, label, "", false, false)
}
