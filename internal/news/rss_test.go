package news

import "testing"

func TestParse(t *testing.T) {
	b := []byte(`<rss><channel><item><title>台股 &amp; ETF</title><link>https://example.org/a</link><pubDate>Thu, 12 Nov 2026 12:00:00 +0800</pubDate></item><item><title>bad</title><link>javascript:alert(1)</link></item></channel></rss>`)
	r, e := Parse(b)
	if e != nil || len(r) != 1 || r[0].Title != "台股 & ETF" {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestParseInvalid(t *testing.T) {
	if _, e := Parse([]byte("bad")); e == nil {
		t.Fatal("expected error")
	}
}
