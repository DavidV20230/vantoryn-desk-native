package market

import "strings"

// The market suffix identifies an index; its ticker is never submitted as a stock order or trade-tape symbol.
var indexCatalog = []struct {
	symbol, code, name, aliases string
}{
	{"IX0001:TPE", "TAIEX", "臺灣加權指數", "台股 大盤 發行量加權股價指數 TWII IX0001"},
	{".IXIC:INDEXNASDAQ", "IXIC", "那斯達克綜合指數", "NASDAQ 納斯達克 那指"},
	{"SOX:INDEXNASDAQ", "SOX", "費城半導體指數", "費半 Philadelphia Semiconductor"},
	{".INX:INDEXSP", "SPX", "標普 500 指數", "S&P 500 SP500 GSPC 標準普爾 史坦普"},
	{".DJI:INDEXDJX", "DJI", "道瓊工業平均指數", "Dow Jones DJIA 道指 道瓊斯"},
	{"^NDX:INDEXNASDAQ", "NDX", "那斯達克 100 指數", "NASDAQ100 NASDAQ 100 納斯達克100"},
	{"^RUT:INDEXUS", "RUT", "羅素 2000 指數", "Russell 2000 羅素兩千"},
	{"^VIX:INDEXUS", "VIX", "芝加哥波動率指數", "恐慌指數 CBOE volatility"},
	{"^N225:INDEXJP", "N225", "日經225指數", "日經 日经 日経 Nikkei Nikkei Stock Average"},
}

func indexKey(s string) string {
	return strings.TrimPrefix(marketNameKey(s), "^")
}
func FindIndices(query string, limit int) []StockItem {
	q := indexKey(query)
	if q == "" || limit <= 0 {
		return nil
	}
	var exact, matches []StockItem
	for _, entry := range indexCatalog {
		item := StockItem{Symbol: entry.symbol, Code: entry.code, Name: entry.name, Category: "指數"}
		rank := rankMarketKeys(q, namesOf(multilingualIndices[entry.symbol], entry.name))
		if q == indexKey(entry.symbol) || q == indexKey(entry.code) || q == indexKey(YahooTicker(entry.symbol)) || rank == 0 {
			exact = append(exact, item)
		} else if rank < 3 || strings.Contains(indexKey(entry.code+" "+entry.name+" "+entry.aliases), q) {
			matches = append(matches, item)
		}
	}
	out := append(exact, matches...)
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
