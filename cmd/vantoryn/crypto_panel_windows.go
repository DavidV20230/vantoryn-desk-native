//go:build windows

package main

import (
	"strings"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// The full-sized panel retains the original wheel-free positions and controls.
func (a *Application) clickCryptoLegacyDetail(hwnd uintptr, w, h, x, y int, c state.Config) {
	if y >= 78 && y < 112 && x >= w-98 {
		a.addCryptoFromSearch()
		return
	}
	if query := strings.TrimSpace(windowText(a.cryptoEdit)); query != "" {
		if y >= 116 && y < 206 {
			matches := market.FindCrypto(query, 3)
			idx := (y - 116) / 30
			if idx < len(matches) {
				a.selectCrypto(matches[idx])
			}
		}
		return
	}
	syms := splitSymbols(c.CryptoSymbols)
	pages := max(1, (len(syms)+1)/2)
	if a.cryptoPage >= pages {
		a.cryptoPage = pages - 1
	}
	if x >= 18 && x <= w-18 && y >= 119 && y < 119+2*37 {
		idx := a.cryptoPage*2 + (y-119)/37
		if idx < len(syms) {
			sym := syms[idx]
			a.update(func(c *state.Config) { c.SelectedCryptoSymbol = sym })
			a.fetchQuote(sym)
			a.fetchChart(sym, c.CryptoChartRange)
		}
		return
	}
	if y >= 195 && y < 221 {
		if x < 60 {
			a.cryptoPage = (a.cryptoPage + pages - 1) % pages
			a.fetchVisibleCrypto(c)
			invalidate(hwnd)
		}
		if x >= 125 && x < 170 {
			a.cryptoPage = (a.cryptoPage + 1) % pages
			a.fetchVisibleCrypto(c)
			invalidate(hwnd)
		}
		if x >= w-112 {
			out := []string{}
			for _, sym := range syms {
				if sym != c.SelectedCryptoSymbol {
					out = append(out, sym)
				}
			}
			if len(out) > 0 {
				a.cryptoPage = 0
				a.update(func(c *state.Config) { c.CryptoSymbols = strings.Join(out, ", "); c.SelectedCryptoSymbol = out[0] })
				a.fetchQuote(out[0])
				a.fetchChart(out[0], c.CryptoChartRange)
			}
		}
		return
	}
	a.clickMarketFooter(true, w, h, x, y, c.SelectedCryptoSymbol, c.CryptoChartRange)
}

func (a *Application) clickCryptoPanel(hwnd uintptr, g cryptoPanelGeometry, x, y int, c state.Config) {
	if g.add.contains(x, y) {
		a.addCryptoFromSearch()
		return
	}
	if query := strings.TrimSpace(windowText(a.cryptoEdit)); query != "" {
		matches := market.FindCrypto(query, len(g.suggestions))
		for i, r := range g.suggestions {
			if !r.contains(x, y) {
				continue
			}
			if i < len(matches) {
				a.selectCrypto(matches[i])
			}
			return
		}
	}
	syms := splitSymbols(c.CryptoSymbols)
	pages := max(1, (len(syms)+1)/2)
	page := clamp(a.cryptoPage, 0, pages-1)
	for i, r := range g.rows {
		if !r.contains(x, y) {
			continue
		}
		if n := page*2 + i; n < len(syms) {
			sym := syms[n]
			a.update(func(c *state.Config) { c.SelectedCryptoSymbol = sym })
			a.fetchQuote(sym)
			a.fetchChart(sym, c.CryptoChartRange)
		}
		return
	}
	switch {
	case g.prev.contains(x, y), g.next.contains(x, y):
		step := 1
		if g.prev.contains(x, y) {
			step = -1
		}
		a.cryptoPage = (page + pages + step) % pages
		a.fetchVisibleCrypto(c)
		invalidate(hwnd)
	case g.remove.contains(x, y):
		var out []string
		for _, sym := range syms {
			if sym != c.SelectedCryptoSymbol {
				out = append(out, sym)
			}
		}
		if len(out) > 0 {
			a.cryptoPage = 0
			a.update(func(c *state.Config) { c.CryptoSymbols = strings.Join(out, ", "); c.SelectedCryptoSymbol = out[0] })
			a.fetchQuote(out[0])
			a.fetchChart(out[0], c.CryptoChartRange)
		}
	case g.controls.refresh.contains(x, y):
		a.fetchQuote(c.SelectedCryptoSymbol)
		a.fetchChart(c.SelectedCryptoSymbol, c.CryptoChartRange)
	default:
		if next, ok := g.controls.selectRange(x, y, c.CryptoChartRange); ok {
			a.update(func(c *state.Config) { c.CryptoChartRange = next })
			a.fetchChart(c.SelectedCryptoSymbol, next)
		}
	}
}
