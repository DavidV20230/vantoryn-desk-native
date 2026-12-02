//go:build windows

package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"math"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	ink       = dRGB(231, 229, 248)
	muted     = dRGB(157, 157, 191)
	subtle    = dRGB(111, 118, 154)
	backdrop  = dRGB(11, 14, 28)
	sidebar   = dRGB(21, 29, 53)
	panel     = dRGB(23, 27, 48)
	card      = dRGB(27, 37, 65)
	cardAlt   = dRGB(32, 45, 77)
	purple    = dRGB(139, 92, 246)
	purpleLow = dRGB(58, 42, 98)
	border    = dRGB(71, 91, 141)
	teal      = dRGB(71, 210, 195)
	good      = dRGB(75, 193, 129)
	red       = dRGB(237, 100, 126)
	fontCache = map[int]uintptr{}
	fontMu    sync.Mutex
)

type Canvas struct {
	HDC                        uintptr
	W, H                       int
	PanelAlpha                 uint8
	tool                       toolDesign
	motion                     *comicMotion
	motionAt                   time.Time
	motionClip                 pickerRect
	motionHeader, motionOffset int
}

var pPanelAlphaBlend = syscall.NewLazyDLL("msimg32.dll").NewProc("AlphaBlend")
var pExtSelectClipRgn = gdi32.NewProc("ExtSelectClipRgn")

// Blend a panel over the owner's photo without fading its text. A rounded
// region clips the stretched 1px solid bitmap, so large widgets need neither
// a full temporary image nor a per-pixel alpha pass on every timer tick.
func (p *Canvas) roundedPanel(x, y, w, h, rad int, c uintptr) bool {
	if p.PanelAlpha == 0 || p.PanelAlpha == 255 {
		return false
	}
	region, _, _ := pCreateRoundRectRgn.Call(signed(x), signed(y), signed(x+w+1), signed(y+h+1), uintptr(rad*2), uintptr(rad*2))
	mem, _, _ := pCreateCompatibleDC.Call(p.HDC)
	bmp, _, _ := pCreateCompatibleBitmap.Call(p.HDC, 1, 1)
	if region == 0 || mem == 0 || bmp == 0 {
		if region != 0 {
			pDeleteObject.Call(region)
		}
		if bmp != 0 {
			pDeleteObject.Call(bmp)
		}
		if mem != 0 {
			pDeleteDC.Call(mem)
		}
		return false
	}
	old, _, _ := pSelectObject.Call(mem, bmp)
	brush, _, _ := pCreateSolidBrush.Call(c)
	r := RECT{0, 0, 1, 1}
	pFillRect.Call(mem, uintptr(unsafe.Pointer(&r)), brush)
	pDeleteObject.Call(brush)
	saved, _, _ := pSaveDC.Call(p.HDC)
	if saved != 0 {
		pExtSelectClipRgn.Call(p.HDC, region, 1) // RGN_AND, preserve scroll clips
		pPanelAlphaBlend.Call(p.HDC, signed(x), signed(y), uintptr(w), uintptr(h), mem, 0, 0, 1, 1, uintptr(uint32(p.PanelAlpha)<<16))
		pRestoreDC.Call(p.HDC, signed(-1))
	}
	pSelectObject.Call(mem, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
	pDeleteObject.Call(region)
	return saved != 0
}

func getFont(size int, bold bool) uintptr {
	key := size
	if bold {
		key = -size
	}
	fontMu.Lock()
	defer fontMu.Unlock()
	if f := fontCache[key]; f != 0 {
		return f
	}
	weight := 400
	if bold {
		weight = 650
	}
	face := str("Microsoft JhengHei UI")
	h, _, _ := pCreateFont.Call(signed(-size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	fontCache[key] = h
	return h
}
func (p *Canvas) fill(x, y, w, h int, c uintptr) {
	if w < 1 || h < 1 {
		return
	}
	brush, _, _ := pCreateSolidBrush.Call(c)
	r := RECT{int32(x), int32(y), int32(x + w), int32(y + h)}
	pFillRect.Call(p.HDC, uintptr(unsafe.Pointer(&r)), brush)
	pDeleteObject.Call(brush)
}
func (p *Canvas) rounded(x, y, w, h, rad int, c uintptr) {
	if w <= 0 || h <= 0 {
		return
	}
	panelBody := (c == card || c == cardAlt || c == sidebar || c == panel)
	if panelBody && p.motion != nil && w >= 120 && h >= 54 {
		rad = min(rad, 6)
	}
	if panelBody && p.roundedPanel(x, y, w, h, rad, c) {
		comicCardCorners(p, x, y, w, h)
		drawToolCardTrim(p, x, y, w, h)
		return
	}
	br, _, _ := pCreateSolidBrush.Call(c)
	oldBr, _, _ := pSelectObject.Call(p.HDC, br)
	pen, _, _ := pCreatePen.Call(PS_SOLID, 1, c)
	oldPen, _, _ := pSelectObject.Call(p.HDC, pen)
	pRoundRect.Call(p.HDC, signed(x), signed(y), signed(x+w), signed(y+h), uintptr(rad*2), uintptr(rad*2))
	pSelectObject.Call(p.HDC, oldPen)
	pSelectObject.Call(p.HDC, oldBr)
	pDeleteObject.Call(pen)
	pDeleteObject.Call(br)
	if panelBody {
		comicCardCorners(p, x, y, w, h)
		drawToolCardTrim(p, x, y, w, h)
	}
}
func (p *Canvas) stroke(x, y, w, h, rad int, c uintptr) {
	if w <= 0 || h <= 0 {
		return
	}
	pen, _, _ := pCreatePen.Call(PS_SOLID, 1, c)
	oldPen, _, _ := pSelectObject.Call(p.HDC, pen)
	br, _, _ := pCreateSolidBrush.Call(backdrop)
	oldBr, _, _ := pSelectObject.Call(p.HDC, br) // use R2 mask? Draw rounded border by fill then inner fill elsewhere
	pRoundRect.Call(p.HDC, signed(x), signed(y), signed(x+w), signed(y+h), uintptr(rad*2), uintptr(rad*2))
	pSelectObject.Call(p.HDC, oldPen)
	pSelectObject.Call(p.HDC, oldBr)
	pDeleteObject.Call(pen)
	pDeleteObject.Call(br)
}
func (p *Canvas) text(s string, x, y, w, h, size int, c uintptr, bold bool, flags uint32) {
	p.rawText(uiText(s), x, y, w, h, size, c, bold, flags)
}
func (p *Canvas) rawText(s string, x, y, w, h, size int, c uintptr, bold bool, flags uint32) {
	if s == "" || w < 1 || h < 1 {
		return
	}
	target := preferredInterfaceFont(size)
	if flags&DT_SINGLELINE != 0 {
		// GDI line height can exceed the nominal pixel size even at 100%.
		// Fit within the existing box, without shrinking names to tiny type.
		size = singleLineInterfaceFont(p.HDC, s, pickerRect{W: w, H: h}, size, target, bold)
	} else if target > size {
		size = fitInterfaceFont(p.HDC, s, w, h, size, target, bold, flags)
	}
	p.drawTextAtSize(s, x, y, w, h, size, c, bold, flags)
}

func (p *Canvas) drawTextAtSize(s string, x, y, w, h, size int, c uintptr, bold bool, flags uint32) {
	font := getFont(size, bold)
	old, _, _ := pSelectObject.Call(p.HDC, font)
	pSetBkMode.Call(p.HDC, TRANSPARENT)
	pSetTextColor.Call(p.HDC, c)
	r := RECT{int32(x), int32(y), int32(x + w), int32(y + h)}
	pDrawText.Call(p.HDC, uintptr(unsafe.Pointer(str(s))), signed(-1), uintptr(unsafe.Pointer(&r)), uintptr(flags|DT_NOPREFIX))
	pSelectObject.Call(p.HDC, old)
}
func (p *Canvas) line(x1, y1, x2, y2 int, c uintptr, stroke int) {
	pen, _, _ := pCreatePen.Call(PS_SOLID, uintptr(stroke), c)
	old, _, _ := pSelectObject.Call(p.HDC, pen)
	pMoveToEx.Call(p.HDC, signed(x1), signed(y1), 0)
	pLineTo.Call(p.HDC, signed(x2), signed(y2))
	pSelectObject.Call(p.HDC, old)
	pDeleteObject.Call(pen)
}
func (p *Canvas) focusRect(x, y, w, h, thickness int, c uintptr) {
	if w < 1 || h < 1 {
		return
	}
	p.line(x, y, x+w, y, c, thickness)
	p.line(x+w, y, x+w, y+h, c, thickness)
	p.line(x+w, y+h, x, y+h, c, thickness)
	p.line(x, y+h, x, y, c, thickness)
}
func (p *Canvas) circle(x, y, r int, c uintptr) {
	br, _, _ := pCreateSolidBrush.Call(c)
	oldBr, _, _ := pSelectObject.Call(p.HDC, br)
	pen, _, _ := pCreatePen.Call(PS_SOLID, 1, c)
	oldPen, _, _ := pSelectObject.Call(p.HDC, pen)
	pEllipse.Call(p.HDC, signed(x-r), signed(y-r), signed(x+r), signed(y+r))
	pSelectObject.Call(p.HDC, oldPen)
	pSelectObject.Call(p.HDC, oldBr)
	pDeleteObject.Call(pen)
	pDeleteObject.Call(br)
}
func paintDoubleBuffered(hwnd uintptr, draw func(*Canvas), prepare func()) {
	w, h := getClient(hwnd)
	if w <= 0 || h <= 0 {
		return
	}
	m := app.comicFor(hwnd)
	sf := &m.studio
	var update RECT
	studioGetUpdate.Call(hwnd, uintptr(unsafe.Pointer(&update)), 0)
	u := studioRect(update)
	cached := sf.w == w && sf.h == h && sf.base.dc != 0
	titleMoving := cached && app.titleDragReusesFrame(hwnd)
	fast := titleMoving || cached && sf.pending.W > 0 && u.W > 0 && intersectComicRect(u, sf.pending) == u
	sf.pending = pickerRect{}
	if !fast && prepare != nil {
		prepare()
	}
	web := state.IsWebID(app.windows[hwnd])
	var ps PAINTSTRUCT
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if app != nil && hwnd == app.hwnd && app.mimiOpen {
		r := mimiOverlay(w, h).input
		y, eh := centerEditTextBox(r.Y, r.H)
		pExcludeClipRect.Call(hdc, signed(r.X), signed(y), signed(r.X+r.W), signed(y+eh))
	}
	if app != nil && hwnd == app.hwnd && !app.webAddOpen && !app.mimiOpen && !app.guideBlocksPicker(hwnd) {
		if field := app.selectorNative.controls[hwnd]["percent-0"]; field != nil {
			r := field.spec.rect
			pExcludeClipRect.Call(hdc, signed(r.X), signed(r.Y), signed(r.X+r.W), signed(r.Y+r.H))
		}
	}
	if app != nil && hwnd == app.hwnd && app.webAddOpen {
		r := app.addWebsiteRect()
		for _, top := range []int{r.y + 85, r.y + 151} {
			y, eh := centerEditTextBox(top, 32)
			pExcludeClipRect.Call(hdc, signed(r.x+24), signed(y), signed(r.x+r.w-24), signed(y+eh))
		}
	}

	if web {
		if v := app.webViews[app.windows[hwnd]]; v != nil && v.clipShown {
			b := v.clipBounds
			pExcludeClipRect.Call(hdc, signed(int(b.Left)), signed(int(b.Top)), signed(int(b.Right)), signed(int(b.Bottom)))
		}
	}
	if app != nil {
		app.clipGuideChild(hwnd, hdc)
	}
	dirty := studioRect(ps.RcPaint)
	if dirty.W <= 0 || dirty.H <= 0 {
		return
	}
	if web && app.sizingWindow == hwnd {
		draw(&Canvas{HDC: hdc, W: w, H: h})
		return
	}
	if titleMoving {
		studioCopy(hdc, sf.base.dc, dirty)
		return
	}
	if fast {
		sf.present(hdc, dirty, time.Now())
		return
	}
	// Ordinary paints refresh the base; the motion tick only composites
	// clipped indicator strips and never reruns layout, charts, or wallpaper.
	if sf.w != w || sf.h != h {
		sf.free()
		sf.w, sf.h = w, h
	}
	cfg := app.store.Snapshot()
	sf.eco = cfg.DeskEco
	sf.on = !web && !cfg.StudioStill && !app.gameFocusActive && comicMotionAllowed() && studioClientVisible(hwnd) &&
		!(hwnd == app.hwnd && (app.mimiOpen || app.webAddOpen || app.pickerZoomMoving || app.guideOwnsPicker(hwnd))) && w*h <= 4000000
	sf.lanes = sf.lanes[:0]
	if !sf.base.open(hdc, w, h) {
		sf.on = false
		sf.stop(hwnd)
		draw(&Canvas{HDC: hdc, W: w, H: h})
		return
	}
	c := &Canvas{HDC: sf.base.dc, W: w, H: h}
	c.fill(0, 0, w, h, backdrop)
	draw(c)
	sf.present(hdc, dirty, time.Now())
	if sf.on && len(sf.lanes) > 0 {
		sf.setCadence(hwnd)
	} else {
		sf.stop(hwnd)
		sf.frame.clear()
	}
}

func chartLine(p *Canvas, values []float64, x, y, w, h int, c uintptr) {
	if len(values) < 2 || w < 30 || h < 30 {
		return
	}
	low, high := math.Inf(1), math.Inf(-1)
	for _, v := range values {
		if v > 0 && v < low {
			low = v
		}
		if v > high {
			high = v
		}
	}
	if high < low || math.IsInf(low, 1) {
		return
	}
	span := high - low
	if span <= 0 {
		span = high*.01 + 1
	}
	chartLineStyled(p, values, x, y, w, h, c, low, low+span, 2)
}
func bar(p *Canvas, x, y, w, h int, v float64, c uintptr) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	p.rounded(x, y, w, h, 4, cardAlt)
	n := int(float64(w) * v)
	if n > 0 {
		p.rounded(x, y, n, h, 4, c)
	}
}
func button(p *Canvas, x, y, w, h int, label string, active bool) {
	comicButton(p, x, y, w, h, label, active, 13)
}

func chartLineShared(p *Canvas, values []float64, x, y, w, h int, color uintptr, low, high float64) {
	chartLineStyled(p, values, x, y, w, h, color, low, high, 2)
}
func chartLineStyled(p *Canvas, values []float64, x, y, w, h int, color uintptr, low, high float64, thickness int) {
	if len(values) < 2 || w < 30 || h < 30 {
		return
	}
	pen, _, _ := pCreatePen.Call(PS_SOLID, uintptr(thickness), color)
	if pen == 0 {
		return
	}
	old, _, _ := pSelectObject.Call(p.HDC, pen)
	defer func() { pSelectObject.Call(p.HDC, old); pDeleteObject.Call(pen) }()
	span := high - low
	if span <= 0 {
		span = 1
	}
	points := make([]POINT, 0, len(values))
	flush := func() {
		if len(points) > 1 {
			pPolyline.Call(p.HDC, uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)))
		}
		points = points[:0]
	}
	for i, value := range values {
		if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
			flush()
			continue
		}
		px := x + i*(w-1)/(len(values)-1)
		py := y + h - 4 - int((value-low)/span*float64(h-10))
		py = max(y, min(y+h-1, py))
		points = append(points, POINT{X: int32(px), Y: int32(py)})
	}
	flush()
}
func chartLatestMarker(p *Canvas, values []float64, x, y, w, h int, color uintptr, low, high float64) {
	if high <= low || len(values) < 2 {
		return
	}
	for i := len(values) - 1; i >= 0; i-- {
		if values[i] <= 0 {
			continue
		}
		px := x + i*(w-1)/(len(values)-1)
		py := y + h - 4 - int((values[i]-low)/(high-low)*float64(h-10))
		py = max(y, min(y+h-1, py))
		p.circle(px, py, 5, ink)
		p.circle(px, py, 3, color)
		return
	}
}

func chartVolumeBars(p *Canvas, values []float64, x, y, w, h int, peak float64, color uintptr) {
	if len(values) < 2 || w < 2 || h < 2 || peak <= 0 {
		return
	}
	count := min(len(values), max(1, w/3))
	brush, _, _ := pCreateSolidBrush.Call(color)
	if brush == 0 {
		return
	}
	defer pDeleteObject.Call(brush)
	for i := 0; i < count; i++ {
		v := 0.0
		for j := i * len(values) / count; j < (i+1)*len(values)/count; j++ {
			if values[j] > v {
				v = values[j]
			}
		}
		barH := int(v / peak * float64(h))
		if barH <= 0 {
			continue
		}
		left := x + i*w/count
		r := RECT{int32(left), int32(y + h - barH), int32(left + max(1, w/count-1)), int32(y + h)}
		pFillRect.Call(p.HDC, uintptr(unsafe.Pointer(&r)), brush)
	}
}
