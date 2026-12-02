//go:build windows

package main

import (
	"context"
	"sort"
	"strings"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func (a *Application) stockQueryChanged() {
	query := strings.TrimSpace(windowText(a.stockEdit))
	a.stockSearchMu.Lock()
	if a.stockSearchCancel != nil {
		a.stockSearchCancel()
	}
	a.stockSearchSeq++
	seq := a.stockSearchSeq
	a.stockSearchQuery, a.stockRemote = query, nil
	ctx, cancel := context.WithCancel(context.Background())
	a.stockSearchCancel = cancel
	a.stockSearchMu.Unlock()
	hwnd := a.handles["stocks"]
	if query != "" && hwnd != 0 && a.scrollOffsets != nil {
		w, h := getClient(hwnd)
		paintW, docH := stockBodySize(w, h, widgetScrollbarGutter)
		g := stockDetailLayout(paintW, docH)
		if !g.split && g.list.Y >= h {
			a.scrollOffsets["stocks"] = clampScroll(g.watchTitle.Y-stockScrollTop, docH, h)
		}
	}
	invalidate(hwnd)
	if len(query) < 2 || a.store.Snapshot().StockView == "indices" {
		return
	}
	go func() {
		select {
		case <-time.After(280 * time.Millisecond):
		case <-ctx.Done():
			return
		}
		results := market.SearchYahooStocks(ctx, query, 6)
		if results == nil {
			results = []market.StockItem{}
		}
		a.stockSearchMu.Lock()
		if seq == a.stockSearchSeq {
			a.stockRemote = results
		}
		a.stockSearchMu.Unlock()
		a.requestMarketRedraw("")
	}()
}

func (a *Application) stockSuggestionsPending(query string) bool {
	a.stockSearchMu.Lock()
	defer a.stockSearchMu.Unlock()
	return len(query) >= 2 && strings.EqualFold(query, a.stockSearchQuery) && a.stockRemote == nil
}

func (a *Application) stockSuggestions(query string) []market.StockItem {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	if a.store.Snapshot().StockView == "indices" {
		return market.FindIndices(query, 5)
	}
	items := market.FindStocks(query, 8)
	a.stockSearchMu.Lock()
	remote := append([]market.StockItem(nil), a.stockRemote...)
	remoteQuery := a.stockSearchQuery
	a.stockSearchMu.Unlock()
	if strings.EqualFold(query, remoteQuery) {
		seen := map[string]bool{}
		for _, item := range items {
			seen[item.Symbol] = true
		}
		for _, item := range remote {
			if !seen[item.Symbol] {
				items = append(items, item)
				seen[item.Symbol] = true
			}
		}
	}
	score := func(item market.StockItem) int { return market.StockSearchRank(query, item) }
	sort.SliceStable(items, func(i, j int) bool { return score(items[i]) < score(items[j]) })
	if len(items) > 5 {
		items = items[:5]
	}
	return items
}

func (a *Application) addStockFromSearch() {
	query := strings.TrimSpace(windowText(a.stockEdit))
	if query == "" {
		return
	}
	var item market.StockItem
	if candidates := a.stockSuggestions(query); len(candidates) > 0 {
		item = candidates[0]
	} else {
		if a.store.Snapshot().StockView == "indices" {
			message(a.handles["stocks"], "指數搜尋", "找不到相符的指數，請試試其他名稱或代號。")
			return
		}
		var err error
		item, err = market.ResolveSymbol(query)
		if err != nil {
			message(a.handles["stocks"], "股票搜尋", err.Error())
			return
		}
	}
	a.selectStock(item)
}

func (a *Application) selectStock(item market.StockItem) {
	if item.Symbol == "" {
		return
	}
	c := a.store.Snapshot()
	syms := stockWatchlist(c)
	exists := false
	for _, sym := range syms {
		if strings.EqualFold(sym, item.Symbol) {
			exists = true
			break
		}
	}
	if !exists && len(syms) >= 60 {
		message(a.handles["stocks"], "股票清單", "最多儲存 60 檔，請先移除不需要的項目。")
		return
	}
	a.update(func(c *state.Config) {
		if !exists {
			syms = append(syms, item.Symbol)
		}
		setStockWatchlist(c, syms, item.Symbol)
	})
	width, height := getClient(a.handles["stocks"])
	paintW, docH := stockBodySize(width, height, widgetScrollbarGutter)
	visible := max(1, stockDetailLayout(paintW, docH).visibleRows())
	list := stockWatchlist(a.store.Snapshot())
	for i, s := range list {
		if strings.EqualFold(s, item.Symbol) {
			a.stockPage = i / visible
			break
		}
	}
	a.fetchQuote(item.Symbol)
	a.fetchChart(item.Symbol, c.StockChartRange)
	pSetWindowText.Call(a.stockEdit, uintptr(unsafe.Pointer(str(""))))
	if a.scrollOffsets != nil {
		a.scrollOffsets["stocks"] = 0
	}
}

func stockWatchlist(c state.Config) []string {
	if c.StockView == "indices" {
		return splitSymbols(c.IndexSymbols)
	}
	return splitSymbols(c.StockSymbols)
}
func setStockWatchlist(c *state.Config, symbols []string, selected string) {
	if c.StockView == "indices" {
		c.IndexSymbols = strings.Join(symbols, ", ")
		c.SelectedIndexSymbol = selected
	} else {
		c.StockSymbols = strings.Join(symbols, ", ")
		c.SelectedStockSymbol = selected
	}
}

func (a *Application) addCryptoFromSearch() {
	query := strings.TrimSpace(windowText(a.cryptoEdit))
	if query == "" {
		return
	}
	items := market.FindCrypto(query, 5)
	if len(items) == 0 {
		message(a.handles["crypto"], "加密貨幣搜尋", "找不到 Kraken USD 現貨交易對；請等候代碼目錄載入，或改用其他代碼。")
		return
	}
	a.selectCrypto(items[0])
}

func (a *Application) selectCrypto(item market.CryptoItem) {
	if item.Symbol == "" {
		return
	}
	c := a.store.Snapshot()
	syms := splitSymbols(c.CryptoSymbols)
	exists := false
	for _, sym := range syms {
		if sym == item.Symbol {
			exists = true
			break
		}
	}
	if !exists && len(syms) >= 30 {
		message(a.handles["crypto"], "加密貨幣清單", "最多儲存 30 個交易對。")
		return
	}
	index := len(syms)
	for i, sym := range syms {
		if sym == item.Symbol {
			index = i
			break
		}
	}
	a.cryptoPage = index / 2
	a.update(func(c *state.Config) {
		if !exists {
			syms = append(syms, item.Symbol)
			c.CryptoSymbols = strings.Join(syms, ", ")
		}
		c.SelectedCryptoSymbol = item.Symbol
	})
	a.fetchQuote(item.Symbol)
	a.fetchChart(item.Symbol, c.CryptoChartRange)
	pSetWindowText.Call(a.cryptoEdit, uintptr(unsafe.Pointer(str(""))))
}
