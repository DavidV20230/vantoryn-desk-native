package market

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Snapshot struct {
	SessionStart, SessionEnd                                int64
	ExchangeZone                                            string
	Symbol, Name, Currency, Range, Interval, Source         string
	Price, PreviousClose, Open, High, Low, Volume, Bid, Ask float64
	ChartBase                                               float64 // Selected range baseline, not necessarily the preceding session close.
	Times                                                   []int64
	Prices, Volumes                                         []float64
	Updated, Fetched                                        time.Time
	Cached                                                  bool
	Err                                                     error
}
type yahooChart struct {
	Chart struct {
		Result []struct {
			Meta struct {
				ExchangeZone  string `json:"exchangeTimezoneName"`
				TradingPeriod struct {
					Regular struct{ Start, End int64 } `json:"regular"`
				} `json:"currentTradingPeriod"`
				DataGranularity     string  `json:"dataGranularity"`
				Currency            string  `json:"currency"`
				RegularMarketPrice  float64 `json:"regularMarketPrice"`
				ChartPreviousClose  float64 `json:"chartPreviousClose"`
				PreviousClose       float64 `json:"previousClose"`
				RegularMarketTime   int64   `json:"regularMarketTime"`
				LongName            string  `json:"longName"`
				ShortName           string  `json:"shortName"`
				RegularMarketVolume float64 `json:"regularMarketVolume"`
			} `json:"meta"`
			Timestamp  []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Open, High, Low, Close, Volume []*float64
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error json.RawMessage `json:"error"`
	} `json:"chart"`
}

var RangeOrder = []string{"1S", "1D", "5D", "1M", "6M", "1Y"}

func RangeParams(r string) (interval, span string) {
	switch strings.ToUpper(strings.TrimSpace(r)) {
	case "1D":
		return "1m", "1d"
	case "5D":
		return "5m", "5d"
	case "1M":
		return "30m", "1mo"
	case "6M":
		return "1d", "6mo"
	case "1Y":
		return "1d", "1y"
	default:
		return "5m", "5d"
	}
}
func YahooTicker(symbol string) string {
	p := strings.Split(strings.TrimSpace(symbol), ":")
	code := strings.ToUpper(strings.TrimSpace(p[0]))
	if code == "" {
		return ""
	}
	if len(p) < 2 {
		return code
	}
	switch strings.ToUpper(strings.TrimSpace(p[1])) {
	case "TPE":
		if code == "IX0001" {
			return "^TWII"
		}
		return code + ".TW"
	case "TWO":
		return code + ".TWO"
	case "TSE":
		return code + ".T"
	case "INDEXNASDAQ", "INDEXDJX", "INDEXSP":
		switch code {
		case ".IXIC", ".DJI":
			return "^" + strings.TrimPrefix(code, ".")
		case ".INX":
			return "^GSPC"
		case "SOX":
			return "^SOX"
		default:
			return code
		}
	case "CRYPTO":
		return code + "-USD"
	default:
		return code
	}
}

// Fetch requests the current session plus a compact chart for a last-bar
// fallback. A multi-day chart baseline is not the previous session's close.
func Fetch(ctx context.Context, symbol string) Snapshot {
	return fetchYahoo(ctx, symbol, "1D", "5m", "1d")
}

func FetchRange(ctx context.Context, symbol, rng string) Snapshot {
	interval, span := RangeParams(rng)
	if span == "5d" {
		rng = "5D"
	} else {
		rng = strings.ToUpper(strings.TrimSpace(rng))
	}
	return fetchYahoo(ctx, symbol, rng, interval, span)
}

func fetchYahoo(ctx context.Context, symbol, rng, interval, span string) Snapshot {
	s := Snapshot{Symbol: symbol, Range: rng, Interval: interval, Source: "Yahoo Chart", Fetched: time.Now()}
	ticker := YahooTicker(symbol)
	if ticker == "" {
		s.Err = errors.New("無效股票代碼")
		return s
	}
	u := "https://query1.finance.yahoo.com/v8/finance/chart/" + url.PathEscape(ticker) + "?" +
		url.Values{"interval": {interval}, "range": {span}}.Encode()
	b, err := getMarketJSON(ctx, yahooClient, u, s.Source, "Mozilla/5.0 (Windows NT 10.0; Win64; x64) VantorynDesk", 4<<20)
	if err != nil {
		s.Err = err
		return s
	}
	return decodeChart(s, b)
}

func DecodeChart(symbol, rng string, b []byte) Snapshot {
	interval, _ := RangeParams(rng)
	return decodeChart(Snapshot{Symbol: symbol, Range: rng, Interval: interval, Source: "Yahoo Chart"}, b)
}

func decodeChart(s Snapshot, b []byte) Snapshot {
	s.Fetched = time.Now()
	var d yahooChart
	if err := json.Unmarshal(b, &d); err != nil {
		s.Err = err
		return s
	}
	if len(d.Chart.Error) > 0 && string(d.Chart.Error) != "null" {
		s.Err = errors.New("Yahoo Chart 無法提供此報價")
		return s
	}
	if len(d.Chart.Result) == 0 {
		s.Err = errors.New("報價服務沒有返回資料")
		return s
	}
	item := d.Chart.Result[0]
	s.Name = item.Meta.ShortName
	if s.Name == "" {
		s.Name = item.Meta.LongName
	}
	s.SessionStart, s.SessionEnd = item.Meta.TradingPeriod.Regular.Start, item.Meta.TradingPeriod.Regular.End
	s.ExchangeZone = item.Meta.ExchangeZone
	s.Currency = item.Meta.Currency
	if item.Meta.DataGranularity != "" {
		s.Interval = item.Meta.DataGranularity
	}
	s.ChartBase = positive(item.Meta.ChartPreviousClose)
	s.PreviousClose = positive(item.Meta.PreviousClose)
	if s.PreviousClose == 0 && strings.EqualFold(strings.TrimSpace(s.Range), "1D") {
		s.PreviousClose = s.ChartBase
	}

	var bars []marketBar
	maxStamp := s.Fetched.Add(5 * time.Minute).Unix()
	if len(item.Indicators.Quote) > 0 {
		q := item.Indicators.Quote[0]
		bars = make([]marketBar, 0, len(item.Timestamp))
		for i, stamp := range item.Timestamp {
			close := at(q.Close, i)
			if close == 0 || stamp <= 0 || stamp > maxStamp {
				continue
			}
			bars = append(bars, marketBar{stamp, close, at(q.Open, i), at(q.High, i), at(q.Low, i), at(q.Volume, i)})
		}
	}
	appendMarketBars(&s, bars, false)

	s.Price = positive(item.Meta.RegularMarketPrice)
	s.Volume = positive(item.Meta.RegularMarketVolume)
	stamp := item.Meta.RegularMarketTime
	if s.Price > 0 && stamp > 0 && stamp <= maxStamp {
		s.Updated = time.Unix(stamp, 0)
	}
	if i := len(s.Prices) - 1; i >= 0 && (s.Price == 0 || s.Updated.IsZero() || s.Times[i] > s.Updated.Unix()) {
		s.Price = s.Prices[i]
		s.Updated = time.Unix(s.Times[i], 0)
		// Metadata volume measures a session, not the fallback bar.
		s.Volume = 0
	}
	if s.Price == 0 {
		s.Err = errors.New("未取得有效報價")
	}
	return s
}

type marketBar struct {
	at                             int64
	close, open, high, low, volume float64
}

// Stable sorting keeps the last valid provider correction for each time.
// The same normalized order is used for price, timestamp, volume and extrema.
func appendMarketBars(s *Snapshot, bars []marketBar, sumVolume bool) {
	sort.SliceStable(bars, func(i, j int) bool { return bars[i].at < bars[j].at })
	for i, bar := range bars {
		if i+1 < len(bars) && bar.at == bars[i+1].at {
			continue
		}
		s.Times = append(s.Times, bar.at)
		s.Prices = append(s.Prices, bar.close)
		s.Volumes = append(s.Volumes, bar.volume)
		if sumVolume {
			s.Volume += bar.volume
		}
		if s.Open == 0 {
			s.Open = bar.open
		}
		if bar.high > s.High {
			s.High = bar.high
		}
		if bar.low > 0 && (s.Low == 0 || bar.low < s.Low) {
			s.Low = bar.low
		}
	}
}

func positive(v float64) float64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func at(values []*float64, i int) float64 {
	if i >= len(values) || values[i] == nil {
		return 0
	}
	return positive(*values[i])
}

func SMA(prices []float64, period int) []float64 {
	result := make([]float64, len(prices))
	if period < 1 {
		return result
	}
	total := 0.0
	for i, p := range prices {
		total += p
		if i >= period {
			total -= prices[i-period]
		}
		if i >= period-1 {
			result[i] = total / float64(period)
		}
	}
	return result
}
