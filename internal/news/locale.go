package news

import (
	"net/url"
	"strings"
)

const (
	Headlines    = "地區頭條"
	DefaultQuery = "台股 OR 半導體 OR AI"
)

var Presets = []string{Headlines, "科技", "遊戲", "財經"}

type Edition struct{ Region, HL, CEID string }

var editions = map[string]Edition{
	"TW": {"TW", "zh-TW", "TW:zh-Hant"},
	"US": {"US", "en-US", "US:en"},
	"JP": {"JP", "ja", "JP:ja"},
	"CN": {"CN", "zh-CN", "CN:zh-Hans"},
	"GB": {"GB", "en-GB", "GB:en"},
	"CA": {"CA", "en-CA", "CA:en"},
	"AU": {"AU", "en-AU", "AU:en"},
	"FR": {"FR", "fr", "FR:fr"},
	"DE": {"DE", "de", "DE:de"},
	"KR": {"KR", "ko", "KR:ko"},
}

func SupportsRegion(region string) bool {
	_, ok := editions[strings.ToUpper(strings.TrimSpace(region))]
	return ok
}

func ResolveEdition(locale, region string) Edition {
	if v, ok := editions[strings.ToUpper(strings.TrimSpace(region))]; ok {
		return v
	}
	switch locale {
	case "en":
		return editions["US"]
	case "ja":
		return editions["JP"]
	case "zh-CN":
		return editions["CN"]
	default:
		return editions["TW"]
	}
}

var presetKeywords = map[string][4]string{
	"科技":         {"科技", "科技", "technology", "テクノロジー"},
	"遊戲":         {"遊戲", "游戏", "video games", "ゲーム"},
	"財經":         {"財經", "财经", "business OR stock market", "経済 OR 株式市場"},
	DefaultQuery: {DefaultQuery, "股票 OR 半导体 OR 人工智能", "stock market OR semiconductors OR AI", "株式市場 OR 半導体 OR AI"},
}

func RequestFor(query, locale, region string) (Edition, string) {
	query = strings.TrimSpace(query)
	edition := ResolveEdition(locale, region)
	if query == "" || query == Headlines {
		return edition, ""
	}
	if words, ok := presetKeywords[query]; ok {
		switch edition.Region {
		case "TW":
			return edition, words[0]
		case "CN":
			return edition, words[1]
		case "JP":
			return edition, words[3]
		default:
			return edition, words[2]
		}
	}
	return edition, query
}

func feedURL(baseURL, query, locale, region string) (Edition, string) {
	edition, resolved := RequestFor(query, locale, region)
	q := url.Values{"hl": {edition.HL}, "gl": {edition.Region}, "ceid": {edition.CEID}}
	path := "/rss"
	if resolved != "" {
		path += "/search"
		q.Set("q", resolved)
	}
	return edition, strings.TrimSuffix(baseURL, "/") + path + "?" + q.Encode()
}
