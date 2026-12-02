//go:build windows

package main

import (
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

const marketLeft = DT_LEFT | DT_VCENTER | DT_SINGLELINE | DT_END_ELLIPSIS
const marketRight = DT_RIGHT | DT_VCENTER | DT_SINGLELINE | DT_END_ELLIPSIS

func marketChangeColor(diff float64) uintptr {
	if diff > 0 {
		return red
	}
	if diff < 0 {
		return good
	}
	return muted
}

// Market history uses the existing coordinate system shared with live hover.
// Weather keeps its own renderer and second-level dots keep exact observations.
func drawMarketHistoryLine(p *Canvas, values []float64, x, y, w, h int, color uintptr, low, high float64, thickness int) {
	if len(values) < 2 || w < 30 || h < 25 || !(high > low) {
		return
	}
	pen, _, _ := pCreatePen.Call(PS_SOLID, uintptr(thickness), color)
	if pen == 0 {
		return
	}
	old, _, _ := pSelectObject.Call(p.HDC, pen)
	defer func() { pSelectObject.Call(p.HDC, old); pDeleteObject.Call(pen) }()
	points := make([]POINT, 0, min(len(values), w*4))
	flush := func() {
		if len(points) > 1 {
			pPolyline.Call(p.HDC, uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)))
		}
		points = points[:0]
	}
	marketPixelSamples(values, w, func(i int) {
		if i < 0 {
			flush()
			return
		}
		px := x + i*(w-1)/(len(values)-1)
		py := y + h - 4 - int((values[i]-low)/(high-low)*float64(h-10))
		py = max(y, min(y+h-1, py))
		point := POINT{X: int32(px), Y: int32(py)}
		if len(points) == 0 || points[len(points)-1] != point {
			points = append(points, point)
		}
	})
	flush()
}

func ternarySize(cond bool, a, b int) int {
	if cond {
		return a
	}
	return b
}

func displayOptionalNumber(value float64, crypto bool) string {
	if !validMarketPrice(value) {
		return "—"
	}
	if crypto {
		return formatCryptoPrice(value)
	}
	return formatMarketPrice(value)
}

func chartSourceText(symbol string, q market.Snapshot) string {
	if q.Source == "" {
		return "尚無走勢來源"
	}
	if q.Err != nil && len(q.Prices) == 0 {
		return "走勢來源暫不可用"
	}
	note := uiText(q.Source)
	if len(q.Times) > 0 && q.Times[len(q.Times)-1] > 0 {
		note += " · " + uiText("最後") + " " + marketDisplayTimeFormat(symbol, time.Unix(q.Times[len(q.Times)-1], 0), "01/02 15:04:05")
	}
	if q.Err != nil {
		note = uiText("上次走勢") + " · " + note
	}
	return note
}
func drawMarketTicks(p *Canvas, symbol string, times []int64, x, y, w int, format string) {
	if len(times) < 2 || w < 110 {
		return
	}
	n := min(len(times), marketTickCount(w, 5, 61))
	for j := 0; j < n; j++ {
		idx := j * (len(times) - 1) / (n - 1)
		if times[idx] <= 0 {
			continue
		}
		t := time.Unix(times[idx], 0).In(marketDisplayLocation(symbol))
		bx := x + j*(w-52)/(n-1)
		p.text(t.Format(format), bx, y, 52, 17, 9, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	}
}
