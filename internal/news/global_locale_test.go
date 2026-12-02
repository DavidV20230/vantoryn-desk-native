package news

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGlobalNewsEditionAndCustomQuery(t *testing.T) {
	checks := []struct{ locale, region, query, wantRegion, wantQuery string }{
		{"zh-TW", "", Headlines, "TW", ""},
		{"zh-CN", "", "遊戲", "CN", "游戏"},
		{"en", "", "科技", "US", "technology"},
		{"ja", "", "財經", "JP", "経済 OR 株式市場"},
		{"en", "JP", "科技", "JP", "テクノロジー"},
		{"ja", "US", DefaultQuery, "US", "stock market OR semiconductors OR AI"},
		{"en", "GB", "天気 & Santa Clara OR 株式", "GB", "天気 & Santa Clara OR 株式"},
		{"ja", "TW", "台灣 財經", "TW", "台灣 財經"},
	}
	for _, tc := range checks {
		e, q := RequestFor(tc.query, tc.locale, tc.region)
		if e.Region != tc.wantRegion || q != tc.wantQuery || !strings.HasPrefix(e.CEID, e.Region+":") {
			t.Fatalf("%+v => %+v %q", tc, e, q)
		}
	}
}
func TestGlobalNewsProviderRequestAndSourceTitle(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("hl") != "ja" || q.Get("gl") != "JP" || q.Get("ceid") != "JP:ja" {
			t.Errorf("wrong edition: %v", q)
		}
		if r.URL.Path == "/rss/search" && q.Get("q") != "核融合 OR Fusion" {
			t.Errorf("changed external query: %v", q)
		}
		_, _ = fmt.Fprint(w, `<rss><channel><item><title>原題のまま - Provider</title><link>https://example.com/item</link></item></channel></rss>`)
	}))
	defer srv.Close()
	for _, q := range []string{Headlines, "核融合 OR Fusion"} {
		s := fetchEdition(context.Background(), srv.Client(), srv.URL, q, "en", "JP")
		if s.Err != nil || s.Region != "JP" || len(s.Items) != 1 || s.Items[0].Title != "原題のまま - Provider" {
			t.Fatalf("feed %+v", s)
		}
	}
}
