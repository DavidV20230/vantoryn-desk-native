package main

import (
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

func TestSecondChartStartsWithSourceHistory(t *testing.T) {
	base := int64(1760000000)
	h := market.Snapshot{Interval: "5 秒彙整", Times: []int64{base, base + 5, base + 115}, Prices: []float64{100, 101, 102}}
	q := market.Snapshot{Updated: time.Unix(base+119, 0), Price: 103}
	points := appendLiveQuote(nil, q)
	s := liveQuoteSnapshot(q, h, points)
	if len(s.Prices) != 120 || s.Times[0] != base || s.Prices[0] != 100 || s.Prices[1] != 0 || s.Prices[119] != 103 {
		t.Fatalf("history or gap lost: %+v", s)
	}
	if len(appendLiveQuote(points, q)) != 1 {
		t.Fatal("repeated close became another trade")
	}
	if len(appendLiveQuote(nil, market.Snapshot{Price: 300, Fetched: time.Now()})) != 0 {
		t.Fatal("retrieval time must not become a trade")
	}
	old := q
	old.Updated = old.Updated.Add(-24 * time.Hour)
	if len(appendLiveQuote(points, old)) != 1 {
		t.Fatal("stale quote overwrote a newer update")
	}
	h.Source = "Alpaca IEX"
	s = liveQuoteSnapshot(q, h, points)
	if s.Times[119] != base+115 {
		t.Fatal("other stock feed must not overwrite IEX trades")
	}
}

func TestFocusCenteredInWindowAndEditorsStayAligned(t *testing.T) {
	for _, size := range [][2]int{{340, 480}, {365, 480}, {760, 600}, {1460, 840}, {341, 481}, {365, 1000}} {
		w, h := size[0], size[1]
		g := focusLayoutFor(w, h)
		d := g.digits
		if 2*d.X+d.W < w-1 || 2*d.X+d.W > w+1 || 2*d.Y+d.H < h-1 || 2*d.Y+d.H > h+1 {
			t.Fatalf("%v digits not centered: %+v", size, d)
		}
		if g.task.Y < 57 || g.task.Y+g.task.H > g.minutes[0].Y || g.minutes[0].Y+g.minutes[0].H > g.timer.Y || g.timer.Y+g.timer.H > g.options[0].Y || g.sound.Y+g.sound.H > g.actions[0].Y {
			t.Fatalf("%v overlapping controls: %+v", size, g)
		}
		for i, r := range g.edits {
			box := g.minutes[i]
			if 2*r.X+r.W != 2*box.X+box.W || r.Y+r.H > box.Y+box.H {
				t.Fatal("numeric edit outside chip", size, i)
			}
		}
	}
}

func TestNewerTradeWinsRegardlessOfResponseOrder(t *testing.T) {
	old := market.Snapshot{Symbol: "2330:TPE", Price: 100, PreviousClose: 98, Updated: time.Unix(100, 0), Source: "Yahoo Chart"}
	fresh := market.Snapshot{Symbol: old.Symbol, Price: 102, Updated: time.Unix(104, 0), Source: "TWSE MIS"}
	for _, q := range []market.Snapshot{preferredQuote(old, fresh), preferredQuote(fresh, old), applyTrade(old, fresh)} {
		if q.Price != 102 || q.Source != "TWSE MIS" {
			t.Fatalf("older headline: %+v", q)
		}
	}
	if q := applyTrade(old, fresh); q.PreviousClose != 98 {
		t.Fatal("daily reference lost")
	}
}
