package main

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

func TestStockHeadingFitsDetailCanvas(t *testing.T) {
	for _, client := range [][2]int{{638, 516}, {660, 516}, {710, 530}, {920, 700}, {1200, 720}} {
		x, w, h := 243, client[0]-258, client[1]
		g := stockHeadingLayout(x, w, h)
		r := []pickerRect{g.title, g.symbol, g.status, g.price, g.change, g.source}
		for i, a := range r {
			if a.X < x || a.X+a.W > x+w || a.Y < 71 || a.Y+a.H > g.chartY {
				t.Fatalf("detail %v, bounds %d %+v", client, i, a)
			}
			for j, b := range r {
				if i >= j {
					continue
				}
				// Price and percent meet in adjacent rows/cells, not overlapping.
				if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
					t.Fatalf("detail %v, text regions %d %d overlap %+v, %+v", client, i, j, a, b)
				}
			}
		}
		if g.chartH < 75 || g.chartY+g.chartH+47 >= h-102 {
			t.Fatalf("detail %v, chart collides with footer %+v", client, g)
		}
	}
}

func TestDisplayMarketChangeUsesProviderSpecificReference(t *testing.T) {
	now := time.Date(2026, 11, 25, 10, 22, 34, 0, time.UTC)
	q := market.Snapshot{Price: 120, Open: 100, PreviousClose: 115, Source: "Kraken USD 現貨", Fetched: now}
	if diff, pct, ok := displayMarketChange(q, true, false, now); !ok || diff != 20 || pct != 20 {
		t.Fatalf("crypto reference isn't today open %f %f %v", diff, pct, ok)
	}
	if _, _, ok := displayMarketChange(q, true, true, now); ok {
		t.Fatal("OHLC range open used as today's open")
	}
	if _, _, ok := displayMarketChange(q, true, false, now.Add(24*time.Hour)); ok {
		t.Fatal("previous UTC day's open reported as today's")
	}
	if diff, _, ok := displayMarketChange(q, false, false, now); !ok || diff != 5 {
		t.Fatal("stock did not use actual previous close")
	}
	if got := marketDisplayStamp("BTC:CRYPTO", q, false); got != "查詢 11/25 10:22:34 UTC" {
		t.Fatalf("REST incorrectly timestamped: %s", got)
	}
	q.Updated = now
	if got := marketDisplayStamp("2330:TPE", q, false); !strings.HasSuffix(got, "18:22:34 台灣") {
		t.Fatalf("Taipei timestamp: %s", got)
	}
}

func TestMarketPixelSamplingRetainsPeakAndGaps(t *testing.T) {
	values := []float64{10, 4, 20, 10, 10, math.NaN(), 10, math.Inf(1), 11, 12}
	var got []int
	marketPixelSamples(values, 2, func(i int) { got = append(got, i) })
	wanted := []int{0, 1, 2, 4, -1, 6, -1, 8, 9}
	if len(got) != len(wanted) {
		t.Fatalf("event stream %v", got)
	}
	for i, v := range got {
		if v != wanted[i] {
			t.Fatalf("event stream %v", got)
		}
	}
	if _, _, ok := marketPlotBounds(values[5:6], 100, .005); ok {
		t.Fatal("a reference is not a data series")
	}
	if lo, hi, ok := marketPlotBounds(values, 30, .005); !ok || lo >= 4 || hi <= 30 {
		t.Fatalf("bad bounds: %f %f %v", lo, hi, ok)
	}
}

func TestRangeControlsShowAllRangesAtTypicalDetailSize(t *testing.T) {
	for _, q := range []struct {
		crypto bool
		w, h   int
	}{
		{false, 660, 516}, {true, 422, 562}, {true, 400, 562},
	} {
		g := marketFooter(q.crypto, q.w, q.h)
		if g.cycle || len(g.ranges) != len(market.RangeOrder) {
			t.Fatalf("normal detail size lost a range: %+v %+v", q, g)
		}
		for _, r := range g.ranges {
			if r.W < 35 {
				t.Fatalf("range hit target too narrow: %+v", r)
			}
		}
	}
}

func TestCryptoStreamRolloverDoesNotRefreshAnOldDailyReference(t *testing.T) {
	d := time.Date(2026, 11, 25, 23, 59, 59, 0, time.UTC)
	base := market.Snapshot{Symbol: "BTC:CRYPTO", Source: "Kraken USD 現貨", Fetched: d, Open: 100, Price: 120}
	trade := market.Snapshot{Symbol: "BTC:CRYPTO", Source: "Kraken", Updated: d.Add(2 * time.Second), Fetched: d.Add(2 * time.Second), Price: 123}
	mixed := applyTrade(base, trade)
	if mixed.Price != 123 || mixed.Open != 0 {
		t.Fatalf("rollover result %+v", mixed)
	}
	if _, _, ok := displayMarketChange(mixed, true, false, trade.Updated); ok {
		t.Fatal("yesterday's open used with fresh stream trade")
	}
}
