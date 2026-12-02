package main

import (
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

func TestCryptoDeltaLayoutKeepsPriceLegible(t *testing.T) {
	for _, sample := range []struct {
		width, height int
		compact       bool
	}{{276, 32, true}, {302, 32, true}, {364, 38, false}, {640, 38, false}} {
		r := cryptoDeltaLayout(15, 75, sample.width, sample.height, sample.compact)
		if r.X-15 < 128 || r.X+r.W != 15+sample.width || r.H != sample.height || r.Y != 75 {
			t.Fatalf("price and strip collide: %+v %+v", sample, r)
		}
	}
}

func TestCryptoMissingCandleResetsAverage(t *testing.T) {
	got := cryptoObservedSMA([]float64{10, 11, 0, 20, 22, 24}, 2)
	for i, want := range []float64{0, 10.5, 0, 0, 21, 23} {
		if got[i] != want {
			t.Fatalf("%d: %v", i, got)
		}
	}
}

func TestCryptoSocketPreservesOutOfOrderSnapshotAndNewestSameSecond(t *testing.T) {
	start := time.Unix(1795050000, 0)
	q := func(ms, price int) market.Snapshot {
		return market.Snapshot{Symbol: "BTC:CRYPTO", Source: "Kraken", Updated: start.Add(time.Duration(ms) * time.Millisecond), Price: float64(price)}
	}
	points := appendCryptoTrade(nil, q(1100, 101))
	points = appendCryptoTrade(points, q(400, 99))
	points = appendCryptoTrade(points, q(300, 98))
	points = appendCryptoTrade(points, q(1200, 102))
	h := q(1300, 103)
	h.Interval = "逐筆成交"
	h.Times = []int64{start.Unix() + 1}
	h.Prices = []float64{103}
	got := liveQuoteSnapshot(q(1300, 103), h, points)
	if len(points) != 2 || len(got.Prices) != 120 || got.Prices[117] != 0 || got.Prices[118] != 99 || got.Prices[119] != 103 {
		t.Fatalf("source prints or missing second lost: %+v %+v", points, got)
	}
}
