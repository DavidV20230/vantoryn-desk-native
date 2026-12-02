//go:build windows

package main

func galleryApplyRect(r pickerRect) pickerRect {
	return pickerRect{r.X + 9, r.Y + r.H - 34, r.W - 18, 26}
}
func galleryDemoIndex(i int) int {
	if i >= galleryApplyFirst {
		return i - galleryApplyFirst
	}
	return i
}

// Draw the actual silhouette, button material, selection badge, and upper/lower
// lane vocabulary, with a copy of Canvas that cannot register active actions.
func galleryThemeCanvas(p *Canvas, theme string, draw func(*Canvas)) {
	previous := studioStyle
	installStudioPalette(theme)
	defer installStudioPalette(previous)
	c := *p
	c.motion = nil
	draw(&c)
}

func galleryTracks(p *Canvas, r pickerRect, theme string, phase float64) {
	if r.W < 22 || r.H < 12 {
		return
	}
	colors := [2]uintptr{comicMint, comicPink}
	for row := 0; row < 2; row++ {
		lane := pickerRect{r.X + 4, r.Y + 3 + row*(r.H-9), r.W - 8, 4}
		p.fill(lane.X, lane.Y, lane.W, lane.H, comicBase)
		paintStudioTrack(p.HDC, lane, colors[row], func(emit studioTrackSink) {
			studioThemeTrack(theme, lane.W, lane.H, frameLoop(phase+float64(row)*.47), row, emit)
		})
	}
}

func paintGalleryButtonPreview(p *Canvas, r pickerRect, theme string, phase float64, isHot, isDown bool) {
	galleryThemeCanvas(p, theme, func(c *Canvas) {
		c.fill(r.X, r.Y, r.W, r.H, comicInk)
		if r.W < 50 || r.H < 39 {
			return
		}
		labels := []string{
			uiPick("一般", "默认", "Rest", "通常"),
			uiPick("滑過", "悬停", "Hover", "ホバー"),
			uiPick("按下", "按下", "Press", "押下"),
		}
		states := []studioInput{{enter: 1, release: -1}, {hot: true, enter: .48, release: -1}, {hot: true, down: true, enter: 1, release: -1}}
		if isHot {
			states[1].enter = .14 + .81*phase
			states[1].release = phase
		}
		if isDown {
			states[2].release = phase
			states[2].enter = .4
		}
		previewLabel := uiPick("按鈕試玩 · 不套用", "按钮试用 · 不应用", "Try controls · not applied", "お試し · 適用しない")
		labelsTop := r.Y + 5
		// Captions have a dedicated lane; at short sizes hide only the
		// introductory hint instead of drawing it over the three state labels.
		buttonY := r.Y + 18
		if r.H >= 70 {
			c.fitLabel(previewLabel, pickerRect{r.X + 7, labelsTop, r.W - 14, 16}, 13, 10, comicPaper, true, DT_CENTER)
			buttonY = r.Y + 42
		}
		w := (r.W - 16) / 3
		head := [3]string{"全選", "市場模式", "開啟已選 3 個"}
		buttonH := min(43, max(18, min(r.H/3, r.Y+r.H-buttonY-3)))
		for i, v := range states {
			x := r.X + 8 + i*w
			c.fitLabel(labels[i], pickerRect{x, buttonY - 16, w - 4, 14}, 12, 9, comicPaper, false, DT_CENTER)
			b := pickerRect{x, buttonY, w - 5, buttonH}
			drawStudioButtonPose(c, b, head[i], false, 13, v, true)
			// Replace the simulated height difference with a fixed-lane light
			// signal, without flattening each theme's silhouette or badge.
			if b.W >= 30 && i != 0 {
				lo, hi := b.X+8, b.X+b.W-11
				y := b.Y + b.H - 7
				if i == 1 {
					x := lo + int(phase*float64(max(0, hi-lo-9)))
					c.fill(x, y, min(9, hi-x), 2, comicMint)
				} else {
					c.fill(lo, y, max(0, hi-lo), 2, mixComic(comicPink, comicPaper, 84))
				}
			}
		}
		if ry := buttonY + buttonH + 7; ry+22 <= r.Y+r.H {
			b := pickerRect{r.X + 9, ry, r.W - 18, r.Y + r.H - ry - 7}
			paintMiniThemeWidget(c, b, theme, phase)
		}
	})
}
func paintMiniThemeWidget(p *Canvas, r pickerRect, theme string, phase float64) {
	if r.W < 54 || r.H < 17 {
		return
	}
	// This is the widget's rectangular scale preview, not the wallpaper.
	p.rounded(r.X, r.Y, r.W, r.H, 4, comicTrim)
	in := pickerRect{r.X + 2, r.Y + 2, r.W - 4, r.H - 4}
	p.rounded(in.X, in.Y, in.W, in.H, 3, cardAlt)
	galleryTracks(p, in, theme, phase)
	icon := min(33, r.H-17)
	if icon >= 9 {
		b := pickerRect{r.X + r.W - icon - 8, r.Y + (r.H-icon)/2, icon, icon}
		drawPickerSelection(p, r, b, theme, true, cardAlt)
	}
	q := pickerRect{in.X + 9, in.Y + 7, max(10, in.W*2/5), max(6, in.H-14)}
	if q.H > 8 {
		for i, v := range []int{1, 3, 2, 5, 4, 6} {
			x := q.X + i*(q.W/7)
			n := max(2, q.H*v/8)
			p.fill(x, q.Y+q.H-n, max(2, q.W/18), n, comicGold)
		}
	}
}
