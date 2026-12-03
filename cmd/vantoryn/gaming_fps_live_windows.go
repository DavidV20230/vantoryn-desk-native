//go:build windows

package main

import (
	"fmt"
	"time"
	"unsafe"
)

func (a *Application) tickGamingFPS(now time.Time) {
	h := a.handles["gaming"]
	if h == 0 {
		a.fpsRefresh = gamingFPSRefresh{}
		return
	}
	if a.fpsRefresh.overlay != h {
		a.fpsRefresh = gamingFPSRefresh{overlay: h}
	}
	discover := a.fpsRefresh.discover(now)
	if discover {
		if a.gameFocusArmed || a.gameFocusActive {
			a.syncGameFocus(a.gameFocusArmed)
		}
		a.clearEndedGamePID()
		a.autoDetectGameTarget()
		a.observeFPSForeground()
	}
	a.stepPMService()
	a.sampleFPS()
	if discover {
		a.readRTSSGameFPS()
	}
	changed := a.sampleGamingLiveFPS(time.Now())
	_, collapsed := a.dockStatus("gaming")
	plotChanged := false
	if changed && !collapsed {
		w, height := getClient(h)
		plotChanged = a.widgetDocumentHeight("gaming", w, height) > height
	}
	// Report percentiles can change even when rounded live FPS doesn't.
	reportChanged := discover && changed && a.gameReportOpen && !a.gameTelemetry.history.visible && !a.gameBench.open
	fps := a.gameLiteFPSValue()
	if h == a.sizingWindow || collapsed {
		// On restore/resize the next eligible refresh still has to draw.
		a.fpsRefresh.hasFPS = false
		return
	}
	if a.fpsRefresh.repaint(fps, plotChanged || reportChanged, false) {
		invalidate(h)
	}
}

// Scroll only the time-axis area in the existing double buffer. The FPS
// number is still drawn by actual telemetry updates, never by interpolation.
func (a *Application) tickGamingChart(now time.Time) {
	h := a.handles["gaming"]
	if h == 0 || h == a.sizingWindow || a.titleDrag.hwnd == h || !studioClientVisible(h) ||
		len(a.gameFPSHistory.points) == 0 || !a.fpsTargetInCurrentScope() {
		return
	}
	if _, collapsed := a.dockStatus("gaming"); collapsed {
		return
	}
	cfg, ok := a.store.Widget("gaming")
	if !ok {
		return
	}
	w, height := getClient(h)
	if w <= 0 || height <= 0 || a.widgetDocumentHeight("gaming", w, height) > height {
		return // virtual scroll documents are repainted by the telemetry tick
	}
	var r pickerRect
	switch {
	case cfg.Compact:
		r = gamingLiteTrendRect(w, height)
	case smallPanel("gaming", w, height) || a.gameOptionsOpen:
		return
	case a.gameReportOpen:
		if a.gameTelemetry.history.visible || a.gameBench.open {
			return
		}
		r = pickerRect{17, 253, w - 34, height - 349}
	default:
		r = gamingCompactRects(w, height).Chart
	}
	if r.W < 50 || r.H < 8 || a.gameFPSHistory.pid != a.gameTargetPID ||
		gamingFPSPlotX(r, a.gameFPSHistory.points[len(a.gameFPSHistory.points)-1].at, now, cfg.Compact) < r.X-2 {
		return
	}
	m := a.comic[h]
	if m == nil || m.studio.base.dc == 0 || m.studio.w != w || m.studio.h != height {
		return
	}
	if dirty, _, _ := studioGetUpdate.Call(h, 0, 0); dirty != 0 {
		return // a normal redraw already queued, do not replace its layout.
	}
	a.drawGamingLiveChart(&Canvas{HDC: m.studio.base.dc, W: w, H: height}, r, now, cfg.Compact)
	m.studio.pending = studioUnion(m.studio.pending, r)
	rect := studioRECT(r)
	pInvalidateRect.Call(h, uintptr(unsafe.Pointer(&rect)), 0)
}

func (a *Application) sampleGamingLiveFPS(now time.Time) bool {
	v := a.liveFPSSnapshot()
	return a.gameFPSHistory.observe(now, a.gameTargetPID, v.Source, v.Updated, v.FPS, v.Active && v.Err == nil)
}

func (a *Application) gamingFPSStatus() string {
	switch {
	case a.gameTargetPID == 0 || !a.fpsTargetInCurrentScope():
		return uiPick("等待本螢幕程式", "等待此屏幕上的程序", "Waiting for an app on this display", "この画面のアプリを待機中")
	case a.fpsServiceUnavailable():
		return uiPick("FPS 擷取暫時失敗，將自動重試", "FPS 捕获暂时失败，将自动重试", "FPS capture unavailable; retrying", "FPS を取得できません。再試行します")
	case a.gameFPSPending():
		return uiPick("正在擷取 FPS", "正在捕获 FPS", "Reading FPS", "FPS を取得中")
	default:
		return uiPick("暫無 FPS 訊號", "暂无 FPS 信号", "No FPS signal", "FPS 信号なし")
	}
}

func (a *Application) drawGamingLiveChart(p *Canvas, r pickerRect, now time.Time, compact bool) {
	if r.W < 50 || r.H < 8 {
		return
	}
	var points []gamingFPSPoint
	if a.fpsTargetInCurrentScope() {
		points = a.gameFPSHistory.samples(a.gameTargetPID, now)
	}
	reading := a.liveFPSSnapshot()
	live := reading.Active && reading.Err == nil && gamingFPSFresh(now, reading.Updated) && gamingSampleValid(reading.FPS)
	accent := mixComic(teal, comicPaper, 36)
	surface := mixComic(cardAlt, comicInk, 46)
	plotBase := mixComic(surface, comicInk, 42)
	gridInk := mixComic(surface, muted, 68)
	title := uiPick("即時 FPS", "实时 FPS", "Live FPS", "リアルタイム FPS")
	plot := pickerRect{r.X + 3, r.Y + 2, r.W - 6, r.H - 4}
	if compact {
		p.rounded(r.X, r.Y, r.W, r.H, 3, plotBase)
	} else {
		p.rounded(r.X, r.Y, r.W, r.H, 9, mixComic(surface, accent, 73))
		p.rounded(r.X+1, r.Y+1, r.W-2, r.H-2, 8, surface)
		p.circle(r.X+12, r.Y+12, 2, ternaryColor(live, accent, muted))
		const flags = DT_VCENTER | DT_SINGLELINE | DT_END_ELLIPSIS
		p.rawText(title, r.X+19, r.Y+4, (r.W-24)/2, 16, 12, ink, true, flags|DT_LEFT)
		tag := ""
		if live {
			tag = gamingFPSReadout(reading.FPS) + " FPS"
		} else if len(points) != 0 {
			tag = a.gamingFPSStatus()
		}
		p.rawText(tag, r.X+r.W/2, r.Y+4, r.W/2-9, 16, 10, ternaryColor(live, accent, muted), true, flags|DT_RIGHT)
		p.rounded(r.X+7, r.Y+23, r.W-14, r.H-29, 5, plotBase)
		axisWidth, plotTop, footer := 40, 28, 11
		if r.H < 57 {
			axisWidth, plotTop, footer = 0, 24, 8
		}
		plot = pickerRect{r.X + 13, r.Y + plotTop, r.W - axisWidth - 24, r.H - plotTop - footer}
		if plot.W < 55 || plot.H < 8 {
			return
		}
		base := plot.Y + plot.H - 1
		for i := 0; i <= 3; i++ {
			x := plot.X + i*(plot.W-1)/3
			p.line(x, plot.Y, x, base, gridInk, 1)
		}
	}
	if len(points) == 0 {
		if !compact {
			p.rawText(a.gamingFPSStatus(), plot.X, plot.Y, plot.W, plot.H, 10, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		}
		return
	}
	points = gamingFPSVisiblePoints(plot, points, now, compact)
	if len(points) == 0 {
		return
	}
	low, high := points[0].fps, points[0].fps
	for _, v := range points[1:] {
		low, high = min(low, v.fps), max(high, v.fps)
	}
	low, high = gamingTrendScale(low, high)
	base := plot.Y + plot.H - 1
	if !compact && r.H >= 57 {
		n := 1
		if plot.H >= 28 {
			n = 2
		}
		for i := 0; i <= n; i++ {
			y := plot.Y + i*(plot.H-1)/n
			p.line(plot.X, y, plot.X+plot.W-1, y, gridInk, 1)
			p.rawText(fmt.Sprintf("%.0f", high-float64(i)*(high-low)/float64(n)), plot.X+plot.W+3, y-5, 31, 11, 9, muted, false, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		}
	}
	drawColor := ternaryColor(live, accent, mixComic(accent, muted, 133))
	lineWidth := 2
	if compact {
		lineWidth = 1
	}
	pen, _, _ := pCreatePen.Call(PS_SOLID, uintptr(lineWidth), drawColor)
	old := uintptr(0)
	if pen != 0 {
		old, _, _ = pSelectObject.Call(p.HDC, pen)
		defer pDeleteObject.Call(pen)
		defer pSelectObject.Call(p.HDC, old)
	}
	var stack [gamingFPSMaxPoints + 2]POINT
	series := stack[:0]
	drawSegment := func(pts []POINT) {
		if len(pts) == 1 {
			p.circle(int(pts[0].X), int(pts[0].Y), 1, drawColor)
			return
		}
		if !compact {
			n := len(pts)
			area := append(pts, POINT{X: pts[n-1].X, Y: int32(base)}, POINT{X: pts[0].X, Y: int32(base)})
			p.comicPoly(area, mixComic(plotBase, drawColor, 52))
		}
		if pen != 0 {
			pPolyline.Call(p.HDC, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
		}
	}
	for _, v := range points {
		x := gamingFPSPlotX(plot, v.at, now, compact)
		if len(series) != 0 && v.breakBefore {
			drawSegment(series)
			series = series[:0]
		}
		_, y := gamingTrendPoint(plot, 0, 1, v.fps, low, high)
		series = append(series, POINT{X: int32(x), Y: int32(y)})
	}
	drawSegment(series)
	if live && len(series) != 0 {
		x, y := int(series[len(series)-1].X), int(series[len(series)-1].Y)
		if !compact {
			p.circle(x, y, 4, ink)
		}
		p.circle(x, y, 2, drawColor)
	}
}
