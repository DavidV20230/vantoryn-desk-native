package market

import "strings"

type marketNameSet struct {
	tw, cn, en, ja, aliases string
}

func (m marketNameSet) name(locale, otherwise string) string {
	var name string
	switch locale {
	case "zh-TW":
		name = m.tw
	case "zh-CN":
		name = m.cn
	case "en":
		name = m.en
	case "ja":
		name = m.ja
	}
	if name == "" {
		return otherwise
	}
	return name
}

var multilingualStocks = map[string]marketNameSet{
	"7203:TSE":     {"豐田汽車", "丰田汽车", "Toyota Motor", "トヨタ自動車", "|Toyota|豐田|丰田|トヨタ"},
	"2330:TPE":     {"台積電", "台积电", "TSMC", "TSMC（台湾積体電路製造）", "|Taiwan Semiconductor Manufacturing Company|Taiwan Semiconductor|臺灣積體電路製造|台湾积体电路制造|台湾セミコンダクター"},
	"2308:TPE":     {"台達電", "台达电", "Delta Electronics", "デルタ電子", "|Delta|臺達電|台達電子|台达电子"},
	"2317:TPE":     {"鴻海", "鸿海", "Hon Hai / Foxconn", "鴻海（フォックスコン）", "|Hon Hai Precision Industry|Foxconn|フォックスコン|富士康"},
	"2454:TPE":     {"聯發科", "联发科", "MediaTek", "メディアテック", ""},
	"2303:TPE":     {"聯電", "联电", "UMC", "UMC（聯華電子）", "|United Microelectronics|聯華電子|联华电子"},
	"2356:TPE":     {"英業達", "英业达", "Inventec", "インベンテック", ""},
	"2352:TPE":     {"佳世達", "佳世达", "Qisda", "キスダ", ""},
	"2409:TPE":     {"友達", "友达", "AUO", "AUO（友達光電）", "|AU Optronics|友達光電|友达光电"},
	"2002:TPE":     {"中鋼", "中钢", "China Steel", "中国鋼鉄", "|China Steel Corporation"},
	"2451:TPE":     {"創見", "创见", "Transcend", "トランセンド", ""},
	"2337:TPE":     {"旺宏", "旺宏", "Macronix", "マクロニクス", ""},
	"2603:TPE":     {"長榮", "长荣", "Evergreen Marine", "エバーグリーン・マリン", "|Evergreen|長榮海運|长荣海运"},
	"2609:TPE":     {"陽明", "阳明", "Yang Ming Marine", "ヤンミン・マリン", "|Yang Ming|陽明海運|阳明海运"},
	"2881:TPE":     {"富邦金", "富邦金", "Fubon Financial", "富邦フィナンシャル", ""},
	"2882:TPE":     {"國泰金", "国泰金", "Cathay Financial", "キャセイ・フィナンシャル", ""},
	"2891:TPE":     {"中信金", "中信金", "CTBC Financial", "CTBCフィナンシャル", ""},
	"0050:TPE":     {"元大台灣50", "元大台湾50", "Yuanta Taiwan 50 ETF", "元大台湾50 ETF", "|台灣50|台湾50|Taiwan 50|臺灣50"},
	"0052:TPE":     {"富邦科技", "富邦科技", "Fubon Taiwan Technology ETF", "富邦台湾テクノロジー ETF", "|富邦台灣科技|富邦台湾科技"},
	"0055:TPE":     {"元大MSCI金融", "元大MSCI金融", "Yuanta Taiwan Financials ETF", "元大台湾金融 ETF", ""},
	"00646:TPE":    {"元大S&P500", "元大S&P500", "Yuanta S&P 500 ETF", "元大S&P 500 ETF", "|元大標普500|元大标普500"},
	"00924:TPE":    {"復華S&P500成長", "复华S&P500成长", "Fuh Hwa S&P 500 Growth ETF", "復華S&P 500グロース ETF", "|復華標普500成長|复华标普500成长"},
	"009812:TPE":   {"野村日本東證", "野村日本东证", "Nomura Japan TOPIX ETF", "野村日本TOPIX ETF", "|野村東證|野村东证"},
	"NVDA:NASDAQ":  {"輝達 NVIDIA", "英伟达 NVIDIA", "NVIDIA", "エヌビディア", "|輝達|辉达|英偉達|英伟达"},
	"AAPL:NASDAQ":  {"蘋果 Apple", "苹果 Apple", "Apple", "アップル", "|蘋果|苹果"},
	"MSFT:NASDAQ":  {"微軟 Microsoft", "微软 Microsoft", "Microsoft", "マイクロソフト", "|微軟|微软"},
	"TSLA:NASDAQ":  {"特斯拉 Tesla", "特斯拉 Tesla", "Tesla", "テスラ", "|特斯拉"},
	"AMD:NASDAQ":   {"超微 AMD", "超威 AMD", "AMD", "AMD（アドバンスト・マイクロ・デバイセズ）", "|超微|超威|Advanced Micro Devices"},
	"AMZN:NASDAQ":  {"亞馬遜 Amazon", "亚马逊 Amazon", "Amazon", "アマゾン", "|亞馬遜|亚马逊"},
	"GOOGL:NASDAQ": {"Alphabet Google", "Alphabet 谷歌", "Alphabet / Google", "アルファベット（グーグル）", "|Google|谷歌|グーグル|Alphabet"},
	"META:NASDAQ":  {"Meta Platforms", "Meta Platforms", "Meta Platforms", "メタ・プラットフォームズ", "|Facebook|臉書|脸书|フェイスブック"},
}

var multilingualIndices = map[string]marketNameSet{
	"^N225:INDEXJP":     {"日經225指數", "日经225指数", "Nikkei 225", "日経平均株価", "|Nikkei|日經平均|日经平均|日経平均|日経225"},
	"IX0001:TPE":        {"臺灣加權指數", "台湾加权指数", "Taiwan Weighted Index (TAIEX)", "台湾加権指数（TAIEX）", "|加權|加权|台湾株価加権指数|TWII|TAIEX"},
	".IXIC:INDEXNASDAQ": {"那斯達克綜合指數", "纳斯达克综合指数", "Nasdaq Composite", "ナスダック総合指数", "|Nasdaq composite index|ナスダック|納指|纳指"},
	"SOX:INDEXNASDAQ":   {"費城半導體指數", "费城半导体指数", "Philadelphia Semiconductor Index", "フィラデルフィア半導体株指数", "|フィラデルフィア半導体指数|PHLX Semiconductor"},
	".INX:INDEXSP":      {"標普 500 指數", "标普 500 指数", "S&P 500", "S&P 500指数", "|标普|標普|SP500"},
	".DJI:INDEXDJX":     {"道瓊工業平均指數", "道琼斯工业平均指数", "Dow Jones Industrial Average", "ダウ工業株30種平均", "|道琼|道瓊|ダウ平均|NYダウ|Dow"},
	"^NDX:INDEXNASDAQ":  {"那斯達克 100 指數", "纳斯达克 100 指数", "Nasdaq 100", "ナスダック100指数", ""},
	"^RUT:INDEXUS":      {"羅素 2000 指數", "罗素 2000 指数", "Russell 2000", "ラッセル2000指数", ""},
	"^VIX:INDEXUS":      {"芝加哥波動率指數", "芝加哥波动率指数", "Cboe Volatility Index", "VIX指数（恐怖指数）", "|恐怖指数"},
}
var multilingualCrypto = map[string]marketNameSet{
	"BTC":  {"比特幣", "比特币", "Bitcoin", "ビットコイン", "|比特|XBT"},
	"ETH":  {"以太幣", "以太币", "Ethereum", "イーサリアム", "|以太坊|イーサ"},
	"SOL":  {"索拉納", "索拉纳", "Solana", "ソラナ", ""},
	"XRP":  {"瑞波幣", "瑞波币", "XRP", "エックスアールピー", "|Ripple|リップル"},
	"DOGE": {"狗狗幣", "狗狗币", "Dogecoin", "ドージコイン", "|XDG"},
	"ADA":  {"艾達幣", "艾达币", "Cardano", "カルダノ", "|エイダ"},
	"DOT":  {"波卡", "波卡", "Polkadot", "ポルカドット", ""},
	"LINK": {"Chainlink", "Chainlink", "Chainlink", "チェーンリンク", ""},
	"AVAX": {"雪崩幣", "雪崩币", "Avalanche", "アバランチ", "|雪崩"},
	"LTC":  {"萊特幣", "莱特币", "Litecoin", "ライトコイン", ""},
	"BCH":  {"比特幣現金", "比特币现金", "Bitcoin Cash", "ビットコインキャッシュ", ""},
	"XLM":  {"恆星幣", "恒星币", "Stellar", "ステラルーメン", "|Stellar Lumens|恒星币"},
}

func LocalizedStockName(item StockItem, locale string) string {
	if set, ok := multilingualStocks[item.Symbol]; ok {
		return set.name(locale, item.Name)
	}
	if set, ok := multilingualIndices[item.Symbol]; ok {
		return set.name(locale, item.Name)
	}
	return item.Name
}

func LocalizedCryptoName(item CryptoItem, locale string) string {
	return multilingualCrypto[item.Code].name(locale, item.Name)
}

func widthFold(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '！' && r <= '～':
			return r - 0xfee0
		case r == '　':
			return ' '
		}
		return r
	}, s)
}

// Fold customary regional variants for matching only; do not modify a company's name.
var marketSimplifiedKey = strings.NewReplacer("臺", "台", "灣", "湾", "積", "积", "體", "体", "電", "电", "達", "达", "鴻", "鸿", "華", "华", "聯", "联", "發", "发", "業", "业", "鋼", "钢", "創", "创", "長", "长", "榮", "荣", "陽", "阳", "國", "国", "復", "复", "東", "东", "蘋", "苹", "軟", "软", "亞", "亚", "遜", "逊", "輝", "辉", "偉", "伟", "臉", "脸", "錢", "钱", "點", "点", "權", "权", "數", "数", "綜", "综", "納", "纳", "費", "费", "導", "导", "標", "标", "瓊", "琼", "羅", "罗", "動", "动", "幣", "币", "現", "现", "萊", "莱", "恆", "恒", "塊", "块", "產", "产", "經", "经", "濟", "济", "證", "证", "資", "资", "訊", "讯", "運", "运", "輸", "输", "銀", "银", "寶", "宝", "龍", "龙", "開", "开", "貿", "贸", "際", "际", "線", "线", "纖", "纤", "實", "实", "務", "务", "萬", "万", "廣", "广", "網", "网", "環", "环", "豐", "丰", "興", "兴", "強", "强", "醫", "医", "藥", "药", "贏", "赢", "與", "与", "陸", "陆", "機", "机", "車", "车", "飛", "飞", "顯", "显", "顧", "顾")

var marketNameMarks = strings.NewReplacer(" ", "", "·", "", "・", "", "(", "", ")", "")

func marketNameKey(s string) string {
	s = marketSimplifiedKey.Replace(strings.ToUpper(widthFold(strings.TrimSpace(s))))
	return marketNameMarks.Replace(s)
}

func namesOf(set marketNameSet, extra ...string) []string {
	names := append(extra, set.tw, set.cn, set.en, set.ja)
	names = append(names, strings.Split(set.aliases, "|")...)
	out := make([]string, 0, len(names))
	for _, name := range names {
		if key := marketNameKey(name); key != "" {
			out = append(out, key)
		}
	}
	return out
}
func rankMarketKeys(query string, keys []string) int {
	best := 3
	for _, k := range keys {
		switch {
		case k == query:
			return 0
		case strings.HasPrefix(k, query):
			best = min(best, 1)
		case strings.Contains(k, query):
			best = min(best, 2)
		}
	}
	return best
}

func cryptoSearchKey(s string) string {
	s = strings.TrimPrefix(marketNameKey(s), "$")
	for _, suffix := range []string{":CRYPTO", "/USD", "-USD", "_USD"} {
		s = strings.TrimSuffix(s, suffix)
	}
	// Only fold exact exchange aliases, not the prefix of another token.
	if s == "XBT" || s == "XDG" {
		return displayCryptoCode(s)
	}
	if strings.HasSuffix(s, "USD") && len(s) > 3 {
		ticker := displayCryptoCode(strings.TrimSuffix(s, "USD"))
		if _, ok := multilingualCrypto[ticker]; ok {
			return ticker
		}
	}
	return s
}

func stockInputKey(s string) string {
	s = strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(widthFold(s))), "$")
	if code, ok := strings.CutSuffix(s, ".T"); ok && tokyoCode.MatchString(code) {
		return code + ":TSE"
	}
	// Yahoo-style Taiwan code and user-supplied exchange prefixes are common
	// paste formats. Resolve them to the existing stored instrument key.
	for _, suffix := range []struct{ input, stored string }{{".TWO", ":TWO"}, {".TW", ":TPE"}} {
		if code, ok := strings.CutSuffix(s, suffix.input); ok && twCode.MatchString(code) {
			return code + suffix.stored
		}
	}
	if market, code, ok := strings.Cut(s, ":"); ok {
		switch market {
		case "TPE", "TWSE":
			s = code + ":TPE"
		case "TWO", "TPEX":
			s = code + ":TWO"
		case "TSE", "JPX":
			if tokyoCode.MatchString(code) {
				s = code + ":TSE"
			}
		case "NYSE", "NASDAQ", "AMEX":
			s = code + ":" + market
		}
	}
	return s
}

// StockSearchRank keeps exact code/symbol matches ahead of company-name
// matches, and localized exact aliases ahead of loose provider suggestions.
func StockSearchRank(query string, item StockItem) int {
	return stockSearchRank(stockInputKey(query), marketNameKey(stockInputKey(query)), item, namesOf(multilingualStocks[item.Symbol], item.Name))
}

func stockSearchRank(input, nameKey string, item StockItem, names []string) int {
	switch {
	case input == strings.ToUpper(item.Symbol) || input == strings.ToUpper(item.Code):
		return 0
	}
	rank := rankMarketKeys(nameKey, names)
	if rank == 0 {
		return 1
	}
	if strings.HasPrefix(strings.ToUpper(item.Code), input) {
		return 2
	}
	return rank + 2
}
