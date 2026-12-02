package main

import (
	"strings"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

type liveQuotePoint struct {
	At       int64
	Price    float64
	observed time.Time
}

// Retain updates for every fetched stock, independently of which chart is open.
// A provider timestamp prevents a fresh HTTP response from re-dating an old close.
func appendLiveQuote(points []liveQuotePoint, q market.Snapshot) []liveQuotePoint {
	if q.Price <= 0 || q.Err != nil || q.Updated.IsZero() {
		return points
	}
	at := q.Updated.Unix()
	if n := len(points); n > 0 {
		switch {
		case points[n-1].At > at:
			return points
		case points[n-1].At == at:
			points[n-1].Price = q.Price
			return points
		}
	}
	first := 0
	for first < len(points) && points[first].At < at-119 {
		first++
	}
	return append(points[first:], liveQuotePoint{At: at, Price: q.Price, observed: q.Updated})
}

func liveQuoteSnapshot(q, history market.Snapshot, points []liveQuotePoint) market.Snapshot {
	if history.HasEquityTape() {
		points = nil
	}
	if q.Price <= 0 {
		q = history
	}
	q.Range = "1S"
	q.Interval = history.Interval
	if q.Interval == "" {
		q.Interval = "來源報價"
		if history.Symbol == "" && strings.HasSuffix(q.Symbol, ":CRYPTO") && len(points) > 0 {
			q.Interval = "逐筆成交"
		}
	}
	q.Times, q.Prices, q.Volumes = nil, nil, nil
	if history.Err != nil && q.Err == nil && q.Price <= 0 {
		q.Err = history.Err
	}
	end := int64(0)
	if len(history.Times) > 0 {
		end = history.Times[len(history.Times)-1]
	}
	// When sources are delayed by different amounts, keep the historical series
	// on its own clock. The headline can independently show the fresher quote.
	if history.Source != "Kraken" && end > 0 && len(points) > 0 && points[len(points)-1].At > end+119 {
		points = nil
	}
	if len(points) > 0 && points[len(points)-1].At > end {
		end = points[len(points)-1].At
	}
	if end <= 0 {
		return q
	}
	start := end - 119
	q.Times = make([]int64, 120)
	q.Prices = make([]float64, 120)
	for i := range q.Times {
		q.Times[i] = start + int64(i)
	}
	for i, at := range history.Times {
		if at >= start && at <= end && i < len(history.Prices) {
			q.Prices[at-start] = history.Prices[i]
		}
	}
	for _, p := range points {
		if p.At >= start && p.At <= end {
			if history.Source == "Kraken" && validMarketPrice(q.Prices[p.At-start]) {
				// Prefer the completed REST bucket when both feeds cover
				// it. Compare the true timestamps for the newest bucket.
				if p.At < history.Updated.Unix() || (p.At == history.Updated.Unix() && history.Updated.After(p.observed)) {
					continue
				}
			}
			q.Prices[p.At-start] = p.Price
		}
	}
	return q
}

func secondHistoryLegend(chart, history market.Snapshot) string {
	if len(chart.Times) == 0 {
		if history.Err != nil {
			return "歷史資料暫不可用 · 稍後自動重試"
		}
		return "正在取得最近兩分鐘的歷史資料…"
	}
	source := history.Source
	if source == "" {
		source = chart.Source
	}
	stamp := time.Unix(chart.Times[len(chart.Times)-1], 0).Local().Format("01/02 15:04:05")
	if strings.HasSuffix(chart.Symbol, ":CRYPTO") || market.IsTokyoInstrument(chart.Symbol) {
		stamp = marketDisplayTimeFormat(chart.Symbol, time.Unix(chart.Times[len(chart.Times)-1], 0), "01/02 15:04:05")
	}
	label := strings.TrimSpace(uiText(source)+" "+uiText(chart.Interval)) + " · " + uiText("截至") + " " + stamp
	if history.Cached {
		label = uiText("上次取得") + " · " + label
	}
	if history.Err != nil {
		label += " · " + uiText("更新失敗")
	}
	return label
}

// Prefer the most recent provider timestamp. On a tie the exchange wins.
func preferredQuote(first, second market.Snapshot) market.Snapshot {
	if second.Err != nil || second.Price <= 0 {
		return first
	}
	if first.Err != nil || first.Price <= 0 || second.Updated.After(first.Updated) || (second.Updated.Equal(first.Updated) && second.Source == "TWSE MIS") {
		return second
	}
	return first
}

// Keep the daily reference and order book while updating the headline with
// a newer measured price. A minute bar's opening timestamp is not a trade.
func applyTrade(base, trade market.Snapshot) market.Snapshot {
	if trade.Price <= 0 || trade.Updated.IsZero() || trade.Err != nil {
		return base
	}
	at := base.Updated
	if base.Price > 0 && at.IsZero() {
		at = base.Fetched
	}
	if !trade.Updated.After(at) {
		return base
	}
	if strings.HasSuffix(trade.Symbol, ":CRYPTO") && !sameUTCDate(base.Fetched, trade.Updated) {
		// A fresh stream tick must not make yesterday's REST opening price
		// look like today's UTC opening price.
		base.Open = 0
	}
	if trade.PreviousClose > 0 {
		base.PreviousClose = trade.PreviousClose
	}
	if base.Name == "" {
		base.Name = trade.Name
	}
	base.Symbol, base.Currency = trade.Symbol, trade.Currency
	base.Price, base.Updated, base.Source, base.Err = trade.Price, trade.Updated, trade.Source, nil
	if base.Fetched.Before(trade.Fetched) {
		base.Fetched = trade.Fetched
	}
	return base
}

// secondChartCache retains one result per panel. Callers hold quoteMu.
// Published snapshots' series are immutable; a new update invalidates only its symbol.
type secondChartEntry struct {
	symbol   string
	snapshot market.Snapshot
}
type secondChartCache struct{ slots [2]secondChartEntry }

func (c *secondChartCache) slot(symbol string) int {
	if strings.HasSuffix(symbol, ":CRYPTO") {
		return 1
	}
	return 0
}
func (c *secondChartCache) invalidate(symbol string) {
	s := &c.slots[c.slot(symbol)]
	if s.symbol == symbol {
		*s = secondChartEntry{}
	}
}
func (c *secondChartCache) get(symbol string, build func() market.Snapshot) market.Snapshot {
	s := &c.slots[c.slot(symbol)]
	if symbol == "" {
		return build()
	}
	if s.symbol != symbol {
		s.symbol, s.snapshot = symbol, build()
	}
	return s.snapshot
}

func appendCryptoTrade(points []liveQuotePoint, q market.Snapshot) []liveQuotePoint {
	if !validMarketPrice(q.Price) || q.Err != nil || q.Updated.IsZero() {
		return points
	}
	at := q.Updated.Unix()
	if n := len(points); n > 0 && points[n-1].At > at {
		if at < points[n-1].At-119 {
			return points
		}
		for i, p := range points {
			if p.At == at {
				if !p.observed.After(q.Updated) {
					points[i] = liveQuotePoint{At: at, Price: q.Price, observed: q.Updated}
				}
				return points
			}
			if p.At > at {
				points = append(points, liveQuotePoint{})
				copy(points[i+1:], points[i:])
				points[i] = liveQuotePoint{At: at, Price: q.Price, observed: q.Updated}
				return points
			}
		}
	}
	if n := len(points); n > 0 && points[n-1].At == at && points[n-1].observed.After(q.Updated) {
		return points
	}
	return appendLiveQuote(points, q)
}
