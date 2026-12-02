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

// SearchYahooStocks complements the embedded TWSE/TPEx catalogue with current
// US symbol suggestions. Search results are suggestions, not verified quotes.
func SearchYahooStocks(ctx context.Context, query string, limit int) []StockItem {
	query = strings.TrimSpace(query)
	if len(query) < 2 || limit < 1 {
		return nil
	}
	u := "https://query1.finance.yahoo.com/v1/finance/search?q=" + url.QueryEscape(query) + "&quotesCount=8&newsCount=0"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	resp, err := (&http.Client{Timeout: 6 * time.Second}).Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if err != nil {
		return nil
	}
	return decodeYahooStocks(b, limit)
}

func decodeYahooStocks(b []byte, limit int) []StockItem {
	if limit < 1 {
		return nil
	}
	var wire struct {
		Quotes []struct {
			Symbol, ShortName, LongName, QuoteType, Exchange string
		} `json:"quotes"`
	}
	if json.Unmarshal(b, &wire) != nil {
		return nil
	}
	items := make([]StockItem, 0, limit)
	for _, q := range wire.Quotes {
		code := strings.ToUpper(q.Symbol)
		key := stockInputKey(code)
		var symbol, market string
		if key != code {
			symbol = key
			code, market, _ = strings.Cut(key, ":")
		} else if asciiTicker.MatchString(code) {
			switch strings.ToUpper(q.Exchange) {
			case "NMS", "NGM", "NCM", "NASDAQ":
				market = "NASDAQ"
			case "NYQ", "NYSE":
				market = "NYSE"
			case "ASE", "PCX", "BTS", "AMEX", "NYSEARCA":
				market = "AMEX"
			}
			symbol = code + ":" + market
		}
		if market == "" {
			continue
		}
		if q.QuoteType != "EQUITY" && q.QuoteType != "ETF" {
			continue
		}
		name := q.ShortName
		if name == "" {
			name = q.LongName
		}
		if name == "" {
			name = code
		}
		items = append(items, StockItem{Symbol: symbol, Code: code, Name: name, Market: market})
		if len(items) >= limit {
			break
		}
	}
	return items
}
