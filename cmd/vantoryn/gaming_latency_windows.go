//go:build windows

package main

import (
	"fmt"
	"time"
)

func drawGamingLatency(p *Canvas, r pickerRect, history []gamingLatencySample, now time.Time) {
	if r.W < 104 || r.H < 28 {
		return
	}
	history = gamingRecentLatency(history, now)
	s := summarizeGamingLatency(history)
	surface := mixComic(cardAlt, comicInk, 46)
	plotBase := mixComic(surface, comicInk, 42)
	gridInk := mixComic(surface, muted, 78)
	accent := mixComic(dRGB(255, 181, 99), comicPaper, 30)
	p.rounded(r.X, r.Y, r.W, r.H, 9, mixComic(surface, accent, 73))
	p.rounded(r.X+1, r.Y+1, r.W-2, r.H-2, 8, surface)
	p.circle(r.X+11, r.Y+11, 2, accent)
	title := uiPick("一般網路延遲", "一般网络延迟", "General network latency", "一般回線の遅延")
	titleW := r.W - 27
	if s.count != 0 && now.Sub(s.last.at) < 45*time.Second && s.last.at.Equal(history[len(history)-1].at) {
		titleW -= 79
		p.rounded(r.X+r.W-80, r.Y+4, 71, 15, 6, mixComic(surface, accent, 57))
		p.rawText(fmt.Sprintf("%.0f ms", s.last.ms), r.X+r.W-75, r.Y+4, 61, 15, 10, ink, true, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	p.rawText(title+" · 1.1.1.1", r.X+18, r.Y+3, titleW, 16, 11, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	if r.H < 58 {
		return
	}
	const label = DT_LEFT | DT_VCENTER | DT_SINGLELINE | DT_END_ELLIPSIS
	if s.count == 0 {
		message := uiPick("等待實測樣本", "等待实测样本", "Waiting for samples", "計測データを待っています")
		if len(history) > 0 {
			message = uiPick("目前無可用量測", "目前无可用测量", "No readings available", "利用できる測定値なし")
		}
		p.rawText(message, r.X+8, r.Y+20, r.W-16, r.H-25, 10, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		return
	}
	summary := fmt.Sprintf(uiPick("平均 %.0f · P95 %.0f ms", "平均 %.0f · P95 %.0f ms", "Avg %.0f · P95 %.0f ms", "平均 %.0f · P95 %.0f ms"), s.avg, s.p95)
	if r.W >= 300 {
		summary = fmt.Sprintf(uiPick("平均 %.0f · P95 %.0f · 範圍 %.0f–%.0f ms", "平均 %.0f · P95 %.0f · 范围 %.0f–%.0f ms", "Avg %.0f · P95 %.0f · Range %.0f–%.0f ms", "平均 %.0f · P95 %.0f · 範囲 %.0f–%.0f ms"), s.avg, s.p95, s.min, s.max)
	}
	p.rawText(summary, r.X+9, r.Y+18, r.W-18, 12, 9, muted, false, label)
	box := pickerRect{r.X + 7, r.Y + 30, r.W - 14, r.H - 33}
	p.rounded(box.X, box.Y, box.W, box.H, 5, plotBase)
	plot := pickerRect{box.X + 34, box.Y + 4, box.W - 43, box.H - 13}
	base := plot.Y + plot.H - 1
	low, high := gamingTrendScale(s.min, s.max)
	levels := 2
	if plot.H >= 32 {
		levels = 3
	}
	for j := 0; j < levels; j++ {
		y := plot.Y + j*(plot.H-1)/(levels-1)
		v := high - float64(j)*(high-low)/float64(levels-1)
		p.line(plot.X, y, plot.X+plot.W-1, y, gridInk, 1)
		p.rawText(fmt.Sprintf("%.0f", v), box.X+1, y-4, 28, 10, 8, muted, false, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	for i := 0; i <= 4; i++ {
		x := plot.X + i*(plot.W-1)/4
		p.line(x, plot.Y, x, base, gridInk, 1)
	}
	for i, stamp := range []string{
		uiPick("−10 分", "−10 分", "−10 min", "−10 分"),
		uiPick("−5 分", "−5 分", "−5 min", "−5 分"),
		uiPick("現在", "现在", "Now", "現在"),
	} {
		const flags = DT_VCENTER | DT_SINGLELINE | DT_END_ELLIPSIS
		switch i {
		case 0:
			p.rawText(stamp, plot.X, base+1, plot.W/3, 11, 8, muted, false, flags|DT_LEFT)
		case 1:
			p.rawText(stamp, plot.X+plot.W/3, base+1, plot.W/3, 11, 8, muted, false, flags|DT_CENTER)
		case 2:
			p.rawText(stamp, plot.X+2*plot.W/3, base+1, plot.W-2*plot.W/3, 11, 8, muted, false, flags|DT_RIGHT)
		}
	}
	var px, py int
	for i, v := range history {
		if !gamingSampleValid(v.ms) {
			continue
		}
		x := gamingLatencyX(plot, v.at, now)
		_, y := gamingTrendPoint(plot, 0, 1, v.ms, low, high)
		if i > 0 && gamingLatencyContinuous(history[i-1], v) {
			p.line(px, py, x, y, accent, 2)
		}
		p.circle(x, y, 2, accent)
		if i == len(history)-1 && now.Sub(v.at) < 45*time.Second {
			p.circle(x, y, 3, ink)
			p.circle(x, y, 2, accent)
		}
		px, py = x, y
	}
}
