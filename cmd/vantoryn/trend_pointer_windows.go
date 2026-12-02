package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"math"
	"time"
)

type trendPointer struct {
	plot pickerRect
	x    int
}

func (a *Application) trendPointer(id string) *trendPointer {
	if id == "crypto" {
		return &a.cryptoPointer
	}
	return &a.stockPointer
}
func (a *Application) inspectTrend(p *Canvas, id string, q market.Snapshot, r pickerRect, lo, hi float64) {
	ptr := a.trendPointer(id)
	ptr.plot = r
	n := len(q.Prices)
	if ptr.x < r.X || ptr.x >= r.X+r.W || n < 2 || r.W < 2 || hi <= lo {
		return
	}
	index := int(math.Round(float64(ptr.x-r.X) * float64(n-1) / float64(r.W-1)))
	if index >= len(q.Times) || !validMarketPrice(q.Prices[index]) {
		return
	}
	x := r.X + index*(r.W-1)/(n-1)
	y := r.Y + r.H - 4 - int((q.Prices[index]-lo)/(hi-lo)*float64(r.H-10))
	p.line(x, r.Y, x, r.Y+r.H-1, muted, 1)
	p.circle(x, y, 3, ink)
	format := formatMarketPrice
	if id == "crypto" {
		format = formatCryptoPrice
	}
	width := min(165, r.W)
	left := clamp(x+6, r.X, r.X+r.W-width)
	p.rounded(left, r.Y, width, 22, 4, dRGB(30, 36, 51))
	p.text(time.Unix(q.Times[index], 0).In(marketDisplayLocation(q.Symbol)).Format("01/02 15:04:05")+"   "+format(q.Prices[index]), left+3, r.Y, width-6, 22, 11, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
}
