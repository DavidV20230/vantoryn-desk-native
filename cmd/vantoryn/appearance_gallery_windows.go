//go:build windows

package main

import (
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

const appearanceClass = "VantorynDeskAppearanceGallery"
const galleryFirst = 6
const galleryRemoveFirst = 1000
const galleryApplyFirst = 2000
const galleryPreviewTimer = 96
const galleryTop = 93
const galleryBottomPad = 50

var gallery struct {
	h, owner              uintptr
	bg, personal, buttons bool
	items                 []state.PersonalBackground
	removeArmed, notice   string
	hot, press, focus     int
	dragging              bool
	scroll, wheel         int
	scrolling             bool
	thumbGrab             int
	dragStart             POINT
	dragRect              RECT
	demoAt, hoverAt       time.Time
	demoTile              int
}
var galleryCallback uintptr

func (a *Application) openAppearanceGallery(owner uintptr, pt POINT, background bool) {
	if gallery.h != 0 {
		if gallery.bg != background || gallery.personal || gallery.buttons {
			gallerySwitchTab(gallery.h, background)
			gallery.focus, gallery.hot = -1, -1
			invalidate(gallery.h)
		}
		pSetForegroundWindow.Call(gallery.h)
		return
	}
	if galleryCallback == 0 {
		cb := syscall.NewCallback(appearanceProc)
		if winClass(appearanceClass, cb) != nil {
			return
		}
		galleryCallback = cb
	}
	r := workArea(owner)
	w, h := min(920, int(r.Right-r.Left)-16), min(718, int(r.Bottom-r.Top)-16)
	if w < 320 || h < 290 {
		return
	}
	x := clamp(int(r.Left)+(int(r.Right-r.Left)-w)/2, int(r.Left)+8, int(r.Right)-w-8)
	y := clamp(int(r.Top)+(int(r.Bottom-r.Top)-h)/2, int(r.Top)+8, int(r.Bottom)-h-8)
	gallery.owner, gallery.bg = owner, background
	gallery.demoAt, gallery.hoverAt, gallery.demoTile = time.Time{}, time.Time{}, -1
	gallery.personal, gallery.buttons, gallery.items = false, false, nil
	gallery.removeArmed, gallery.notice = "", ""
	gallery.hot, gallery.press, gallery.focus = -1, -1, -1
	gallery.dragging, gallery.scrolling = false, false
	gallery.scroll, gallery.wheel = 0, 0
	gallery.h = makeWindow(appearanceClass, "Vantoryn Desk · "+uiText("主題與背景"), x, y, w, h, WS_EX_TOOLWINDOW, WS_POPUP, owner)
	if gallery.h == 0 {
		return
	}
	if a.store != nil {
		gallery.scroll = galleryRevealTile(w, h, background, galleryFirst+galleryCurrentTile(a.store.Snapshot(), background), 0)
	}
	pShowWindow.Call(gallery.h, SW_SHOW)
	pUpdateWindow.Call(gallery.h)
	pSetForegroundWindow.Call(gallery.h)
	pSetFocus.Call(gallery.h)
}

func galleryTileCount(bg bool, personal ...int) int {
	if len(personal) > 0 {
		return personal[0]
	}
	if bg {
		return len(studioBackdrops)
	}
	return len(studioThemes)
}

func galleryColumns(w int) int {
	if w >= 610 {
		return 2
	}
	return 1
}

func galleryViewport(w, h int) pickerRect {
	return pickerRect{14, galleryTop, max(0, w-43), max(0, h-galleryTop-galleryBottomPad)}
}

func galleryTileHeight(view pickerRect, cols int) int {
	width := (view.W - (cols-1)*12) / cols
	return min(clamp(width*53/100+37, 168, 258), max(90, view.H-8))
}

func galleryScrollMax(w, h int, bg bool, personal ...int) int {
	view, cols := galleryViewport(w, h), galleryColumns(w)
	rows := (galleryTileCount(bg, personal...) + cols - 1) / cols
	return max(0, rows*(galleryTileHeight(view, cols)+12)-12-view.H)
}

func galleryRects(w, h int, bg bool) []pickerRect {
	return galleryRectsAt(w, h, bg, 0)
}

func galleryRectsAt(w, h int, bg bool, scroll int, personal ...int) []pickerRect {
	n := galleryTileCount(bg, personal...)
	const gap = 12
	view, cols := galleryViewport(w, h), galleryColumns(w)
	scroll = clamp(scroll, 0, galleryScrollMax(w, h, bg, personal...))
	tabW := min(148, (w-52)/4)
	tab := func(index int) pickerRect { return pickerRect{14 + index*(tabW+8), 49, tabW, 31} }
	a := []pickerRect{tab(0), tab(2), {w - 49, 12, 33, 28}, {14, h - 38, min(185, w/2-22), 27}, tab(3), tab(1)}
	pw := view.W - gap*(cols-1)
	height := galleryTileHeight(view, cols)
	for i := 0; i < n; i++ {
		c, r := i%cols, i/cols
		rowCount := min(cols, n-r*cols)
		center := (view.W - (pw*rowCount/cols + (rowCount-1)*gap)) / 2
		a = append(a, pickerRect{view.X + center + c*gap + pw*c/cols, view.Y + r*(gap+height) - scroll, pw*(c+1)/cols - pw*c/cols, height})
	}
	if bg || len(personal) > 0 {
		a = append(a, pickerRect{w - min(140, w/3) - 14, h - 38, min(140, w/3), 27})
	}
	return a
}

func galleryRevealTile(w, h int, bg bool, index, scroll int, personal ...int) int {
	index = galleryDemoIndex(index)
	if index < galleryFirst || index >= galleryFirst+galleryTileCount(bg, personal...) {
		return scroll
	}
	v := galleryViewport(w, h)
	r := galleryRectsAt(w, h, bg, scroll, personal...)[index]
	if r.Y < v.Y {
		scroll += r.Y - v.Y
	} else if r.Y+r.H > v.Y+v.H {
		scroll += r.Y + r.H - v.Y - v.H
	}
	return clamp(scroll, 0, galleryScrollMax(w, h, bg, personal...))
}

func galleryPersonalCount() []int {
	if gallery.personal {
		return []int{len(gallery.items)}
	}
	return nil
}

func galleryPersonalRemoveRect(tile pickerRect) pickerRect {
	return pickerRect{tile.X + tile.W - 91, tile.Y + tile.H - 33, 83, 27}
}

func galleryHit(w, h int, bg bool, scroll, x, y int, personal ...int) int {
	inView := galleryViewport(w, h).contains(x, y)
	for i, r := range galleryRectsAt(w, h, bg, scroll, personal...) {
		if i >= galleryFirst && i < galleryFirst+galleryTileCount(bg, personal...) {
			if !inView {
				continue
			}
			if len(personal) > 0 && galleryPersonalRemoveRect(r).contains(x, y) {
				return galleryRemoveFirst + i - galleryFirst
			}
		}
		if i >= galleryFirst && i < galleryRemoveFirst && !bg && len(personal) == 0 && inView && galleryApplyRect(r).contains(x, y) {
			return galleryApplyFirst + i
		}
		if r.contains(x, y) {
			return i
		}
	}
	return -1
}

func galleryScrollBar(w, h int, bg bool, scroll int, personal ...int) (pickerRect, pickerRect) {
	v := galleryViewport(w, h)
	track := pickerRect{w - 23, v.Y, 13, v.H}
	maxScroll := galleryScrollMax(w, h, bg, personal...)
	if maxScroll == 0 {
		return pickerRect{}, pickerRect{}
	}
	th := clamp(v.H*v.H/(v.H+maxScroll), 29, v.H)
	ty := v.Y + clamp(scroll, 0, maxScroll)*(v.H-th)/maxScroll
	return track, pickerRect{track.X + 1, ty, track.W - 2, th}
}

func gallerySetScroll(hwnd uintptr, value int) {
	w, h := getClient(hwnd)
	gallery.scroll = clamp(value, 0, galleryScrollMax(w, h, gallery.bg, galleryPersonalCount()...))
	gallery.hot, gallery.press = -1, -1
	invalidate(hwnd)
}

func gallerySwitchTab(hwnd uintptr, bg bool, personal ...bool) {
	gallerySelectTab(hwnd, bg, len(personal) > 0 && personal[0], false)
}

func gallerySelectTab(hwnd uintptr, bg, wantPersonal, buttons bool) {
	if gallery.bg == bg && gallery.personal == wantPersonal && gallery.buttons == buttons {
		invalidate(hwnd)
		return
	}
	gallery.bg, gallery.personal, gallery.buttons = bg, wantPersonal, buttons
	gallery.demoAt, gallery.hoverAt, gallery.demoTile = time.Time{}, time.Time{}, -1
	pKillTimer.Call(hwnd, galleryPreviewTimer)
	gallery.items = nil
	gallery.removeArmed, gallery.notice = "", ""
	gallery.focus, gallery.hot, gallery.press = -1, -1, -1
	gallery.scroll, gallery.wheel = 0, 0
	if app != nil && app.store != nil {
		w, h := getClient(hwnd)
		c := app.store.Snapshot()
		index := galleryCurrentTile(c, bg)
		if wantPersonal {
			gallery.items = c.PersonalBackgrounds
			index = c.PersonalBackgroundIndex(c.BackgroundPath)
		}
		gallery.scroll = galleryRevealTile(w, h, bg, galleryFirst+index, 0, galleryPersonalCount()...)
	}
	invalidate(hwnd)
}

func appearanceProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		// Gallery previews are always static. The active preset still animates
		// in its own main/compositor window according to the user's setting.
		paintDoubleBuffered(hwnd, paintAppearanceGallery, nil)
		return 0
	case 0x317, 0x318: // WM_PRINT and WM_PRINTCLIENT
		w, h := getClient(hwnd)
		if wp != 0 {
			paintAppearanceGallery(&Canvas{HDC: wp, W: w, H: h})
		}
		return 0
	case WM_TIMER:
		if wp == galleryPreviewTimer {
			if gallery.bg || gallery.personal || (gallery.hoverAt.IsZero() && (gallery.demoAt.IsZero() || time.Since(gallery.demoAt) > 1250*time.Millisecond)) {
				pKillTimer.Call(hwnd, galleryPreviewTimer)
			}
			invalidate(hwnd)
			return 0
		}
	case WM_MOUSEWHEEL:
		gallery.wheel += int(int16(wp >> 16))
		notches := gallery.wheel / 120
		gallery.wheel %= 120
		if notches != 0 {
			gallerySetScroll(hwnd, gallery.scroll-notches*102)
		}
		return 0
	case WM_MOUSEMOVE, WM_LBUTTONDOWN, WM_LBUTTONUP:
		w, h := getClient(hwnd)
		x, y := int(int16(lp)), int(int16(lp>>16))
		track, thumb := galleryScrollBar(w, h, gallery.bg, gallery.scroll, galleryPersonalCount()...)
		if gallery.scrolling {
			switch msg {
			case WM_MOUSEMOVE:
				travel := track.H - thumb.H
				if travel > 0 {
					target := clamp(y-gallery.thumbGrab-track.Y, 0, travel)
					gallerySetScroll(hwnd, target*galleryScrollMax(w, h, gallery.bg, galleryPersonalCount()...)/travel)
				}
			case WM_LBUTTONUP:
				gallery.scrolling = false
				pReleaseCapture.Call()
			}
			return 0
		}
		if msg == WM_LBUTTONDOWN && track.contains(x, y) {
			if thumb.contains(x, y) {
				gallery.scrolling = true
				gallery.thumbGrab = y - thumb.Y
				pSetCapture.Call(hwnd)
			} else {
				step := max(64, galleryViewport(w, h).H-55)
				if y < thumb.Y {
					step = -step
				}
				gallerySetScroll(hwnd, gallery.scroll+step)
			}
			return 0
		}
		if msg == WM_LBUTTONDOWN && y >= 0 && y < 46 && (x < w-52 || y > 42) {
			gallery.dragStart = POINT{int32(x), int32(y)}
			pStudioClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&gallery.dragStart)))
			gallery.dragRect = getRect(hwnd)
			gallery.dragging = true
			pSetCapture.Call(hwnd)
			return 0
		}
		if gallery.dragging {
			if msg == WM_LBUTTONUP {
				gallery.dragging = false
				pReleaseCapture.Call()
			} else if msg == WM_MOUSEMOVE {
				pt := POINT{int32(x), int32(y)}
				pStudioClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
				toX := gallery.dragRect.Left + pt.X - gallery.dragStart.X
				toY := gallery.dragRect.Top + pt.Y - gallery.dragStart.Y
				pSetWindowPos.Call(hwnd, 0, signed(int(toX)), signed(int(toY)), 0, 0, SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE)
			}
			return 0
		}
		idx := galleryHit(w, h, gallery.bg, gallery.scroll, x, y, galleryPersonalCount()...)
		switch msg {
		case WM_MOUSEMOVE:
			if idx != gallery.hot {
				gallery.hot = idx
				gallery.hoverAt = time.Time{}
				if !gallery.bg && idx >= galleryFirst && idx < galleryRemoveFirst {
					gallery.hoverAt = time.Now()
					pSetTimer.Call(hwnd, galleryPreviewTimer, 40, 0)
				}
				invalidate(hwnd)
			}
			t := trackMouseEvent{Size: uint32(unsafe.Sizeof(trackMouseEvent{})), Flags: TME_LEAVE, Hwnd: hwnd}
			pTrackMouse.Call(uintptr(unsafe.Pointer(&t)))
		case WM_LBUTTONDOWN:
			gallery.press, gallery.focus = idx, -1
			pSetCapture.Call(hwnd)
			invalidate(hwnd)
		case WM_LBUTTONUP:
			pressed := gallery.press
			gallery.press = -1
			pReleaseCapture.Call()
			if idx >= 0 && idx == pressed {
				galleryDispatchActivate(hwnd, idx)
			} else {
				invalidate(hwnd)
			}
		}
		return 0
	case 0x0215, 0x001f: // WM_CAPTURECHANGED / WM_CANCELMODE
		gallery.dragging, gallery.scrolling = false, false
		if gallery.press >= 0 {
			gallery.press = -1
			invalidate(hwnd)
		}
		return 0
	case WM_MOUSELEAVE:
		gallery.hoverAt = time.Time{}
		gallery.hot = -1
		invalidate(hwnd)
		return 0
	case WM_KEYDOWN:
		w, h := getClient(hwnd)
		n := len(galleryRectsAt(w, h, gallery.bg, gallery.scroll, galleryPersonalCount()...))
		switch wp {
		case VK_ESCAPE:
			pDestroyWindow.Call(hwnd)
			return 0
		case 9:
			dir := 1
			if v, _, _ := pGetKeyState.Call(16); v&0x8000 != 0 {
				dir = -1
			}
			if gallery.focus < 0 && dir < 0 {
				gallery.focus = 0
			}
			order := []int{0, 5, 1, 4, 2, 3}
			for i := galleryFirst; i < n; i++ {
				order = append(order, i)
				if !gallery.bg && i < galleryFirst+len(studioThemes) {
					order = append(order, galleryApplyFirst+i)
				}
			}
			at := -1
			for i, v := range order {
				if v == gallery.focus {
					at = i
					break
				}
			}
			gallery.focus = order[(at+dir+len(order))%len(order)]
		case 37, 38, 39, 40:
			gallery.focus = galleryDemoIndex(gallery.focus)
			count := galleryTileCount(gallery.bg, galleryPersonalCount()...)
			if count == 0 {
				return 0
			}
			step := 1
			switch wp {
			case 37:
				step = -1
			case 38:
				step = -galleryColumns(w)
			case 40:
				step = galleryColumns(w)
			}
			if f := gallery.focus - galleryFirst; f < 0 || f >= count {
				gallery.focus = galleryFirst + galleryCurrentTile(app.store.Snapshot(), gallery.bg)
				if gallery.personal {
					snapshot := app.store.Snapshot()
					gallery.focus = galleryFirst + max(0, snapshot.PersonalBackgroundIndex(snapshot.BackgroundPath))
				}
			} else {
				gallery.focus = galleryFirst + clamp(f+step, 0, count-1)
			}
		case 33, 34: // Page Up / Page Down
			step := max(64, galleryViewport(w, h).H-55)
			if wp == 33 {
				step = -step
			}
			gallery.focus = -1
			gallerySetScroll(hwnd, gallery.scroll+step)
			return 0
		case 36, 35: // Home / End
			gallery.focus = galleryFirst
			if wp == 35 {
				gallery.focus += max(0, galleryTileCount(gallery.bg, galleryPersonalCount()...)-1)
			}
		case 46: // Delete, with inline confirmation like the remove button.
			if gallery.personal && gallery.focus >= galleryFirst && gallery.focus < galleryFirst+len(gallery.items) {
				galleryActivate(hwnd, galleryRemoveFirst+gallery.focus-galleryFirst)
			}
			return 0
		case 13, 32:
			if gallery.focus >= 0 {
				galleryDispatchActivate(hwnd, gallery.focus)
			}
			return 0
		default:
			return 0
		}
		gallery.scroll = galleryRevealTile(w, h, gallery.bg, gallery.focus, gallery.scroll, galleryPersonalCount()...)
		invalidate(hwnd)
		return 0
	case WM_CLOSE:
		pDestroyWindow.Call(hwnd)
		return 0
	case WM_DESTROY:
		pKillTimer.Call(hwnd, galleryPreviewTimer)
		if gallery.h == hwnd {
			gallery.h = 0
			releasePersonalGalleryPreviews()
			gallery.items = nil
			gallery.personal, gallery.buttons = false, false
			gallery.removeArmed = ""
		}
		return 0
	}
	v, _, _ := pDefWndProc.Call(hwnd, uintptr(msg), wp, lp)
	return v
}

func galleryCurrentTile(cfg state.Config, bg bool) int {
	if bg {
		for i, v := range studioBackdrops {
			if v.key == cfg.ComicBackdrop {
				return i
			}
		}
	} else {
		for i, v := range studioThemes {
			if v.key == cfg.ComicTheme {
				return i
			}
		}
	}
	return 0
}

func galleryDispatchActivate(hwnd uintptr, i int) {
	if i >= galleryApplyFirst {
		galleryActivate(hwnd, i-galleryApplyFirst)
		return
	}
	if !gallery.bg && !gallery.personal && i >= galleryFirst && i < galleryFirst+len(studioThemes) {
		gallery.demoAt, gallery.demoTile = time.Now(), i
		pSetTimer.Call(hwnd, galleryPreviewTimer, 40, 0)
		invalidate(hwnd)
		return
	}
	galleryActivate(hwnd, i)
}

func galleryActivate(hwnd uintptr, i int) {
	switch i {
	case 0, 1:
		gallerySwitchTab(hwnd, i == 1)
	case 2:
		pDestroyWindow.Call(hwnd)
	case 3:
		app.saveStudioAppearance(hwnd, func(c *state.Config) { c.StudioStill = !c.StudioStill })
		invalidate(hwnd)
	case 4:
		gallerySwitchTab(hwnd, true, true)
	case 5:
		gallerySelectTab(hwnd, false, false, true)
	default:
		k := i - galleryFirst
		if gallery.personal {
			galleryPersonalActivate(hwnd, i)
			return
		}
		if gallery.bg {
			if k == len(studioBackdrops) {
				gallerySwitchTab(hwnd, true, true)
				galleryPersonalActivate(hwnd, galleryFirst+len(gallery.items))
				return
			}
			if k < 0 || k >= len(studioBackdrops) {
				return
			}
			if studioBackdrops[k].key == "" && !state.IsPersonalBackgroundPath(app.store.Snapshot().BackgroundPath) {
				gallerySwitchTab(hwnd, true, true)
				return
			}
			if !app.saveStudioAppearance(hwnd, func(c *state.Config) { c.ComicBackdrop = studioBackdrops[k].key }) {
				return
			}
		} else {
			if k < 0 || k >= len(studioThemes) {
				return
			}
			if !app.saveStudioAppearance(hwnd, func(c *state.Config) {
				if gallery.buttons {
					applyStudioButtonPreset(c, studioThemes[k].key)
				} else {
					applyStudioPreset(c, studioThemes[k].key)
				}
			}) {
				return
			}
		}
		if gallery.buttons {
			invalidate(hwnd)
			return
		}
		pDestroyWindow.Call(hwnd)
	}
}

func paintAppearanceGallery(p *Canvas) {
	w, h := p.W, p.H
	cfg := app.store.Snapshot()
	rects := galleryRectsAt(w, h, gallery.bg, gallery.scroll, galleryPersonalCount()...)
	view := galleryViewport(w, h)
	p.fill(0, 0, w, h, comicInk)
	p.fill(0, 0, w, 2, comicTrim)
	p.fitLabel(uiText("主題與背景"), pickerRect{51, 9, w - 102, 31}, 22, 14, comicPaper, true, DT_CENTER)
	p.fill(14, 83, w-28, 1, border)
	motionLabel := uiPick("套用後動畫：開啟", "应用后动画：开启", "Applied motion: On", "適用後の動き：オン")
	if cfg.StudioStill {
		motionLabel = uiPick("套用後動畫：關閉", "应用后动画：关闭", "Applied motion: Off", "適用後の動き：オフ")
	}
	controls := []string{uiPick("全部主題樣式", "全部主题样式", "Full themes", "セットテーマ"), "背景圖片", "×", motionLabel, uiPick("我的圖片", "我的图片", "My images", "マイ画像"), uiPick("按鈕主題樣式", "按钮主题样式", "Button styles", "ボタンスタイル")}
	for i, r := range rects {
		hot := i == galleryDemoIndex(gallery.hot) || i == galleryDemoIndex(gallery.focus)
		base := comicBase
		if i < galleryFirst || gallery.bg && i == len(rects)-1 {
			label := uiPick("＋ 新增圖片", "＋ 添加图片", "＋ Add images", "＋ 画像を追加")
			if i < galleryFirst {
				label = controls[i]
			}
			if i == 0 && !gallery.bg && !gallery.buttons || i == 1 && gallery.bg && !gallery.personal || i == 4 && gallery.personal || i == 5 && gallery.buttons {
				base = comicBlue
			}
			if hot {
				base = comicBlueHi
			}
			if i == gallery.press {
				base = cardAlt
			}
			p.rounded(r.X, r.Y, r.W, r.H, 6, base)
			p.fitLabel(uiText(label), pickerRect{r.X + 4, r.Y + 1, r.W - 8, r.H - 2}, 14, 9, comicPaper, true, DT_CENTER)
			continue
		}
		if r.Y >= view.Y+view.H || r.Y+r.H <= view.Y {
			continue
		}
		clip, _, _ := pSaveDC.Call(p.HDC)
		if clip != 0 {
			pIntersectClipRect.Call(p.HDC, signed(view.X), signed(view.Y), signed(view.X+view.W), signed(view.Y+view.H))
		} else if r.Y < view.Y || r.Y+r.H > view.Y+view.H {
			continue
		}
		k := i - galleryFirst
		if gallery.personal {
			paintPersonalGalleryCard(p, r, cfg, k, i)
			if clip != 0 {
				pRestoreDC.Call(p.HDC, signed(-1))
			}
			continue
		}
		var label, key, path string
		theme := studioStyle
		var selected bool
		if gallery.bg {
			v := studioBackdrops[k]
			label, key = v.label, v.key
			selected = cfg.ComicBackdrop == v.key
			switch key {
			case "match":
				key = themeSceneKey(cfg.ComicTheme)
			}
		} else {
			v := studioThemes[k]
			label, key, theme = v.label, v.backdrop, v.key
			selected = cfg.ComicTheme == v.key && (gallery.buttons || cfg.ComicBackdrop == "match" || cfg.ComicBackdrop == v.backdrop)
		}
		frame := border
		if scene := sceneFor(key); scene.label != "" {
			frame = mixComic(border, scene.shades[3], 105)
		}
		if selected {
			frame = comicGold
		}
		if hot {
			frame = comicPaper
			base = comicBlue
		}
		if i == gallery.press {
			base = comicBlueHi
		}
		cardSilhouette(p, r, theme, frame)
		cardSilhouette(p, pickerRect{r.X + 2, r.Y + 2, r.W - 4, r.H - 4}, theme, base)
		available := r.W - 24
		if selected {
			available -= 15
		}
		line1, line2 := galleryCaption(p.HDC, uiText(label), available)
		footer := 26
		if line2 != "" {
			footer = 36
		}
		footer = min(footer, max(15, r.H-3))
		extra := 0
		if !gallery.bg {
			extra = 36
		}
		art := pickerRect{r.X + 10, r.Y + 6, r.W - 20, r.H - footer - 7 - extra}
		phase := .37
		demoOn := gallery.demoTile == i && !gallery.demoAt.IsZero() && time.Since(gallery.demoAt) < 1250*time.Millisecond
		if demoOn || (i == gallery.hot && !gallery.hoverAt.IsZero()) {
			phase = frameLoop(float64(time.Now().UnixMilli()%1040) / 1040)
		}
		var mini pickerRect
		if !gallery.bg && !gallery.buttons && art.H >= 65 {
			mh := min(46, art.H/3+3)
			mini = pickerRect{art.X, art.Y + art.H - mh, art.W, mh}
			art.H -= mh + 5
		}
		if art.W >= 12 && art.H >= 12 {
			switch {
			case gallery.buttons:
				paintGalleryButtonPreview(p, art, theme, phase, hot, i == gallery.press || demoOn)
			case sceneFor(key).label != "":
				p.fill(art.X, art.Y, art.W, art.H, base)
				drawContainedStudioScene(p, art, key, 255, base)
			case path != "" && path != "none":
				var plate studioBuffer
				if plate.open(p.HDC, art.W, art.H) {
					thumb := &Canvas{HDC: plate.dc, W: art.W, H: art.H}
					thumb.fill(0, 0, art.W, art.H, base)
					drawWallpaperWithAlpha(thumb, path, 255)
					pBitBlt.Call(p.HDC, signed(art.X), signed(art.Y), uintptr(art.W), uintptr(art.H), plate.dc, 0, 0, SRCCOPY)
					plate.clear()
				}
			default:
				p.fill(art.X, art.Y, art.W, art.H, mixComic(base, comicInk, 100))
			}
		}
		if mini.W > 0 {
			galleryThemeCanvas(p, theme, func(c *Canvas) { paintMiniThemeWidget(c, mini, theme, phase) })
		}
		if !gallery.bg {
			apply := galleryApplyRect(r)
			shade := comicBlue
			if gallery.hot == galleryApplyFirst+i || gallery.focus == galleryApplyFirst+i {
				shade = comicBlueHi
			}
			if gallery.press == galleryApplyFirst+i {
				shade = cardAlt
			}
			p.rounded(apply.X, apply.Y, apply.W, apply.H, 5, shade)
			label := uiPick("套用全部主題", "应用全部主题", "Apply full theme", "セットを適用")
			if gallery.buttons {
				label = uiPick("套用按鈕樣式", "应用按钮样式", "Apply button style", "ボタンを適用")
			}
			p.fitLabel(label, pickerRect{apply.X + 4, apply.Y + 1, apply.W - 8, apply.H - 2}, 14, 10, comicPaper, true, DT_CENTER)
		}
		cap := pickerRect{r.X + 7, r.Y + r.H - footer - extra, r.W - 14, footer - 5}
		p.rounded(cap.X, cap.Y, cap.W, cap.H, 5, comicBase)
		if selected && cap.W >= 45 {
			// The marker lives in the caption gutter, never over the image.
			p.circle(cap.X+cap.W-7, cap.Y+cap.H/2, 3, comicGold)
			cap.W -= 14
		}
		if line2 == "" {
			p.fitLabel(line1, pickerRect{cap.X + 3, cap.Y, cap.W - 6, cap.H}, 15, 10, comicPaper, true, DT_CENTER)
		} else {
			half := cap.H / 2
			p.fitLabel(line1, pickerRect{cap.X + 3, cap.Y, cap.W - 6, half}, 13, 9, comicPaper, true, DT_CENTER)
			p.fitLabel(line2, pickerRect{cap.X + 3, cap.Y + half, cap.W - 6, cap.H - half}, 12, 9, muted, true, DT_CENTER)
		}
		if clip != 0 {
			pRestoreDC.Call(p.HDC, signed(-1))
		}
	}
	track, thumb := galleryScrollBar(w, h, gallery.bg, gallery.scroll, galleryPersonalCount()...)
	if track.H > 0 {
		p.rounded(track.X, track.Y, track.W, track.H, 6, comicBase)
		thumbColor := comicTrim
		if app != nil && app.store != nil {
			thumbColor = scrollbarThumb(app.store.Snapshot(), comicTrim)
		}
		p.rounded(thumb.X, thumb.Y, thumb.W, thumb.H, 6, thumbColor)
	}
	p.fill(14, h-galleryBottomPad+4, w-28, 1, border)
	if gallery.personal && len(gallery.items) == 0 {
		p.text(uiPick("還沒有圖片。按右下角「新增圖片」，可一次選多張。", "还没有图片。点击右下角「添加图片」，可以一次选多张。", "No images yet. Use Add images to choose one or more.", "画像はまだありません。右下の「画像を追加」から複数選択できます。"), view.X+18, view.Y+16, view.W-36, min(110, view.H), 16, comicPaper, true, DT_CENTER|0x10 /* DT_WORDBREAK */)
	}
	if w >= 560 && (!gallery.personal || gallery.notice == "") {
		label := uiPick("預覽不套用 · 點下方按鈕套用", "预览不应用 · 点击下方按钮应用", "Preview first · apply with the button", "プレビュー · 下のボタンで適用")
		if gallery.bg {
			label = "只更換背景 · 保留按鈕"
		}
		if gallery.personal {
			label = uiPick("點圖套用 · 可一次新增多張", "点击套用 · 可批量添加", "Click to apply · add multiple at once", "クリックで適用 · 複数追加可")
		}
		if gallery.buttons {
			label = uiPick("只更換按鈕 · 保留背景", "只更换按钮 · 保留背景", "Buttons only · keep wallpaper", "ボタンのみ · 背景を保持")
		}
		p.fitLabel(uiText(label), pickerRect{207, h - 38, max(1, w-386), 27}, 13, 10, muted, false, DT_CENTER)
	}
	if gallery.notice != "" && gallery.personal {
		// Reuse the reserved hint lane, never paint over the motion or add button.
		left, right := rects[3].X+rects[3].W+8, w-14
		if len(rects) > galleryFirst {
			right = min(right, rects[len(rects)-1].X-8)
		}
		p.fitLabel(uiText(gallery.notice), pickerRect{left, h - 38, right - left, 27}, 13, 10, comicPaper, false, DT_CENTER)
	}
}

func galleryCaption(dc uintptr, label string, width int) (string, string) {
	if first, second, ok := strings.Cut(label, "｜"); ok {
		return strings.TrimSpace(first), strings.TrimSpace(second)
	}
	if int(nativeLabelExtent(dc, label, 15, true).X) <= width {
		return label, ""
	}
	// English should break between words; a CJK-only title can break at a rune.
	runes := []rune(label)
	best, score := 0, int(^uint(0)>>1)
	word := strings.Contains(label, " ")
	for i := 1; i < len(runes); i++ {
		if word && runes[i] != ' ' {
			continue
		}
		l, r := strings.TrimSpace(string(runes[:i])), strings.TrimSpace(string(runes[i:]))
		w := max(int(nativeLabelExtent(dc, l, 13, true).X), int(nativeLabelExtent(dc, r, 12, true).X))
		if w < score {
			best, score = i, w
		}
	}
	if best > 0 {
		return strings.TrimSpace(string(runes[:best])), strings.TrimSpace(string(runes[best:]))
	}
	return label, ""
}
