//go:build windows

package main

import (
	"fmt"
	"math"
)

func cryptoChangeColor(diff float64) uintptr {
	if diff > 0 {
		return dRGB(103, 240, 186)
	}
	if diff < 0 {
		return dRGB(255, 132, 150)
	}
	return dRGB(231, 223, 207)
}

func drawCryptoDelta(p *Canvas, r pickerRect, diff, pct float64, ok, stale, compact bool) {
	col, bg := dRGB(190, 197, 211), dRGB(38, 44, 58)
	arrow := "—"
	if ok && !stale {
		col = cryptoChangeColor(diff)
		switch {
		case diff > 0:
			bg = dRGB(22, 64, 54)
		case diff < 0:
			bg = dRGB(75, 38, 55)
		}
	}
	if ok {
		switch {
		case diff > 0:
			arrow = "▲"
		case diff < 0:
			arrow = "▼"
		}
	}
	p.rounded(r.X, r.Y, r.W, r.H, 7, bg)
	p.rounded(r.X+3, r.Y+6, 3, r.H-12, 2, col)
	if !ok {
		p.text(uiPick("暫無漲跌資料", "暂无涨跌数据", "Change unavailable", "騰落データなし"), r.X+10, r.Y, r.W-17, r.H, 10, col, false, marketLeft)
		return
	}
	sign := "+"
	if diff < 0 {
		sign = "−"
	} else if diff == 0 {
		sign = ""
	}
	percent := fmt.Sprintf("%s %+.2f%%", arrow, pct)
	amount := sign + "$" + formatCryptoPrice(math.Abs(diff))
	font := 17
	if compact {
		font = 14
	}
	top := r.Y + 1
	foot := r.Y + r.H - 15
	p.text(percent, r.X+10, top, r.W-17, r.H-13, font, col, true, marketLeft)
	p.text(uiPick("比 UTC 00:00", "比 UTC 00:00", "vs. UTC 00:00", "UTC 0:00 比"), r.X+10, foot, r.W/2-7, 13, 9, dRGB(199, 205, 217), false, marketLeft)
	p.text(amount, r.X+r.W/2+1, foot, r.W/2-7, 13, 9, col, true, marketRight)
}
