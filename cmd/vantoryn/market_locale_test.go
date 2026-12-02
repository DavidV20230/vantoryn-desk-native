package main

import (
	"strings"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

func TestMarketSourceStatusTranslationKeepsSemantics(t *testing.T) {
	prev := uiLanguage()
	defer uiSetLanguage(prev)
	at := time.Date(2026, 11, 20, 10, 30, 1, 0, time.UTC)
	for _, tc := range []struct{ lang, query, asOf, fail, interval string }{
		{"zh-TW", "查詢", "截至", "更新失敗", "逐筆成交"},
		{"zh-CN", "查询", "截至", "更新失败", "逐笔成交"},
		{"en", "Checked", "As of", "Refresh failed", "Individual trades"},
		{"ja", "照会", "現在", "更新に失敗", "約定ごとのデータ"},
	} {
		uiSetLanguage(tc.lang)
		rest := market.Snapshot{Fetched: at, Source: "Kraken USD 現貨"}
		stamp := marketDisplayStamp("BTC:CRYPTO", rest, false)
		if !strings.HasPrefix(stamp, tc.query+" ") || !strings.HasSuffix(stamp, " UTC") {
			t.Errorf("%s: unordered or mislabeled REST timestamp: %q", tc.lang, stamp)
		}
		data := market.Snapshot{Symbol: "BTC:CRYPTO", Times: []int64{at.Unix()}, Interval: "逐筆成交", Source: "Kraken"}
		legend := secondHistoryLegend(data, market.Snapshot{Err: errMarketTest{}, Source: "Kraken"})
		for _, check := range []string{tc.asOf, tc.fail, tc.interval, "UTC"} {
			if !strings.Contains(legend, check) {
				t.Errorf("%s missing %q: %q", tc.lang, check, legend)
			}
		}
	}
}

type errMarketTest struct{}

func (errMarketTest) Error() string { return "offline fixture" }
