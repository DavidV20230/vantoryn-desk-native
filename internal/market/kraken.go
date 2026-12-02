package market

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Kraken's public USD spot pairs provide current trades without an API key.
// The REST ticker has no exchange timestamp, so Fetched is the query time and
// Updated intentionally remains zero.
type CryptoItem struct{ Symbol, Code, Name, Pair string }

var cryptoNames = map[string]string{
	"BTC": "Bitcoin", "ETH": "Ethereum", "SOL": "Solana", "XRP": "XRP",
	"DOGE": "Dogecoin", "ADA": "Cardano", "DOT": "Polkadot", "LINK": "Chainlink",
	"AVAX": "Avalanche", "LTC": "Litecoin", "BCH": "Bitcoin Cash", "XLM": "Stellar",
}

var cryptoMu sync.RWMutex
var cryptoCatalog []CryptoItem
var cryptoCatalogAt time.Time
var cryptoRequesting bool
var cryptoCode = regexp.MustCompile(`^[A-Z0-9]{2,15}$`)

func krakenCode(code string) string {
	switch strings.ToUpper(code) {
	case "BTC":
		return "XBT"
	case "DOGE":
		return "XDG"
	default:
		return strings.ToUpper(code)
	}
}

func displayCryptoCode(code string) string {
	switch strings.ToUpper(code) {
	case "XBT":
		return "BTC"
	case "XDG":
		return "DOGE"
	default:
		return strings.ToUpper(code)
	}
}

func KrakenPair(symbol string) (string, error) {
	parts := strings.Split(strings.ToUpper(strings.TrimSpace(symbol)), ":")
	if len(parts) != 2 || parts[1] != "CRYPTO" || !cryptoCode.MatchString(parts[0]) {
		return "", errors.New("無效的加密貨幣代碼")
	}
	return krakenCode(parts[0]) + "USD", nil
}

func krakenGet(ctx context.Context, endpoint string, maxBytes int64) ([]byte, error) {
	return getMarketJSON(ctx, krakenClient, "https://api.kraken.com/0/public/"+endpoint, "Kraken", "VantorynDesk/Preview17", maxBytes)
}

func FetchKraken(ctx context.Context, symbol string) Snapshot {
	s := Snapshot{Symbol: symbol, Source: "Kraken USD 現貨", Currency: "USD", Fetched: time.Now()}
	pair, err := KrakenPair(symbol)
	if err != nil {
		s.Err = err
		return s
	}
	b, err := krakenGet(ctx, "Ticker?pair="+url.QueryEscape(pair), 512<<10)
	if err != nil {
		s.Err = err
		return s
	}
	return DecodeKraken(symbol, b)
}

func DecodeKraken(symbol string, b []byte) Snapshot {
	s := Snapshot{Symbol: symbol, Source: "Kraken USD 現貨", Currency: "USD", Fetched: time.Now()}
	var wire struct {
		Error  []string `json:"error"`
		Result map[string]struct {
			Ask    []string `json:"a"`
			Bid    []string `json:"b"`
			Close  []string `json:"c"`
			High   []string `json:"h"`
			Low    []string `json:"l"`
			Volume []string `json:"v"`
			Open   string   `json:"o"`
		} `json:"result"`
	}
	if err := json.Unmarshal(b, &wire); err != nil {
		s.Err = err
		return s
	}
	if len(wire.Error) > 0 {
		s.Err = errors.New(strings.Join(wire.Error, "; "))
		return s
	}
	if len(wire.Result) == 0 {
		s.Err = errors.New("交易所沒有此 USD 現貨交易對")
		return s
	}
	if len(wire.Result) != 1 {
		s.Err = errors.New("Kraken 傳回多個現貨交易對")
		return s
	}
	parse := func(v string) float64 { f, _ := strconv.ParseFloat(v, 64); return positive(f) }
	first := func(v []string) float64 {
		if len(v) == 0 {
			return 0
		}
		return parse(v[0])
	}
	last := func(v []string) float64 {
		if len(v) == 0 {
			return 0
		}
		return parse(v[len(v)-1])
	}
	for _, tick := range wire.Result {
		s.Price, s.Bid, s.Ask = first(tick.Close), first(tick.Bid), first(tick.Ask)
		// Kraken ticker o is today’s opening price (UTC), not the last 24h open or the previous session close.
		s.Open = parse(tick.Open)
		s.High, s.Low, s.Volume = last(tick.High), last(tick.Low), last(tick.Volume)
		break
	}
	if s.Price <= 0 {
		s.Err = errors.New("交易所尚無有效成交價")
	}
	return s
}

// RefreshCryptoCatalog replaces the cached USD spot pair list. The UI keeps the
// previous list if a refresh fails, so search remains usable offline.
func RefreshCryptoCatalog(ctx context.Context) error {
	cryptoMu.Lock()
	if cryptoRequesting || (len(cryptoCatalog) > 0 && time.Since(cryptoCatalogAt) < 6*time.Hour) {
		cryptoMu.Unlock()
		return nil
	}
	cryptoRequesting = true
	cryptoMu.Unlock()
	defer func() { cryptoMu.Lock(); cryptoRequesting = false; cryptoMu.Unlock() }()
	b, err := krakenGet(ctx, "AssetPairs", 8<<20)
	if err != nil {
		return err
	}
	items, err := DecodeCryptoCatalog(b)
	if err != nil {
		return err
	}
	cryptoMu.Lock()
	cryptoCatalog, cryptoCatalogAt = items, time.Now()
	cryptoMu.Unlock()
	return nil
}

func DecodeCryptoCatalog(b []byte) ([]CryptoItem, error) {
	var raw struct {
		Error  []string                              `json:"error"`
		Result map[string]map[string]json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	if len(raw.Error) > 0 {
		return nil, errors.New(strings.Join(raw.Error, "; "))
	}
	unique := make(map[string]CryptoItem)
	for _, pair := range raw.Result {
		var ws, status string
		_ = json.Unmarshal(pair["wsname"], &ws)
		_ = json.Unmarshal(pair["status"], &status)
		parts := strings.Split(ws, "/")
		if len(parts) != 2 || parts[1] != "USD" || status != "online" {
			continue
		}
		code := displayCryptoCode(parts[0])
		if !cryptoCode.MatchString(code) {
			continue
		}
		name := cryptoNames[code]
		if name == "" {
			name = code
		}
		unique[code] = CryptoItem{Symbol: code + ":CRYPTO", Code: code, Name: name, Pair: ws}
	}
	if len(unique) == 0 {
		return nil, errors.New("交易所沒有返回 USD 現貨代碼")
	}
	items := make([]CryptoItem, 0, len(unique))
	for _, item := range unique {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Code < items[j].Code })
	return items, nil
}

func FindCrypto(query string, limit int) []CryptoItem {
	query = cryptoSearchKey(query)
	if query == "" || limit <= 0 {
		return nil
	}
	cryptoMu.RLock()
	items := append([]CryptoItem(nil), cryptoCatalog...)
	cryptoMu.RUnlock()
	if len(items) == 0 {
		for _, code := range []string{"BTC", "ETH", "SOL", "XRP", "DOGE", "ADA", "LTC"} {
			items = append(items, CryptoItem{Symbol: code + ":CRYPTO", Code: code, Name: cryptoNames[code], Pair: krakenCode(code) + "/USD"})
		}
	}
	exact, prefix, other := []CryptoItem{}, []CryptoItem{}, []CryptoItem{}
	for _, item := range items {
		switch rankMarketKeys(query, namesOf(multilingualCrypto[item.Code], item.Code, item.Name)) {
		case 0:
			exact = append(exact, item)
		case 1:
			prefix = append(prefix, item)
		case 2:
			other = append(other, item)
		}
	}
	result := append(append(exact, prefix...), other...)
	if len(result) > limit {
		result = result[:limit]
	}
	return result
}
