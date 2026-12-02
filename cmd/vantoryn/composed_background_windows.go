//go:build windows

package main

var pComposedViewportOrigin = gdi32.NewProc("SetViewportOrgEx")

// The header is an opaque UI layer, so fit artwork into the visible content
// below it. The same contain transform is used in the gallery and sidebar.
func paintComposedWindowBackground(p *Canvas, frame pickerRect, pattern, path string, alpha uint8, resizing bool) {
	if frame.W < 2 || frame.H < 2 || alpha == 0 {
		return
	}
	if pattern != "" {
		drawStudioScene(p, frame, pattern, int(alpha))
		return
	}
	if path == "" || path == "none" {
		return
	}
	saved, _, _ := pSaveDC.Call(p.HDC)
	if saved == 0 {
		drawWallpaperWithAlpha(p, path, alpha)
		return
	}
	defer pRestoreDC.Call(p.HDC, signed(-1))
	pIntersectClipRect.Call(p.HDC, signed(frame.X), signed(frame.Y), signed(frame.X+frame.W), signed(frame.Y+frame.H))
	pComposedViewportOrigin.Call(p.HDC, signed(frame.X), signed(frame.Y), 0)
	body := *p
	body.W, body.H = frame.W, frame.H
	if resizing {
		drawWallpaperDuringResize(&body, path, alpha)
	} else {
		drawWallpaperWithAlpha(&body, path, alpha)
	}
}

// On a scrollable detail panel, measure the image against the visible window,
// not the taller offscreen document. Paint the fixed header and the visible
// slice separately so scrolling content does not scroll the background away.
func paintWidgetWallpaper(p *Canvas, pattern, path string, alpha uint8, resizing bool) {
	height := p.H
	if p.motionClip.H > 0 && p.motionClip.H < height {
		height = p.motionClip.H
	}
	frame := pickerRect{0, 57, p.W, max(0, height-57)}
	if p.motionOffset <= 0 || p.motionHeader >= height || frame.H < 2 || (pattern == "" && (path == "" || path == "none")) {
		paintComposedWindowBackground(p, frame, pattern, path, alpha, resizing)
		return
	}
	draw := func(top, bottom, offset int) {
		if top >= bottom {
			return
		}
		saved, _, _ := pSaveDC.Call(p.HDC)
		if saved == 0 {
			return
		}
		defer pRestoreDC.Call(p.HDC, saved)
		pIntersectClipRect.Call(p.HDC, 0, signed(top), uintptr(p.W), signed(bottom))
		r := frame
		r.Y += offset
		paintComposedWindowBackground(p, r, pattern, path, alpha, resizing)
	}
	draw(frame.Y, p.motionHeader, 0)
	draw(max(frame.Y, p.motionHeader)+p.motionOffset, height+p.motionOffset, p.motionOffset)
}
