package market

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

func iexHistory(ctx context.Context, ticker string, s *Snapshot) bool {
	key, secret := os.Getenv("VANTORYN_ALPACA_KEY_ID"), os.Getenv("VANTORYN_ALPACA_SECRET_KEY")
	if key == "" || secret == "" {
		return false
	}
	// Descending order includes the last trading session on weekends.
	params := url.Values{"feed": {"iex"}, "sort": {"desc"}, "limit": {"1000"}, "start": {time.Now().UTC().AddDate(0, 0, -10).Format(time.RFC3339)}}
	short, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	values := make(map[int64]float64)
	last := int64(0)
	for page := 0; page < 4; page++ {
		req, err := http.NewRequestWithContext(short, http.MethodGet, "https://data.alpaca.markets/v2/stocks/"+url.PathEscape(ticker)+"/trades?"+params.Encode(), nil)
		if err != nil {
			break
		}
		req.Header.Set("APCA-API-KEY-ID", key)
		req.Header.Set("APCA-API-SECRET-KEY", secret)
		resp, err := client.Do(req)
		if err != nil {
			break
		}
		var data iexPage
		err = readIEXPage(resp, &data)
		if err != nil || data.Symbol != ticker || len(data.Trades) == 0 {
			break
		}
		for _, v := range data.Trades {
			at := v.Time.Unix()
			if !validPrice(v.Price) || at <= 0 {
				continue
			}
			if last == 0 {
				last = at
			}
			if at < last-119 {
				break
			}
			if _, found := values[at]; !found {
				values[at] = v.Price
			}
		}
		if data.Next == "" || data.Trades[len(data.Trades)-1].Time.Unix() <= last-119 {
			break
		}
		params.Set("page_token", data.Next)
	}
	if assignSecondHistory(s, values) != nil {
		return false
	}
	s.Source, s.Interval, s.Currency = "Alpaca IEX", "逐筆成交", "USD"
	return true
}

type iexPage struct {
	Symbol string
	Next   string `json:"next_page_token"`
	Trades []struct {
		Time  time.Time `json:"t"`
		Price float64   `json:"p"`
	}
}

func readIEXPage(resp *http.Response, p *iexPage) error {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("IEX HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(p)
}
