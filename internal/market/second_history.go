package market

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// FetchSecondHistory returns timestamped observations, never interpolated trades.
// Markets without public tick history retain their native minute resolution.
func FetchSecondHistory(ctx context.Context, symbol string) Snapshot {
	s := Snapshot{Symbol: symbol, Range: "1S", Fetched: time.Now()}
	if strings.HasSuffix(symbol, ":CRYPTO") {
		return fetchKrakenSecondHistory(ctx, symbol, s.Fetched, krakenGet)
	}
	if symbol == "IX0001:TPE" {
		short, cancel := context.WithTimeout(ctx, 5*time.Second)
		body, err := historyGET(short, "https://mis.twse.com.tw/stock/api/getChartOhlcStatis.jsp?ex=tse&ch=t00.tw&fqy=1")
		cancel()
		if err == nil && decodeIndexMinutes(body, &s) == nil {
			return s
		}
	}
	if (strings.HasSuffix(symbol, ":TPE") || strings.HasSuffix(symbol, ":TWO")) && symbol != "IX0001:TPE" {
		ticker := strings.SplitN(symbol, ":", 2)[0]
		short, cancel := context.WithTimeout(ctx, 7*time.Second)
		ok := taiwanTape(short, ticker, &s)
		cancel()
		if ok {
			return s
		}
		s = Snapshot{Symbol: symbol, Range: "1S", Fetched: s.Fetched}
		s.Source, s.Interval, s.Currency = "Yahoo 台股", "5 秒彙整", "TWD"
		short, cancel = context.WithTimeout(ctx, 5*time.Second)
		body, err := historyGET(short, "https://tw.stock.yahoo.com/quote/"+url.PathEscape(YahooTicker(symbol))+"/time-sales")
		cancel()
		if err == nil && decodeTaiwanSales(body, &s) == nil {
			return s
		}
	}
	exchange := strings.Split(symbol, ":")
	if len(exchange) == 2 && (exchange[1] == "NASDAQ" || exchange[1] == "NYSE" || exchange[1] == "AMEX") {
		if iexHistory(ctx, exchange[0], &s) {
			return s
		}
		short, cancel := context.WithTimeout(ctx, 6*time.Second)
		book := s
		gotBook := cboeTape(short, exchange[0], &book)
		cancel()
		if gotBook {
			return book
		}
		short, cancel = context.WithTimeout(ctx, 3*time.Second)
		ok := usTape(short, exchange[0], exchange[1], &s)
		cancel()
		if ok {
			return s
		}
	}
	s = FetchRange(ctx, symbol, "1D")
	s.Range, s.Interval = "1S", "1 分鐘價"
	if n := len(s.Times); n > 0 {
		cutoff := s.Times[n-1] - 119
		i := sort.Search(n, func(i int) bool { return s.Times[i] >= cutoff })
		s.Times, s.Prices = s.Times[i:], s.Prices[i:]
		s.Volumes = nil
	}
	return s
}

func historyGET(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) VantorynDesk")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("成交明細 HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 2<<20))
}

func decodeTaiwanSales(body []byte, s *Snapshot) error {
	// Read only the quote's published time-sales list from the page state.
	_, tail, ok := bytes.Cut(body, []byte(`"overviewPriceByTimes"`))
	if !ok {
		return errors.New("未提供成交彙整")
	}
	tail = bytes.TrimSpace(tail)
	if len(tail) == 0 || tail[0] != ':' {
		return errors.New("成交彙整格式不符")
	}
	var series struct {
		Data struct {
			List []struct {
				DetailedTime time.Time
				Price        string
			}
		}
	}
	if err := json.NewDecoder(bytes.NewReader(tail[1:])).Decode(&series); err != nil {
		return err
	}
	points := map[int64]float64{}
	for _, r := range series.Data.List {
		v, err := strconv.ParseFloat(r.Price, 64)
		if err == nil && !r.DetailedTime.IsZero() && validPrice(v) {
			points[r.DetailedTime.Unix()] = v
		}
	}
	return assignSessionHistory(s, points)
}

// A final auction or after-hours print can be the only event within the last
// two minutes. Preserve its headline while displaying the preceding active window.
func assignSessionHistory(s *Snapshot, points map[int64]float64) error {
	if err := assignSecondHistory(s, points); err != nil {
		return err
	}
	price, at := s.Price, s.Updated
	for len(s.Times) == 1 && len(points) > 1 {
		delete(points, s.Times[0])
		if err := assignSecondHistory(s, points); err != nil {
			return err
		}
		if len(s.Times) > 1 {
			break
		}
	}
	if len(s.Times) == 1 {
		s.Times = []int64{at.Unix()}
		s.Prices = []float64{price}
	}
	s.Price, s.Updated = price, at
	return nil
}

func validPrice(v float64) bool { return v > 0 && !math.IsInf(v, 0) && !math.IsNaN(v) }

func assignSecondHistory(s *Snapshot, points map[int64]float64) error {
	if len(points) == 0 {
		return errors.New("未提供歷史成交價")
	}
	times := make([]int64, 0, len(points))
	for at := range points {
		times = append(times, at)
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	last := times[len(times)-1]
	i := sort.Search(len(times), func(i int) bool { return times[i] >= last-119 })
	s.Times = times[i:]
	s.Prices = make([]float64, len(s.Times))
	for i, at := range s.Times {
		s.Prices[i] = points[at]
	}
	s.Price, s.Updated = points[last], time.Unix(last, 0)
	return nil
}

func decodeIndexMinutes(body []byte, s *Snapshot) error {
	var wire struct {
		Rtcode, Ch string
		OhlcArray  []struct {
			T string
			C string
		}
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return err
	}
	if wire.Rtcode != "0000" || wire.Ch != "t00.tw" {
		return errors.New("未取得加權指數")
	}
	points := make(map[int64]float64, len(wire.OhlcArray))
	for _, r := range wire.OhlcArray {
		ms, e := strconv.ParseInt(r.T, 10, 64)
		v, err := strconv.ParseFloat(r.C, 64)
		// MIS timestamps a minute bucket at its end, even while it is forming.
		if !s.Fetched.IsZero() && ms > s.Fetched.UnixMilli() {
			continue
		}
		if e == nil && err == nil && ms > 1e12 && validPrice(v) {
			points[ms/1000] = v
		}
	}
	if err := assignSessionHistory(s, points); err != nil {
		return err
	}
	s.Source, s.Interval, s.Currency = "TWSE MIS", "1 分鐘價", "點"
	return nil
}
