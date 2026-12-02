package market

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// BZX is often active enough to fill its entire ten-print response in seconds.
// BYX offers another actual execution window. Keep venue priority deterministic
// when the two feeds timestamp separate executions within the same second.
func cboeTape(ctx context.Context, ticker string, s *Snapshot) bool {
	seed := *s
	read := func(venue string) Snapshot {
		request, cancel := context.WithTimeout(ctx, 2700*time.Millisecond)
		defer cancel()
		q := seed
		if getCboeBook(request, ticker, venue, &q) {
			return q
		}
		return Snapshot{}
	}
	byx := make(chan Snapshot, 1)
	go func() { byx <- read("byx") }()
	primary := read("bzx")
	book := combineUSBooks(primary, <-byx)
	if len(book.Times) < 2 {
		other := read("edgx")
		if len(other.Times) > len(book.Times) || (len(other.Times) == len(book.Times) && other.Updated.After(book.Updated)) {
			book = other
		}
	}
	if len(book.Times) == 0 {
		return false
	}
	*s = book
	return true
}

func combineUSBooks(bzx, byx Snapshot) Snapshot {
	if len(bzx.Times) == 0 {
		return byx
	}
	if len(byx.Times) == 0 || bzx.Symbol != byx.Symbol {
		return bzx
	}
	newest, older := bzx, byx
	if byx.Updated.After(bzx.Updated) {
		newest, older = byx, bzx
	}
	if newest.Updated.Sub(older.Updated) > 119*time.Second {
		return newest
	}
	points := make(map[int64]float64, len(bzx.Times)+len(byx.Times))
	for i, at := range byx.Times {
		points[at] = byx.Prices[i]
	}
	// Subsecond ordering is unavailable across venues. Use the BZX execution
	// for a shared second, preserving a measured price and avoiding interpolation.
	for i, at := range bzx.Times {
		points[at] = bzx.Prices[i]
	}
	_ = assignSecondHistory(&newest, points)
	newest.Source = "Cboe BZX／BYX"
	return newest
}

func getCboeBook(ctx context.Context, ticker, venue string, s *Snapshot) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.cboe.com/"+venue+"/book/"+url.PathEscape(ticker)+"/data/", nil)
	if err != nil {
		return false
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	dated := resp.Header.Get("Last-Modified")
	if dated == "" {
		dated = resp.Header.Get("Date")
	}
	stamp, err := http.ParseTime(dated)
	if err != nil || stamp.After(s.Fetched.Add(2*time.Minute)) || s.Fetched.Sub(stamp) > 7*24*time.Hour {
		return false
	}
	return decodeCboe(io.LimitReader(resp.Body, 32<<10), ticker, venue, stamp, s)
}

func decodeCboe(r io.Reader, ticker, venue string, serverTime time.Time, s *Snapshot) bool {
	var wire struct {
		Data struct {
			Symbol, Timestamp, Company string
			Prev                       float64
			Volume                     int64
			Trades                     [][]json.RawMessage
		}
	}
	if json.NewDecoder(r).Decode(&wire) != nil {
		return false
	}
	d := wire.Data
	if d.Symbol != ticker || d.Volume <= 0 || !strings.HasSuffix(d.Timestamp, " US/Eastern") {
		return false
	}
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		return false
	}
	date := serverTime.In(ny)
	if date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
		return false
	}
	parse := func(clock string) (time.Time, error) {
		return time.ParseInLocation("2006-01-02 15:04:05", date.Format("2006-01-02")+" "+clock, ny)
	}
	asOf, err := parse(strings.TrimSuffix(d.Timestamp, " US/Eastern"))
	if err != nil || asOf.After(serverTime.Add(2*time.Minute)) || serverTime.Sub(asOf) > 2*time.Minute {
		return false
	}
	points := make(map[int64]float64)
	var last time.Time
	for _, row := range d.Trades {
		var clock string
		var shares, price float64
		if len(row) < 3 || json.Unmarshal(row[0], &clock) != nil || json.Unmarshal(row[1], &shares) != nil || json.Unmarshal(row[2], &price) != nil || !validPrice(shares) || !validPrice(price) {
			continue
		}
		at, err := parse(clock)
		if err != nil || at.After(asOf) || at.Hour() < 4 || at.Hour() > 20 || (!last.IsZero() && at.After(last)) {
			continue
		}
		if last.IsZero() && asOf.Sub(at) > 5*time.Minute {
			return false
		}
		// Book Viewer orders executions newest first. The first print in a second is its close.
		if _, seen := points[at.Unix()]; !seen {
			points[at.Unix()] = price
		}
		last = at
	}
	if len(points) == 0 || assignSecondHistory(s, points) != nil {
		return false
	}
	s.Source, s.Interval, s.Currency, s.Name = "Cboe "+strings.ToUpper(venue), "逐筆成交", "USD", d.Company
	s.PreviousClose = d.Prev
	return true
}

// Join consecutive Book Viewer responses from the same venue on the exchange
// clock. The chart's fixed window still leaves seconds without prints empty.
func MergeBookTrades(old, next Snapshot) Snapshot {
	if !strings.HasPrefix(old.Source, "Cboe ") || next.Source != old.Source || old.Symbol != next.Symbol || len(old.Times) == 0 || len(next.Times) == 0 {
		return next
	}
	if next.Updated.Before(old.Updated) {
		old.Cached = true
		old.Fetched = next.Fetched
		return old
	}
	if next.Updated.Sub(old.Updated) > 119*time.Second {
		return next
	}
	points := make(map[int64]float64, len(old.Times)+len(next.Times))
	for i, t := range old.Times {
		points[t] = old.Prices[i]
	}
	for i, t := range next.Times {
		points[t] = next.Prices[i]
	}
	_ = assignSecondHistory(&next, points)
	return next
}
