package market

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type krakenTradeObservation struct {
	at    float64
	price float64
}

type krakenTradePage struct {
	last     string
	received int
	points   []krakenTradeObservation
}

func decodeKrakenTradePage(body []byte) (krakenTradePage, error) {
	var page krakenTradePage
	var wire struct {
		Error  []string
		Result map[string]json.RawMessage
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return page, err
	}
	if len(wire.Error) > 0 {
		return page, errors.New(strings.Join(wire.Error, ", "))
	}
	if raw := wire.Result["last"]; len(raw) > 0 {
		_ = json.Unmarshal(raw, &page.last)
	}
	var seen bool
	for key, raw := range wire.Result {
		if key == "last" {
			continue
		}
		if seen {
			return krakenTradePage{}, errors.New("Kraken 傳回多個現貨交易對")
		}
		seen = true
		var rows [][]json.RawMessage
		if err := json.Unmarshal(raw, &rows); err != nil {
			return page, err
		}
		page.received = len(rows)
		for _, r := range rows {
			if len(r) < 3 {
				continue
			}
			var price string
			var at float64
			if json.Unmarshal(r[0], &price) != nil || json.Unmarshal(r[2], &at) != nil || at < 1 {
				continue
			}
			if v, err := strconv.ParseFloat(price, 64); err == nil && validPrice(v) {
				page.points = append(page.points, krakenTradeObservation{at, v})
			}
		}
	}
	return page, nil
}

func assignKrakenTrades(s *Snapshot, pages ...krakenTradePage) error {
	points := map[int64]float64{}
	latest := map[int64]float64{}
	for _, page := range pages {
		for _, row := range page.points {
			sec := int64(row.at)
			if row.at >= latest[sec] {
				points[sec], latest[sec] = row.price, row.at
			}
		}
	}
	if err := assignSecondHistory(s, points); err != nil {
		return err
	}
	// Keep the actual sub-second timestamp so the first WebSocket event
	// cannot replace a later REST print in the same second.
	last := latest[s.Updated.Unix()]
	sec, frac := int64(last), last-float64(int64(last))
	s.Updated = time.Unix(sec, int64(frac*1e9))
	return nil
}

func decodeRecentTrades(body []byte, s *Snapshot) error {
	page, err := decodeKrakenTradePage(body)
	if err != nil {
		return err
	}
	return assignKrakenTrades(s, page)
}

func fetchKrakenSecondHistory(ctx context.Context, symbol string, now time.Time, get func(context.Context, string, int64) ([]byte, error)) Snapshot {
	s := Snapshot{Symbol: symbol, Range: "1S", Source: "Kraken", Interval: "逐筆成交", Currency: "USD", Fetched: now}
	pair, err := KrakenPair(symbol)
	if err != nil {
		s.Err = err
		return s
	}
	endpoint := "Trades?pair=" + url.QueryEscape(pair)
	fetch := func(path string) (krakenTradePage, error) {
		body, err := get(ctx, path, 1<<20)
		if err != nil {
			return krakenTradePage{}, err
		}
		return decodeKrakenTradePage(body)
	}
	head, err := fetch(endpoint)
	if err != nil {
		s.Err = err
		return s
	}
	if s.Err = assignKrakenTrades(&s, head); s.Err != nil {
		return s
	}
	cutoff := s.Updated.Unix() - 119
	if head.received < 1000 || s.Times[0] <= cutoff {
		return s
	}
	// The default response has up to 1000 prints, not two minutes. On a
	// busy pair backfill from the window's leading edge with the provider's
	// nanosecond cursor. Limit the extra requests; do not fill any holes.
	cursor := strconv.FormatInt(time.Unix(cutoff, 0).UnixNano()-1, 10)
	pages := make([]krakenTradePage, 0, 3)
	headStart := s.Times[0]
	for i := 0; i < 2 && ctx.Err() == nil; i++ {
		more, e := fetch(endpoint + "&since=" + url.QueryEscape(cursor))
		if e != nil || len(more.points) == 0 {
			break
		}
		pages = append(pages, more)
		overlap := false
		for _, row := range more.points {
			if int64(row.at) >= headStart {
				overlap = true
				break
			}
		}
		next, e := strconv.ParseUint(more.last, 10, 64)
		current, _ := strconv.ParseUint(cursor, 10, 64)
		if overlap || more.received < 1000 || e != nil || next <= current {
			break
		}
		cursor = more.last
	}
	if len(pages) > 0 {
		// Prefer the original latest page on identical timestamps.
		pages = append(pages, head)
		_ = assignKrakenTrades(&s, pages...)
	}
	return s
}

// MergeKrakenSecondHistory retains prior verified prints that a capped
// response no longer covers. It never creates a price in an empty second.
func MergeKrakenSecondHistory(previous, next Snapshot) Snapshot {
	if previous.Symbol != next.Symbol || previous.Source != "Kraken" || next.Source != "Kraken" || len(previous.Times) == 0 || len(next.Times) == 0 || next.Err != nil {
		return next
	}
	points := map[int64]float64{}
	for _, sample := range []Snapshot{previous, next} {
		for i, at := range sample.Times {
			if i < len(sample.Prices) && validPrice(sample.Prices[i]) {
				points[at] = sample.Prices[i]
			}
		}
	}
	newest := next
	if previous.Updated.After(next.Updated) {
		newest = previous
	}
	next.Times, next.Prices = nil, nil
	if assignSecondHistory(&next, points) == nil {
		next.Price, next.Updated = newest.Price, newest.Updated
		next.Prices[len(next.Prices)-1] = newest.Price
	}
	return next
}
