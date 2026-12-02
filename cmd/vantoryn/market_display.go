package main

import (
	"math"
	"strings"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

func validMarketPrice(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}

// Headlines never combine a price from one snapshot with the comparison
// fields or timestamp of another. A stale but known price is still usable.
func displayTrade(live, chart market.Snapshot, crypto bool) (market.Snapshot, bool) {
	if validMarketPrice(live.Price) && (crypto || !validMarketPrice(chart.Price) ||
		!chart.Updated.After(live.Updated)) {
		return live, false
	}
	if validMarketPrice(chart.Price) {
		return chart, true
	}
	return live, false
}

func displayMarketChange(q market.Snapshot, crypto, chartFallback bool, now time.Time) (diff, pct float64, ok bool) {
	ref := q.PreviousClose
	if crypto {
		// The Kraken REST ticker documents its "today" open at midnight UTC.
		// OHLC range opens and cached opens from the previous UTC day are not it.
		if chartFallback || !strings.Contains(q.Source, "Kraken") || !sameUTCDate(q.Fetched, now) {
			return 0, 0, false
		}
		ref = q.Open
	}
	if !validMarketPrice(q.Price) || !validMarketPrice(ref) {
		return 0, 0, false
	}
	diff = q.Price - ref
	return diff, diff / ref * 100, true
}

func sameUTCDate(a, b time.Time) bool {
	return !a.IsZero() && !b.IsZero() &&
		a.UTC().Year() == b.UTC().Year() && a.UTC().YearDay() == b.UTC().YearDay()
}

var marketTaipei = time.FixedZone("UTC+8", 8*60*60)
var marketTokyo = time.FixedZone("JST", 9*60*60)

func marketDisplayLocation(symbol string) *time.Location {
	switch {
	case strings.HasSuffix(symbol, ":CRYPTO"):
		return time.UTC
	case strings.HasSuffix(symbol, ":TPE") || strings.HasSuffix(symbol, ":TWO"):
		return marketTaipei
	case market.IsTokyoInstrument(symbol):
		return marketTokyo
	default:
		return time.Local
	}
}

func marketDisplayTimeFormat(symbol string, observed time.Time, format string) string {
	if observed.IsZero() {
		return ""
	}
	loc := marketDisplayLocation(symbol)
	tag := "本機"
	switch loc {
	case time.UTC:
		tag = "UTC"
	case marketTaipei:
		tag = "台灣"
	case marketTokyo:
		tag = "JST"
	}
	return observed.In(loc).Format(format) + " " + uiText(tag)
}

// A REST lookup time is never described as an exchange transaction time.
func marketDisplayStamp(symbol string, q market.Snapshot, chartFallback bool) string {
	const format = "01/02 15:04:05"
	if !q.Updated.IsZero() {
		tag := "報價"
		if chartFallback {
			tag = "走勢樣本"
		}
		return uiText(tag) + " " + marketDisplayTimeFormat(symbol, q.Updated, format)
	}
	if !q.Fetched.IsZero() {
		return uiText("查詢") + " " + marketDisplayTimeFormat(symbol, q.Fetched, format)
	}
	return "資料時間未提供"
}

type stockHeading struct {
	title, symbol, status, price, change, source pickerRect
	chartY, chartH                               int
}

func stockHeadingLayout(x, w, h int) stockHeading {
	left, usable := x+16, w-32
	g := stockHeading{
		title:  pickerRect{left, 77, usable, 33},
		symbol: pickerRect{left, 110, usable, 19},
	}
	if usable >= 450 {
		tagW := min(215, usable/3)
		g.price = pickerRect{left, 136, usable - tagW - 5, 45}
		g.change = pickerRect{left + usable - tagW, 136, tagW, 45}
		g.status = pickerRect{left + usable - tagW, 110, tagW, 19}
		g.symbol.W -= tagW + 8
		g.source = pickerRect{left, 182, usable, 18}
		g.chartY = 203
	} else {
		g.price = pickerRect{left, 130, usable, 39}
		g.change = pickerRect{left, 169, usable / 2, 24}
		g.status = pickerRect{left + usable/2 + 4, 169, usable - usable/2 - 4, 24}
		g.source = pickerRect{left, 194, usable, 18}
		g.chartY = 215
	}
	// 47px inside the chart frame below the plot contains volume/time ticks.
	// Its border must finish above the legend even at narrow detail width.
	g.chartH = h - 103 - 6 - g.chartY - 47
	return g
}

func marketPlotBounds(series []float64, baseline float64, floor float64) (low, high float64, ok bool) {
	low, high = math.Inf(1), math.Inf(-1)
	for _, v := range series {
		if validMarketPrice(v) {
			low, high = math.Min(low, v), math.Max(high, v)
		}
	}
	if !validMarketPrice(high) {
		return 0, 0, false
	}
	if validMarketPrice(baseline) {
		low, high = math.Min(low, baseline), math.Max(high, baseline)
	}
	pad := math.Max((high-low)*.08, math.Max(high*.00001, floor))
	low, high = math.Max(0, low-pad), high+pad
	return low, high, validMarketPrice(high) && high > low
}

// Leave enough space between x-axis ticks to show at actual desktop scale.
func marketTickCount(width, ideal, minimumSpacing int) int {
	return min(ideal, max(2, 1+(width-52)/max(1, minimumSpacing)))
}

// Emit at most first, trough, peak, last per pixel for a contiguous finite
// run. Retain original indices for hover geometry; signal blanks rather than
// inventing a line through missing samples.
func marketPixelSamples(values []float64, width int, emit func(int)) {
	n := len(values)
	if n < 2 || width < 2 {
		return
	}
	for i := 0; i < n; {
		if !validMarketPrice(values[i]) {
			for i < n && !validMarketPrice(values[i]) {
				i++
			}
			emit(-1)
			continue
		}
		x := i * (width - 1) / (n - 1)
		first, lo, hi := i, i, i
		for ; i < n && validMarketPrice(values[i]) && i*(width-1)/(n-1) == x; i++ {
			if values[i] < values[lo] {
				lo = i
			}
			if values[i] > values[hi] {
				hi = i
			}
		}
		if lo > hi {
			lo, hi = hi, lo
		}
		last := -1
		for _, at := range [4]int{first, lo, hi, i - 1} {
			if at != last {
				emit(at)
				last = at
			}
		}
	}
}

type compactMarketGeometry struct {
	title, status, price, change, detail pickerRect
	plotTop, plotBottom                  int
}

// Keep the price, change, and source on independent hit-free text regions.
// The footer remains shared with the other compact widgets.
func compactMarketLayout(w, h int, hasChange bool) compactMarketGeometry {
	left, inner := 15, w-30
	titleWidth, priceWidth := inner*56/100, inner
	changeWidth := 0
	if hasChange {
		changeWidth = min(125, max(87, inner/3))
		priceWidth -= changeWidth + 5
	}
	return compactMarketGeometry{
		title:   pickerRect{left, 53, titleWidth, 21},
		status:  pickerRect{left + titleWidth + 4, 53, inner - titleWidth - 4, 21},
		price:   pickerRect{left, 75, priceWidth, 32},
		change:  pickerRect{left + priceWidth + 5, 75, changeWidth, 32},
		detail:  pickerRect{left, h - 63, inner, 18},
		plotTop: 108, plotBottom: h - 65,
	}
}

func compactMarketStatus(symbol string, q market.Snapshot, fallback bool, now time.Time) string {
	if !validMarketPrice(q.Price) {
		if q.Err != nil {
			return "來源暫不可用"
		}
		return "更新中"
	}
	if fallback {
		return "走勢樣本"
	}
	if q.Err != nil {
		return "上次報價"
	}
	session := market.MarketSession(symbol, now, q)
	switch {
	case strings.HasSuffix(symbol, ":CRYPTO"):
		if !session.QuoteFresh {
			return "待更新"
		}
		return "USD 現貨"
	case strings.Contains(session.Label, "休市"):
		return "週末休市"
	case strings.Contains(session.Label, "收盤已"):
		return "已收盤"
	case strings.Contains(session.Label, "尚未開盤"):
		return "未開盤"
	case strings.Contains(session.Label, "午休"):
		return "午休時段"
	case !session.QuoteFresh:
		return "待報價確認"
	case strings.Contains(session.Label, "盤前"):
		return "盤前"
	case strings.Contains(session.Label, "盤後"):
		return "盤後"
	case strings.Contains(session.Label, "可能延遲"):
		return "報價可能延遲"
	default:
		return "盤中"
	}
}
