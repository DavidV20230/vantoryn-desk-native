package main

import (
	"errors"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

func TestSecondChartCacheInvalidatesOnlyUpdatedSymbol(t *testing.T) {
	var c secondChartCache
	n := 0
	fn := func() market.Snapshot { n++; return market.Snapshot{Price: float64(n)} }
	if c.get("2330:TPE", fn).Price != 1 || c.get("BTC:CRYPTO", fn).Price != 2 {
		t.Fatal("first read")
	}
	c.invalidate("ETH:CRYPTO")
	if c.get("BTC:CRYPTO", fn).Price != 2 || c.get("2330:TPE", fn).Price != 1 {
		t.Fatal("unrelated update invalidated cached series")
	}
	c.invalidate("BTC:CRYPTO")
	if c.get("BTC:CRYPTO", fn).Price != 3 || c.get("2330:TPE", fn).Price != 1 {
		t.Fatal("new tick not reflected or other panel recomputed")
	}
	if c.get("0050:TPE", fn).Price != 4 || c.get("2330:TPE", fn).Price != 5 {
		t.Fatal("switching symbols reuses stale chart")
	}
}

func TestCompactMarketRegions(t *testing.T) {
	for _, size := range [][2]int{{252, 186}, {308, 218}, {332, 218}, {450, 300}} {
		for _, delta := range []bool{false, true} {
			w, h := size[0], size[1]
			g := compactMarketLayout(w, h, delta)
			bounds := []pickerRect{g.title, g.status, g.price, g.detail}
			if delta {
				bounds = append(bounds, g.change)
			}
			for i, a := range bounds {
				if a.W <= 0 || a.H <= 0 || a.X < 0 || a.X+a.W > w || a.Y < 50 || a.Y+a.H > h-40 {
					t.Fatalf("size=%v bounds=%+v", size, a)
				}
				for _, b := range bounds[:i] {
					if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
						t.Fatalf("size=%v overlap %+v %+v", size, a, b)
					}
				}
			}
			if g.plotTop < g.price.Y+g.price.H || g.plotBottom-g.plotTop < 13 || g.plotBottom >= g.detail.Y {
				t.Fatalf("chart Y bounds: %+v", g)
			}
		}
	}
}

func TestCompactMarketHonorsDataQuality(t *testing.T) {
	now := time.Date(2026, 11, 26, 8, 0, 0, 0, time.UTC)
	sym := "BTC:CRYPTO"
	q := market.Snapshot{Price: 100, Fetched: now}
	if got := compactMarketStatus(sym, q, false, now); got != "USD 現貨" {
		t.Fatal(got)
	}
	q.Updated = now.Add(-2 * time.Minute)
	if got := compactMarketStatus(sym, q, false, now); got != "待更新" {
		t.Fatal(got)
	}
	q.Err = errors.New("test provider down")
	if got := compactMarketStatus(sym, q, false, now); got != "上次報價" {
		t.Fatal(got)
	}
	if got := compactMarketStatus(sym, q, true, now); got != "走勢樣本" {
		t.Fatal(got)
	}
	q.Price = 0
	if got := compactMarketStatus(sym, q, false, now); got != "來源暫不可用" {
		t.Fatal(got)
	}
}

var benchmarkChartResult market.Snapshot

func BenchmarkSecondChartRepaint(b *testing.B) {
	const symbol = "BTC:CRYPTO"
	now := time.Now().Unix()
	q := market.Snapshot{Symbol: symbol, Price: 100}
	h := market.Snapshot{Symbol: symbol, Times: make([]int64, 120), Prices: make([]float64, 120)}
	for i := range h.Times {
		h.Times[i] = now - 119 + int64(i)
		h.Prices[i] = 100 + float64(i)/100
	}
	build := func() market.Snapshot { return liveQuoteSnapshot(q, h, nil) }
	b.Run("rebuild", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			benchmarkChartResult = build()
		}
	})
	b.Run("memo", func(b *testing.B) {
		var c secondChartCache
		for i := 0; i < b.N; i++ {
			if i%20 == 0 {
				c.invalidate(symbol)
			}
			benchmarkChartResult = c.get(symbol, build)
		}
	})
}
