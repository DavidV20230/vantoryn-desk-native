package main

// fitImageContain returns a centered destination rectangle with the complete
// source image visible at any window aspect ratio.
func fitImageContain(imageW, imageH, windowW, windowH int) (x, y, width, height int) {
	if imageW <= 0 || imageH <= 0 || windowW <= 0 || windowH <= 0 {
		return 0, 0, 0, 0
	}
	width, height = windowW, windowH
	if int64(imageW)*int64(windowH) > int64(imageH)*int64(windowW) {
		height = max(1, int(int64(windowW)*int64(imageH)/int64(imageW)))
	} else {
		width = max(1, int(int64(windowH)*int64(imageW)/int64(imageH)))
	}
	return (windowW - width) / 2, (windowH - height) / 2, width, height
}

// cropImageCover returns the source rectangle to draw when a user background
// must fill a window without stretching faces or other content. It crops only
// the excess area, keeping the image centered across any aspect ratio.
func cropImageCover(imageW, imageH, windowW, windowH int) (x, y, width, height int) {
	if imageW <= 0 || imageH <= 0 || windowW <= 0 || windowH <= 0 {
		return 0, 0, 0, 0
	}
	width, height = imageW, imageH
	if int64(imageW)*int64(windowH) > int64(imageH)*int64(windowW) {
		width = max(1, int(int64(imageH)*int64(windowW)/int64(windowH)))
		x = (imageW - width) / 2
	} else {
		height = max(1, int(int64(imageW)*int64(windowH)/int64(windowW)))
		y = (imageH - height) / 2
	}
	return
}
