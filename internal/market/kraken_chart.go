package market

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func krakenChartParams(rng string) (interval, days int, label string) {
	switch strings.ToUpper(rng) {
	case "1D":
		return 5, 1, "5m"
	case "5D":
		return 15, 5, "15m"
	case "1M":
		return 60, 30, "1h"
	case "6M":
		return 1440, 183, "1d"
	case "1Y":
		return 1440, 365, "1d"
	default:
		return 5, 1, "5m"
	}
}

func FetchKrakenRange(ctx context.Context, symbol, rng string) Snapshot {
	s := Snapshot{Symbol: symbol, Source: "Kraken OHLC", Currency: "USD", Range: rng, Fetched: time.Now()}
	pair, err := KrakenPair(symbol)
	if err != nil {
		s.Err = err
		return s
	}
	interval, _, _ := krakenChartParams(rng)
	b, err := krakenGet(ctx, "OHLC?pair="+url.QueryEscape(pair)+"&interval="+strconv.Itoa(interval), 512<<10)
	if err != nil {
		s.Err = err
		return s
	}
	return krakenTimeline(DecodeKrakenChart(symbol, rng, b), int64(interval)*60)
}

func DecodeKrakenChart(symbol, rng string, b []byte) Snapshot {
	s := Snapshot{Symbol: symbol, Source: "Kraken OHLC", Currency: "USD", Range: rng, Fetched: time.Now()}
	_, days, label := krakenChartParams(rng)
	s.Interval = label
	var wire struct {
		Error  []string                   `json:"error"`
		Result map[string]json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(b, &wire); err != nil {
		s.Err = err
		return s
	}
	if len(wire.Error) > 0 {
		s.Err = errors.New(strings.Join(wire.Error, "; "))
		return s
	}
	cutoff := s.Fetched.Add(-time.Duration(days) * 24 * time.Hour).Unix()
	maxStamp := s.Fetched.Add(5 * time.Minute).Unix()
	var series json.RawMessage

	for key, raw := range wire.Result {
		if key == "last" {
			continue
		}
		if series != nil {
			s.Err = errors.New("Kraken 傳回多個走勢交易對")
			return s
		}
		series = raw
	}
	if series != nil {
		var bars [][]json.RawMessage
		if err := json.Unmarshal(series, &bars); err != nil {
			s.Err = err
			return s
		}
		parse := func(val json.RawMessage) float64 {
			var txt string
			if json.Unmarshal(val, &txt) != nil {
				return 0
			}
			v, _ := strconv.ParseFloat(txt, 64)
			return positive(v)
		}
		valid := make([]marketBar, 0, len(bars))
		for _, bar := range bars {
			if len(bar) < 7 {
				continue
			}
			var timestamp int64
			if json.Unmarshal(bar[0], &timestamp) != nil || timestamp < cutoff || timestamp > maxStamp {
				continue
			}
			if closePrice := parse(bar[4]); closePrice > 0 {
				valid = append(valid, marketBar{timestamp, closePrice, parse(bar[1]), parse(bar[2]), parse(bar[3]), parse(bar[6])})
			}
		}
		appendMarketBars(&s, valid, true)
		if last := len(s.Prices) - 1; last >= 0 {
			s.Price = s.Prices[last]
			// Kraken OHLC timestamps identify the start of each candle, not
			// the last trade. The current uncommitted candle is real data.
			s.Updated = time.Unix(s.Times[last], 0)
		}
	}

	if len(s.Prices) == 0 {
		s.Err = fmt.Errorf("Kraken 沒有 %s 走勢資料", rng)
	}
	return s
}

// Align returned candle closes to their actual times. A missing bucket is a
// zero-value sentinel, not a price. Neither start nor end is extended.
func krakenTimeline(s Snapshot, seconds int64) Snapshot {
	if len(s.Times) < 2 || len(s.Times) != len(s.Prices) || seconds <= 0 {
		return s
	}
	start, end := s.Times[0], s.Times[len(s.Times)-1]
	if end <= start || (end-start)%seconds != 0 {
		return s
	}
	buckets := 1 + (end-start)/seconds
	if buckets > 721 || buckets == int64(len(s.Times)) {
		return s
	}
	out := s
	out.Times, out.Prices, out.Volumes = make([]int64, buckets), make([]float64, buckets), make([]float64, buckets)
	for i := range out.Times {
		out.Times[i] = start + int64(i)*seconds
	}
	for i, at := range s.Times {
		if at < start || at > end || (at-start)%seconds != 0 {
			return s
		}
		j := (at - start) / seconds
		out.Prices[j] = s.Prices[i]
		if i < len(s.Volumes) {
			out.Volumes[j] = s.Volumes[i]
		}
	}
	return out
}
