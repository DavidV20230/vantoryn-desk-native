package market

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

//go:embed stock_catalog.json
var catalogData []byte

type StockItem struct{ Symbol, Code, Name, Market, Category string }

var catalogOnce sync.Once
var catalog []StockItem
var catalogBySymbol map[string]StockItem
var catalogNameKeys [][]string

func loadCatalog() {
	var wrapper struct {
		Items []StockItem `json:"items"`
	}
	if json.Unmarshal(catalogData, &wrapper) == nil {
		catalog = append(wrapper.Items, StockItem{Symbol: "7203:TSE", Code: "7203", Name: "豐田汽車", Market: "TSE", Category: "汽車"})
		catalogBySymbol = make(map[string]StockItem, len(catalog))
		catalogNameKeys = make([][]string, len(catalog))
		for n, item := range catalog {
			catalogNameKeys[n] = namesOf(multilingualStocks[item.Symbol], item.Name)
			key := strings.ToUpper(item.Symbol)
			if _, exists := catalogBySymbol[key]; !exists {
				catalogBySymbol[key] = item
			}
		}
	}
}

// StockBySymbol avoids a fuzzy scan when redrawing a known watchlist row.
func StockBySymbol(symbol string) (StockItem, bool) {
	catalogOnce.Do(loadCatalog)
	item, ok := catalogBySymbol[strings.ToUpper(strings.TrimSpace(symbol))]
	return item, ok
}

func CatalogCount() int { catalogOnce.Do(loadCatalog); return len(catalog) }
func FindStocks(query string, limit int) []StockItem {
	catalogOnce.Do(loadCatalog)
	input := stockInputKey(query)
	key := marketNameKey(input)
	if key == "" || limit <= 0 {
		return nil
	}
	var groups [5][]StockItem
	for i, item := range catalog {
		rank := stockSearchRank(input, key, item, catalogNameKeys[i])
		if rank < len(groups) && len(groups[rank]) < limit {
			groups[rank] = append(groups[rank], item)
		}
	}
	var result []StockItem
	for _, g := range groups {
		result = append(result, g[:min(len(g), limit-len(result))]...)
		if len(result) >= limit {
			break
		}
	}
	return result
}

var asciiTicker = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9.\-]{0,14}$`)
var tokyoCode = regexp.MustCompile("^[0-9]{3}[0-9A-Z]$")
var twCode = regexp.MustCompile(`^[0-9]{4,6}[A-Za-z]?$`)

func ResolveSymbol(input string) (StockItem, error) {
	q := stockInputKey(input)
	if q == "" {
		return StockItem{}, fmt.Errorf("請輸入股票名稱或代碼")
	}
	if m := FindStocks(q, 1); len(m) > 0 {
		return m[0], nil
	}
	if strings.Contains(q, ":") && YahooTicker(q) != "" {
		return StockItem{Symbol: strings.ToUpper(q), Code: strings.Split(q, ":")[0], Name: q}, nil
	}
	if twCode.MatchString(q) {
		return StockItem{Symbol: q + ":TPE", Code: q, Name: q}, nil
	}
	if asciiTicker.MatchString(q) {
		return StockItem{Symbol: strings.ToUpper(q) + ":NASDAQ", Code: strings.ToUpper(q), Name: strings.ToUpper(q)}, nil
	}
	return StockItem{}, fmt.Errorf("找不到「%s」，請輸入代碼", strings.TrimSpace(input))
}
