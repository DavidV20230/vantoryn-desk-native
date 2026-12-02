package state

import (
	"strings"
	"testing"
)

func TestMergeMarketWatchlist(t *testing.T) {
	got := MergeMarketWatchlist("2330:TPE, .IXIC:INDEXNASDAQ", "那斯達克, 費半, 台指")
	for _, v := range []string{"2330:TPE", ".IXIC:INDEXNASDAQ", "SOX:INDEXNASDAQ", "IX0001:TPE"} {
		if !strings.Contains(got, v) {
			t.Fatalf("missing %s in %s", v, got)
		}
	}
	if strings.Count(got, ".IXIC:INDEXNASDAQ") != 1 {
		t.Fatal(got)
	}
}

func TestMarketMigratesIntoStockTabs(t *testing.T) {
	c := Defaults()
	c.Version = 65
	c.StockSymbols = "2330:TPE"
	c.MarketSymbols = "台指"
	market := c.Widgets["market"]
	market.Visible = true
	c.Widgets["market"] = market
	c.Normalize()
	if strings.Contains(c.StockSymbols, "IX0001:TPE") {
		t.Fatalf("index should not be mixed into stock list: %s", c.StockSymbols)
	}
	if c.StockView != "indices" || !c.Widgets["stocks"].Visible || c.Widgets["market"].Visible {
		t.Fatalf("legacy market did not migrate to index tab: %+v", c)
	}
	for _, id := range PickerOrder(c) {
		if id == "market" {
			t.Fatal("separate market card still shown")
		}
	}
}
