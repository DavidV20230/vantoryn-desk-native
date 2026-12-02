//go:build windows

package main

// Plot only sourced observations. Consecutive provider samples may be linked;
// an isolated sample is still visible and long gaps are left empty.
func drawSecondPrices(p *Canvas, q []float64, x, y, w, h int, color uintptr, lo, hi float64, maxGap int) {
	if hi <= lo || len(q) < 2 || w < 1 || h < 10 {
		return
	}
	last := -1
	var lastX, lastY int
	for i, v := range q {
		if v <= 0 {
			continue
		}
		px := x + i*(w-1)/(len(q)-1)
		py := clamp(y+h-4-int((v-lo)/(hi-lo)*float64(h-10)), y, y+h-1)
		if last >= 0 && i-last <= maxGap {
			p.line(lastX, lastY, px, py, color, 1)
		}
		p.circle(px, py, 2, color)
		last, lastX, lastY = i, px, py
	}
	if last >= 0 {
		p.circle(lastX, lastY, 4, ink)
		p.circle(lastX, lastY, 2, color)
	}
}

func historySampleGap(interval string) int {
	switch interval {
	case "1 分鐘價":
		return 60
	case "逐筆成交", "逐筆明細（可能延遲）", "成交明細（可能延遲）":
		return 12 // join nearby measured trades; longer inactive spans stay blank
	case "5 秒彙整":
		return 5
	default:
		return 1
	}
}
