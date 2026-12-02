//go:build windows

package main

import (
	"fmt"
	"unsafe"
)

// Single reusable graph for the gaming panel and its report. A distinct
// label, unit and accent separate normal network readings from game FPS.
func drawGamingTrend(p *Canvas, r pickerRect, trend gamingTrend) {
	if r.W < 104 || r.H < 28 {
		return
	}
	surface := mixComic(cardAlt, comicInk, 46)
	plotBase := mixComic(surface, comicInk, 42)
	gridInk := mixComic(surface, muted, 70)
	accent := mixComic(teal, comicPaper, 36)
	title, unit := uiPick("FPS 實測走勢", "FPS 实测趋势", "Measured FPS", "FPS 実測推移"), "FPS"
	if trend.network {
		accent = mixComic(dRGB(255, 181, 99), comicPaper, 30)
		title, unit = uiPick("一般網路延遲", "一般网络延迟", "General network latency", "一般回線の遅延"), "ms"
	}
	count, minV, maxV, last := trend.stats()
	p.rounded(r.X, r.Y, r.W, r.H, 9, mixComic(surface, accent, 73))
	p.rounded(r.X+1, r.Y+1, r.W-2, r.H-2, 8, surface)
	p.circle(r.X+11, r.Y+11, 2, accent)
	titleW := r.W - 29
	if count > 0 {
		titleW -= 87
		val := fmt.Sprintf("%.0f %s", trend.values[last], unit)
		if !trend.network && r.W > 290 && count > 1 {
			titleW -= 57
			p.rawText(fmt.Sprintf("↓ %.0f", minV), r.X+r.W-143, r.Y+4, 52, 15, 9, muted, false, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
		}
		p.rounded(r.X+r.W-88, r.Y+4, 80, 15, 6, mixComic(surface, accent, 57))
		p.rawText(val, r.X+r.W-83, r.Y+4, 70, 15, 10, ink, true, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	p.rawText(title, r.X+18, r.Y+3, titleW, 16, 11, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	if r.H < 38 {
		return
	}
	plotBox := pickerRect{r.X + 7, r.Y + 23, r.W - 14, r.H - 30}
	p.rounded(plotBox.X, plotBox.Y, plotBox.W, plotBox.H, 5, plotBase)
	if count == 0 {
		note := uiPick("等待實測樣本", "等待实测样本", "Waiting for samples", "計測データを待っています")
		p.rawText(note, plotBox.X+4, plotBox.Y, plotBox.W-8, plotBox.H, 10, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		return
	}
	low, high := gamingTrendScale(minV, maxV)
	point := gamingTrendPoint
	if !trend.network {
		low, high = liveFPSTrendScale(minV, maxV)
		point = liveFPSTrendPoint
	}
	axisW := 41
	if high >= 10000 {
		axisW = 57
	}
	padTop, padBottom := 4, 6
	if plotBox.H < 24 {
		padTop, padBottom = 2, 2
	}
	if plotBox.H >= 48 {
		padTop, padBottom = 8, 9
	}
	plot := pickerRect{plotBox.X + 5, plotBox.Y + padTop, plotBox.W - axisW - 10, plotBox.H - padTop - padBottom}
	if plot.W < 25 || plot.H < 4 {
		return
	}
	base := plot.Y + plot.H - 1
	levels := 2
	if plot.H >= 35 {
		levels = 3
	}
	for j := 0; j < levels && plotBox.H >= 17; j++ {
		y := plot.Y + j*(plot.H-1)/(levels-1)
		value := high - float64(j)*(high-low)/float64(levels-1)
		p.line(plot.X, y, plot.X+plot.W-1, y, gridInk, 1)
		p.rawText(fmt.Sprintf("%.0f", value), plot.X+plot.W+3, y-5, axisW-3, 11, 9, muted, false, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	for i := 1; i < 4; i++ {
		x := plot.X + i*(plot.W-1)/4
		p.line(x, plot.Y, x, base, gridInk, 1)
	}
	var stack [92]POINT // live panel histories are capped at 90, plus the two baseline points.
	points := stack[:0]
	flush := func() {
		if len(points) < 2 {
			points = points[:0]
			return
		}
		n := len(points)
		area := append(points, POINT{X: points[n-1].X, Y: int32(base)}, POINT{X: points[0].X, Y: int32(base)})
		p.comicPoly(area, mixComic(plotBase, accent, 49))
		pen, _, _ := pCreatePen.Call(PS_SOLID, 2, accent)
		if pen != 0 {
			old, _, _ := pSelectObject.Call(p.HDC, pen)
			pPolyline.Call(p.HDC, uintptr(unsafe.Pointer(&points[0])), uintptr(n))
			pSelectObject.Call(p.HDC, old)
			pDeleteObject.Call(pen)
		}
		points = points[:0]
	}
	for i, v := range trend.values {
		if !gamingSampleValid(v) {
			flush()
			continue
		}
		x, y := point(plot, i, len(trend.values), v, low, high)
		points = append(points, POINT{X: int32(x), Y: int32(y)})
	}
	flush()
	if !trend.network {
		warn := mixComic(dRGB(255, 119, 107), comicPaper, 24)
		for i := 1; i < len(trend.values); i++ {
			prev, now := trend.values[i-1], trend.values[i]
			if !gamingSampleValid(prev) || !gamingSampleValid(now) || now > prev*.80 {
				continue
			}
			x1, y1 := point(plot, i-1, len(trend.values), prev, low, high)
			x2, y2 := point(plot, i, len(trend.values), now, low, high)
			p.line(x1, y1, x2, y2, warn, 2)
			p.circle(x2, y2, 2, warn)
		}
	}
	x, y := point(plot, last, len(trend.values), trend.values[last], low, high)
	p.circle(x, y, 4, ink)
	p.circle(x, y, 2, accent)
}
