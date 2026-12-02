package weather

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// InitialQuery chooses a starter city only if the installed app already
// has an offline place for that region. It never uses network geolocation.
func InitialQuery(region string) string {
	for _, p := range quickPlaces {
		if p.countryCode == region {
			return p.names[2]
		}
	}
	return ""
}

func GeoLanguage(locale string) string {
	switch locale {
	case "ja":
		return "ja"
	case "en":
		return "en"
	case "zh-CN":
		return "zh"
	default:
		// Return traditional place names where the provider has them.
		return "zh-tw"
	}
}

type multilingualPlace struct {
	names                 [4]string // zh-TW, zh-CN, en, ja
	countryCode, timezone string
	geo                   location
	aliases               []string
}

var quickPlaces = []multilingualPlace{
	{[4]string{"台北", "台北", "Taipei", "台北"}, "TW", "Asia/Taipei", location{25.0330, 121.5654}, []string{"臺北", "Taipei City"}},
	{[4]string{"新北", "新北", "New Taipei", "新北"}, "TW", "Asia/Taipei", location{25.0139, 121.4653}, nil},
	{[4]string{"台中", "台中", "Taichung", "台中"}, "TW", "Asia/Taipei", location{24.1477, 120.6736}, []string{"臺中"}},
	{[4]string{"台南", "台南", "Tainan", "台南"}, "TW", "Asia/Taipei", location{22.9999, 120.2269}, []string{"臺南"}},
	{[4]string{"高雄", "高雄", "Kaohsiung", "高雄"}, "TW", "Asia/Taipei", location{22.6273, 120.3014}, nil},
	{[4]string{"東京", "东京", "Tokyo", "東京"}, "JP", "Asia/Tokyo", location{35.6762, 139.6503}, []string{"東京都", "Tokio"}},
	{[4]string{"大阪", "大阪", "Osaka", "大阪"}, "JP", "Asia/Tokyo", location{34.6937, 135.5023}, []string{"大阪府", "Ōsaka"}},
	{[4]string{"京都", "京都", "Kyoto", "京都"}, "JP", "Asia/Tokyo", location{35.0116, 135.7681}, []string{"京都府"}},
	{[4]string{"札幌", "札幌", "Sapporo", "札幌"}, "JP", "Asia/Tokyo", location{43.0618, 141.3545}, []string{"北海道"}},
	{[4]string{"福岡", "福冈", "Fukuoka", "福岡"}, "JP", "Asia/Tokyo", location{33.5902, 130.4017}, nil},
	{[4]string{"紐約", "纽约", "New York", "ニューヨーク"}, "US", "America/New_York", location{40.7128, -74.0060}, []string{"NYC", "NY", "New York City"}},
	{[4]string{"洛杉磯", "洛杉矶", "Los Angeles", "ロサンゼルス"}, "US", "America/Los_Angeles", location{34.0522, -118.2437}, []string{"LA", "California", "CA"}},
	{[4]string{"舊金山", "旧金山", "San Francisco", "サンフランシスコ"}, "US", "America/Los_Angeles", location{37.7749, -122.4194}, []string{"三藩市", "California", "CA"}},
	{[4]string{"西雅圖", "西雅图", "Seattle", "シアトル"}, "US", "America/Los_Angeles", location{47.6062, -122.3321}, []string{"Washington", "WA"}},
	{[4]string{"芝加哥", "芝加哥", "Chicago", "シカゴ"}, "US", "America/Chicago", location{41.8781, -87.6298}, []string{"Illinois", "IL"}},
	{[4]string{"倫敦", "伦敦", "London", "ロンドン"}, "GB", "Europe/London", location{51.5074, -0.1278}, []string{"UK", "United Kingdom"}},
	{[4]string{"巴黎", "巴黎", "Paris", "パリ"}, "FR", "Europe/Paris", location{48.8566, 2.3522}, []string{"France"}},
	{[4]string{"雪梨", "悉尼", "Sydney", "シドニー"}, "AU", "Australia/Sydney", location{-33.8688, 151.2093}, []string{"Australia", "悉尼"}},
	{[4]string{"首爾", "首尔", "Seoul", "ソウル"}, "KR", "Asia/Seoul", location{37.5665, 126.9780}, []string{"South Korea", "韓國", "韩国"}},
	{[4]string{"新加坡", "新加坡", "Singapore", "シンガポール"}, "SG", "Asia/Singapore", location{1.3521, 103.8198}, nil},
	{[4]string{"香港", "香港", "Hong Kong", "香港"}, "HK", "Asia/Hong_Kong", location{22.3193, 114.1694}, nil},
	{[4]string{"北京", "北京", "Beijing", "北京"}, "CN", "Asia/Shanghai", location{39.9042, 116.4074}, nil},
	{[4]string{"上海", "上海", "Shanghai", "上海"}, "CN", "Asia/Shanghai", location{31.2304, 121.4737}, nil},
}

var localizedCountries = map[string][4]string{
	"TW": {"台灣", "台湾", "Taiwan", "台湾"}, "JP": {"日本", "日本", "Japan", "日本"},
	"US": {"美國", "美国", "United States", "アメリカ"}, "GB": {"英國", "英国", "United Kingdom", "イギリス"},
	"FR": {"法國", "法国", "France", "フランス"}, "AU": {"澳洲", "澳大利亚", "Australia", "オーストラリア"},
	"KR": {"韓國", "韩国", "South Korea", "韓国"}, "SG": {"新加坡", "新加坡", "Singapore", "シンガポール"},
	"HK": {"香港", "香港", "Hong Kong", "香港"}, "CN": {"中國", "中国", "China", "中国"},
}

func localeIndex(locale string) int {
	switch locale {
	case "zh-CN":
		return 1
	case "en":
		return 2
	case "ja":
		return 3
	default:
		return 0
	}
}

func normalizedPlace(v string) string {
	return strings.ToLower(strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '；' {
			return ';'
		}
		if r == '，' {
			return ','
		}
		if r >= '０' && r <= '９' {
			return r - '０' + '0'
		}
		if r == '−' || r == '－' {
			return '-'
		}
		if r == '．' {
			return '.'
		}
		return r
	}, v)))
}

func placeMatches(p multilingualPlace, query string, exact bool) bool {
	q, qualifier, _ := strings.Cut(normalizedPlace(query), ",")
	q, qualifier = strings.TrimSpace(q), strings.TrimSpace(qualifier)
	if q == "" {
		return false
	}
	if qualifier != "" {
		found := strings.EqualFold(qualifier, p.countryCode) || weatherCountryFilter(qualifier) == p.countryCode
		for _, label := range localizedCountries[p.countryCode] {
			found = found || normalizedPlace(label) == qualifier
		}
		for _, alias := range p.aliases {
			found = found || normalizedPlace(alias) == qualifier
		}
		if !found {
			return false
		}
	}
	for _, n := range p.names {
		k := normalizedPlace(n)
		if k == q || !exact && strings.HasPrefix(k, q) {
			return true
		}
	}
	for _, n := range p.aliases {
		k := normalizedPlace(n)
		if k == q || !exact && strings.HasPrefix(k, q) {
			// State/country qualifiers by themselves must not silently select a city.
			if exact && (k == "ca" || k == "us" || k == "wa" || k == "il" || k == "uk" || k == "california" || k == "washington" || k == "illinois" || k == "united kingdom" || k == "france" || k == "australia" || k == "south korea" || k == "韓國" || k == "韩国" || k == "北海道") {
				continue
			}
			return true
		}
	}
	return false
}

func placeRegionMatches(p multilingualPlace, query string) bool {
	q := normalizedPlace(query)
	if len([]rune(q)) < 2 {
		return false
	}
	for _, label := range localizedCountries[p.countryCode] {
		if normalizedPlace(label) == q {
			return true
		}
	}
	return false
}

func (p multilingualPlace) place(locale string) Place {
	index := localeIndex(locale)
	return Place{Name: p.names[index], Label: p.names[index] + " · " + localizedCountries[p.countryCode][index], Latitude: p.geo.lat, Longitude: p.geo.lon, Timezone: p.timezone, CountryCode: p.countryCode}
}

// DisplayName translates recognized, stable places without changing the
// coordinates saved in the user profile. Otherwise it retains provider text.
func DisplayName(query, locale string) string {
	for _, p := range quickPlaces {
		if placeMatches(p, query, true) {
			return p.names[localeIndex(locale)]
		}
	}
	return query
}

func resolveCoordinates(query string) (place Place, attempted bool, err error) {
	q := normalizedPlace(query)
	latRaw, lonRaw, ok := strings.Cut(q, ";")
	if ok {
		latRaw, lonRaw = strings.ReplaceAll(latRaw, ",", "."), strings.ReplaceAll(lonRaw, ",", ".")
	} else {
		latRaw, lonRaw, ok = strings.Cut(q, ",")
	}
	if !ok {
		return Place{}, false, nil
	}
	looksNumeric := func(v string) bool {
		v = strings.TrimSpace(v)
		if v == "" {
			return false
		}
		for _, r := range v {
			return unicode.IsDigit(r) || r == '+' || r == '-' || r == '.'
		}
		return false
	}
	if !looksNumeric(latRaw) || !looksNumeric(lonRaw) {
		return Place{}, false, nil
	}
	lat, e1 := strconv.ParseFloat(strings.TrimSpace(latRaw), 64)
	lon, e2 := strconv.ParseFloat(strings.TrimSpace(lonRaw), 64)
	if e1 != nil || e2 != nil || !validCoordinates(lat, lon) {
		return Place{}, true, errors.New("座標無效：緯度需為 −90 至 90，經度需為 −180 至 180")
	}
	return Place{Name: strings.TrimSpace(query), Label: strings.TrimSpace(query), Latitude: lat, Longitude: lon}, true, nil
}

func validCoordinates(lat, lon float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lon) && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}
