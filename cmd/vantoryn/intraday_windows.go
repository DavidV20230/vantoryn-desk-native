//go:build windows

package main

import (
	"fmt"
	"math"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

func drawIntraday(p *Canvas, x, y, w, h int, q market.Snapshot, open, closeAt time.Time, hoverX int) {
	p.rounded(x, y, w, h+47, 9, cardAlt)
	left, right := x+13, x+w-70
	top, bottom := y+37, y+h-15
	low, high, maxVol := math.Inf(1), math.Inf(-1), 0.0
	begin, finish := open.Unix(), closeAt.Unix()
	lastIndex := -1
	for i, t := range q.Times {
		if t < begin || t > finish || i >= len(q.Prices) || !validMarketPrice(q.Prices[i]) {
			continue
		}
		lastIndex = i
		low = math.Min(low, q.Prices[i])
		high = math.Max(high, q.Prices[i])
		if i < len(q.Volumes) && validMarketPrice(q.Volumes[i]) {
			maxVol = math.Max(maxVol, q.Volumes[i])
		}
	}
	if lastIndex < 0 {
		p.text("此交易時段尚無成交資料", left, top, w-32, 40, 13, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		return
	}
	if validMarketPrice(q.PreviousClose) {
		low = math.Min(low, q.PreviousClose)
		high = math.Max(high, q.PreviousClose)
	}
	pad := math.Max((high-low)*.08, math.Max(high*.00001, .005))
	low -= pad
	high += pad
	xAt := func(t int64) int { return left + int((t-begin)*int64(right-left)/(finish-begin)) }
	yAt := func(v float64) int { return bottom - int((v-low)/(high-low)*float64(bottom-top)) }
	for i := 0; i < 5; i++ {
		gy := top + i*(bottom-top)/4
		p.line(left, gy, right, gy, border, 1)
		if i%2 == 0 {
			p.text(formatMarketPrice(high-(high-low)*float64(i)/4), right+2, gy-8, x+w-right-4, 16, 10, muted, false, DT_RIGHT|DT_SINGLELINE|DT_VCENTER)
		}
	}
	if validMarketPrice(q.PreviousClose) {
		gy := yAt(q.PreviousClose)
		for gx := left; gx < right; gx += 7 {
			p.line(gx, gy, min(gx+3, right), gy, muted, 1)
		}
	}
	drawTick := func(t time.Time) {
		gx := xAt(t.Unix())
		tx := min(max(x+2, gx-23), x+w-49)
		p.line(gx, y+h+23, gx, y+h+26, border, 1)
		p.text(t.Format("15:04"), tx, y+h+27, 46, 17, 10, muted, false, DT_CENTER|DT_SINGLELINE|DT_VCENTER)
	}
	drawTick(open)
	for tick := open.Truncate(time.Hour).Add(time.Hour); tick.Before(closeAt); tick = tick.Add(time.Hour) {
		gx := xAt(tick.Unix())
		if gx-left < 45 || right-gx < 45 || (right-left < 390 && tick.Hour()%2 != 0) {
			continue
		}
		drawTick(tick)
	}
	drawTick(closeAt)
	color := teal
	if validMarketPrice(q.PreviousClose) {
		color = marketChangeColor(q.Prices[lastIndex] - q.PreviousClose)
	}
	var lx, ly int
	var prev int64
	nearest := -1
	for i, t := range q.Times {
		if t < begin || t > finish || i >= len(q.Prices) || !validMarketPrice(q.Prices[i]) {
			continue
		}
		gx, gy := xAt(t), yAt(q.Prices[i])
		if hoverX >= left && (nearest < 0 || math.Abs(float64(gx-hoverX)) < math.Abs(float64(xAt(q.Times[nearest])-hoverX))) {
			nearest = i
		}
		if prev > 0 && t >= prev && t-prev <= 180 {
			p.line(lx, ly, gx, gy, color, 2)
		} else {
			p.rounded(gx-1, gy-1, 3, 3, 2, color)
		}
		lx, ly, prev = gx, gy, t
		if i < len(q.Volumes) && validMarketPrice(q.Volumes[i]) && validMarketPrice(maxVol) {
			p.line(gx, y+h+21, gx, y+h+21-max(1, int(20*q.Volumes[i]/maxVol)), purple, 1)
		}
	}
	p.rounded(lx-4, ly-4, 9, 9, 8, ink)
	p.rounded(lx-2, ly-2, 5, 5, 4, color)
	if nearest >= 0 && hoverX <= lx+3 {
		hx, hy := xAt(q.Times[nearest]), yAt(q.Prices[nearest])
		for py := top; py < bottom; py += 6 {
			p.line(hx, py, hx, min(py+2, bottom), muted, 1)
		}
		p.rounded(hx-3, hy-3, 7, 7, 6, ink)
		boxW := min(132, right-left)
		boxX := clamp(hx-boxW/2, left, right-boxW)
		boxY := hy - 33
		if boxY < top {
			boxY = hy + 9
		}
		p.rounded(boxX, boxY, boxW, 24, 6, backdrop)
		text := time.Unix(q.Times[nearest], 0).In(open.Location()).Format("15:04") + "   " + formatMarketPrice(q.Prices[nearest])
		p.text(text, boxX, boxY, boxW, 24, 11, ink, true, DT_CENTER|DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
	}
	zone, _ := open.Zone()
	last := time.Unix(prev, 0).In(open.Location())
	title := fmt.Sprintf("%s %s　%s–%s", open.Format("01/02"), zone, open.Format("15:04"), closeAt.Format("15:04"))
	p.text(title, x+10, y+5, w/2+20, 24, 11, ink, true, DT_LEFT|DT_SINGLELINE|DT_VCENTER)
	status := "最後 " + last.Format("15:04")
	if now := time.Now(); !now.Before(open) && now.Before(closeAt) {
		status += fmt.Sprintf(" · 距收盤 %d 分", int(math.Ceil(closeAt.Sub(now).Minutes())))
	}
	p.text(status, x+w/2+22, y+5, w/2-30, 24, 11, muted, false, DT_RIGHT|DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
}
