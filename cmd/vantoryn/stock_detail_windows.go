//go:build windows

package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func (a *Application) drawStocks(p *Canvas, c state.Config) {
	w, h := p.W, p.H
	a.stockPointer.plot = pickerRect{}
	indexMode := c.StockView == "indices"
	syms, selectedSymbol := stockWatchlist(c), stockDisplaySymbol(c)
	tools := stockTools(w)
	button(p, tools.stocks.X, tools.stocks.Y, tools.stocks.W, tools.stocks.H, "股票", !indexMode)
	button(p, tools.indices.X, tools.indices.Y, tools.indices.W, tools.indices.H, "市場指數", indexMode)
	p.rounded(tools.search.X, tools.search.Y, tools.search.W, tools.search.H, 6, cardAlt)
	button(p, tools.add.X, tools.add.Y, tools.add.W, tools.add.H, "＋ 新增", true)
	geo := stockDetailLayout(w, h)
	for _, r := range []pickerRect{geo.left, geo.right} {
		p.rounded(r.X, r.Y, r.W, r.H, 9, card)
	}

	quote := a.getChart(selectedSymbol, c.StockChartRange)
	live := a.getQuote(selectedSymbol)
	trade, historyPrice := displayTrade(live, quote, false)
	title := stockTitle(selectedSymbol)
	if _, ok := market.StockBySymbol(selectedSymbol); !ok && !indexMode && quote.Name != "" {
		title = quote.Name
	}
	g := geo.quotes
	p.text(title, g.title.X, g.title.Y, g.title.W, g.title.H, 20, ink, true, marketLeft)
	p.text(c.StockChartRange+" · "+selectedSymbol, g.symbol.X, g.symbol.Y, g.symbol.W, g.symbol.H, 11, muted, false, marketLeft)
	now := time.Now()
	if trade.SessionStart == 0 {
		trade.SessionStart, trade.SessionEnd = quote.SessionStart, quote.SessionEnd
	}
	status := market.MarketSession(selectedSymbol, now, trade)
	badge := status.Label
	if trade.Err != nil {
		badge = "更新失敗 · 上次資料"
	}
	if !validMarketPrice(trade.Price) && trade.Err == nil && live.Err == nil && quote.Err == nil {
		badge = "等待報價"
	}
	if !validMarketPrice(trade.Price) && (trade.Err != nil || live.Err != nil || quote.Err != nil) {
		badge = "來源暫不可用"
	}
	p.text(badge, g.status.X, g.status.Y, g.status.W, g.status.H, 11, ternaryColor(status.QuoteFresh && trade.Err == nil, good, muted), true, marketRight)
	if !validMarketPrice(trade.Price) {
		p.fitLabel(uiText("尚無報價"), g.price, 16, 10, muted, true, DT_LEFT)
		p.text("等待行情來源 · 可手動更新", g.source.X, g.source.Y, g.source.W, g.source.H, 11, muted, false, marketLeft)
	} else {
		unit := trade.Currency
		if indexMode {
			unit = "點"
		}
		price := formatMarketPrice(trade.Price)
		if unit != "" {
			price += " " + unit
		}
		p.text(price, g.price.X, g.price.Y, g.price.W, g.price.H, ternarySize(geo.left.W < 380, 18, 28), ink, true, marketLeft)
		change, pct, hasChange := displayMarketChange(trade, false, historyPrice, now)
		delta, col := "昨收未提供", muted
		if hasChange {
			delta, col = fmt.Sprintf("%+.2f  (%+.2f%%)", change, pct), marketChangeColor(change)
		}
		if hasChange && geo.left.W < 300 {
			delta = fmt.Sprintf("%+.2f%%", pct)
		}
		p.fitLabel(delta, g.change, 12, 9, col, true, DT_RIGHT)
		src := marketDisplayStamp(selectedSymbol, trade, historyPrice)
		if trade.Source != "" {
			src = uiText(trade.Source) + " · " + src
		}
		p.text(src, g.source.X, g.source.Y, g.source.W, g.source.H, 11, muted, false, marketLeft)
	}
	change, _, hasChange := displayMarketChange(trade, false, historyPrice, now)
	chartX, chartY, chartW, chartH := geo.plot.X, geo.plot.Y, geo.plot.W, geo.plot.H-47
	start, end, hasSession := market.SessionWindow(quote)
	if c.StockChartRange == "1D" && hasSession && chartH > 60 && chartW > 110 {
		a.stockPointer.plot = pickerRect{chartX + 13, chartY + 37, chartW - 82, chartH - 50}
		drawIntraday(p, chartX, chartY, chartW, chartH, quote, start, end, a.stockPointer.x)
	} else if chartH > 60 && chartW > 110 {
		p.rounded(chartX, chartY, chartW, chartH+47, 8, cardAlt)
		details := "區間 開 " + displayOptionalNumber(quote.Open, false) + "  高 " + displayOptionalNumber(quote.High, false) + "  低 " + displayOptionalNumber(quote.Low, false)
		if c.StockChartRange == "1S" {
			details = "最近 120 秒 · 圓點為來源的實際樣本"
		}
		p.text(details, chartX+8, chartY+5, chartW-18, 21, 11, muted, false, marketLeft)
		plotY, plotH := chartY+29, chartH-40
		for i := 0; i <= 4; i++ {
			y := plotY + i*plotH/4
			p.line(chartX+10, y, chartX+chartW-69, y, border, 1)
		}
		baseline := float64(0)
		if c.StockChartRange == "1D" {
			baseline = quote.PreviousClose
		}
		lo, hi, ok := marketPlotBounds(quote.Prices, baseline, .005)
		if !ok {
			msg := "等待圖表資料"
			if quote.Err != nil {
				msg = "走勢來源暫不可用"
			}
			p.text(msg, chartX+8, plotY, chartW-16, plotH, 13, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		} else {
			p.text(formatMarketPrice(hi), chartX+chartW-67, plotY, 65, 18, 10, muted, false, marketRight)
			p.text(formatMarketPrice((hi+lo)/2), chartX+chartW-67, plotY+plotH/2-8, 65, 18, 10, muted, false, marketRight)
			p.text(formatMarketPrice(lo), chartX+chartW-67, plotY+plotH-18, 65, 18, 10, muted, false, marketRight)
			if validMarketPrice(baseline) {
				by := plotY + plotH - 4 - int((baseline-lo)/(hi-lo)*float64(plotH-10))
				p.line(chartX+10, by, chartX+chartW-69, by, muted, 1)
			}
			trendColor := teal
			if hasChange {
				trendColor = marketChangeColor(change)
			}
			drawW := chartW - 80
			if c.StockChartRange != "1S" {
				drawMarketHistoryLine(p, market.SMA(quote.Prices, 5), chartX+10, plotY, drawW, plotH, dRGB(255, 195, 89), lo, hi, 1)
				drawMarketHistoryLine(p, market.SMA(quote.Prices, 10), chartX+10, plotY, drawW, plotH, teal, lo, hi, 1)
			}
			if c.StockChartRange == "1S" {
				drawSecondPrices(p, quote.Prices, chartX+10, plotY, drawW, plotH, trendColor, lo, hi, historySampleGap(quote.Interval))
			} else {
				drawMarketHistoryLine(p, quote.Prices, chartX+10, plotY, drawW, plotH, trendColor, lo, hi, 3)
				chartLatestMarker(p, quote.Prices, chartX+10, plotY, drawW, plotH, trendColor, lo, hi)
			}
			a.inspectTrend(p, "stocks", quote, pickerRect{chartX + 10, plotY, drawW, plotH}, lo, hi)
			volY := chartY + chartH - 2
			volH := 27
			maxVol := 0.0
			for _, v := range quote.Volumes {
				if v > maxVol {
					maxVol = v
				}
			}
			if maxVol > 0 && len(quote.Volumes) > 1 {
				chartVolumeBars(p, quote.Volumes, chartX+10, volY, drawW, volH, maxVol, dRGB(82, 92, 158))
			}
			format := "01/02"
			if c.StockChartRange == "1S" {
				format = "15:04:05"
			} else if c.StockChartRange == "1D" {
				format = "15:04"
			}
			drawMarketTicks(p, selectedSymbol, quote.Times, chartX+10, chartY+chartH+27, drawW, format)
		}
	}

	a.drawStockCompanion(p, c, geo, syms, selectedSymbol, quote, trade, now)
	legend := "價格 · MA5 · MA10"
	if quote.Interval != "" {
		legend = uiText(legend) + " · " + uiText("每") + " " + uiText(quote.Interval)
	}
	if c.StockChartRange == "1D" {
		legend = fmt.Sprintf("開 %s  高 %s  低 %s  昨收 %s", displayOptionalNumber(quote.Open, false), displayOptionalNumber(quote.High, false), displayOptionalNumber(quote.Low, false), displayOptionalNumber(quote.PreviousClose, false))
		if len(quote.Prices) == 0 {
			legend = "等待日內行情"
		}
	}
	if c.StockChartRange == "1S" {
		legend = a.secondLegend(selectedSymbol, quote)
	}
	p.text(legend, geo.legend.X, geo.legend.Y, geo.legend.W, geo.legend.H, 11, muted, false, marketLeft)
	drawMarketFooter(p, geo.controls, c.StockChartRange)
	sourceNote := chartSourceText(selectedSymbol, quote)
	p.text(sourceNote, geo.source.X, geo.source.Y, geo.source.W, geo.source.H, 10, muted, false, marketLeft)
}

func (a *Application) drawStockCompanion(p *Canvas, c state.Config, g stockBodyGeometry, syms []string, selected string, quote, trade market.Snapshot, now time.Time) {
	r := g.summary
	p.rawText(uiPick("行情摘要", "行情摘要", "Quote overview", "相場概要")+" · "+c.StockChartRange, r.X+4, r.Y, r.W-8, 17, 11, ink, true, marketLeft)
	p.rounded(r.X, r.Y+18, r.W, 45, 6, cardAlt)
	refs := []struct {
		label string
		value float64
	}{
		{uiText("開"), quote.Open}, {uiText("高"), quote.High}, {uiText("低"), quote.Low}, {uiPick("昨收", "昨收", "Prev", "前日"), trade.PreviousClose},
	}
	if c.StockChartRange == "1D" {
		for i, v := range []float64{trade.Open, trade.High, trade.Low} {
			if !validMarketPrice(refs[i].value) {
				refs[i].value = v
			}
		}
	}
	cw := (r.W - 9) / 2
	for i, f := range refs {
		x, y := r.X+4+i%2*cw, r.Y+21+i/2*19
		p.fitLabel(f.label, pickerRect{x, y, 25, 17}, 10, 8, muted, false, DT_LEFT)
		p.fitLabel(displayOptionalNumber(f.value, false), pickerRect{x + 26, y, cw - 29, 17}, 11, 8, ink, true, DT_RIGHT)
	}
	limit := g.visibleRows()
	count := stockPages(len(syms), limit)
	a.stockPage = clamp(a.stockPage, 0, count-1)
	w := g.watchTitle
	query := strings.TrimSpace(windowText(a.stockEdit))
	lbl := uiText("自選股")
	if c.StockView == "indices" {
		lbl = uiText("自選指數")
	}
	if query != "" {
		lbl = uiPick("搜尋結果", "搜索结果", "Search results", "検索結果")
	} else {
		lbl += fmt.Sprintf(" · %d", len(syms))
	}
	p.rawText(lbl, w.X+3, w.Y, w.W-7, w.H, 11, muted, true, marketLeft)
	if query != "" {
		matches := a.stockSuggestions(query)
		for i, item := range matches[:min(limit, len(matches))] {
			b := g.row(i)
			p.rounded(b.X, b.Y, b.W, b.H, 6, cardAlt)
			p.text(item.Code+"  "+market.LocalizedStockName(item, uiLanguage()), b.X+6, b.Y, b.W-12, b.H, 11, ink, false, marketLeft)
		}
		if len(matches) == 0 && limit > 0 {
			b := g.row(0)
			l := "沒有相符名稱，可直接輸入代號"
			if c.StockView == "indices" {
				l = "沒有相符指數，請試試加權、道瓊或 SPX"
			} else if a.stockSuggestionsPending(query) {
				l = "搜尋中 / 可直接輸入代碼"
			}
			p.text(l, b.X+6, b.Y, b.W-12, b.H, 11, muted, false, marketLeft)
		}
		return
	}
	for i := 0; i < limit; i++ {
		n := a.stockPage*limit + i
		if n >= len(syms) {
			break
		}
		sym := syms[n]
		b := g.row(i)
		sel := sym == selected
		p.rounded(b.X, b.Y, b.W, b.H, 6, ternaryColor(sel, purpleLow, cardAlt))
		q := a.getQuote(sym)
		detail, col := "等待報價", muted
		if validMarketPrice(q.Price) {
			detail = formatMarketPrice(q.Price)
			if d, per, ok := displayMarketChange(q, false, false, now); ok {
				detail += fmt.Sprintf("  %+.2f%%", per)
				col = marketChangeColor(d)
			}
			if q.Err != nil {
				detail, col = "上次 "+detail, muted
			}
		} else if q.Err != nil {
			detail = "來源暫不可用"
		}
		if g.split && b.W < 204 {
			p.text(stockTitle(sym), b.X+6, b.Y, b.W-12, 15, 11, ink, sel, marketLeft)
			p.text(detail, b.X+6, b.Y+14, b.W-12, 15, 10, col, false, marketLeft)
		} else {
			sw := b.W * 52 / 100
			p.text(stockTitle(sym), b.X+6, b.Y, sw-10, b.H, 11, ink, sel, marketLeft)
			p.text(detail, b.X+sw, b.Y, b.W-sw-6, b.H, 10, col, false, marketRight)
		}
	}
	button(p, g.prev.X, g.prev.Y, g.prev.W, g.prev.H, "‹", false)
	p.text(fmt.Sprintf("%d / %d", a.stockPage+1, count), g.page.X, g.page.Y, g.page.W, g.page.H, 11, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	button(p, g.next.X, g.next.Y, g.next.W, g.next.H, "›", false)
	button(p, g.remove.X, g.remove.Y, g.remove.W, g.remove.H, "－ 移除目前選取", false)
}

func (a *Application) clickStockPanel(hwnd uintptr, w, h, x, y int, c state.Config) {
	if c.Widgets["stocks"].Compact {
		return
	}
	g := stockDetailLayout(w, h)
	if stockTools(w).add.contains(x, y) {
		a.addStockFromSearch()
		return
	}
	syms, selected := stockWatchlist(c), stockDisplaySymbol(c)
	query := strings.TrimSpace(windowText(a.stockEdit))
	limit := max(1, g.visibleRows())
	count := stockPages(len(syms), limit)
	page := clamp(a.stockPage, 0, count-1)
	if i := g.rowAt(x, y); i >= 0 {
		if query != "" {
			matches := a.stockSuggestions(query)
			if i < len(matches) {
				a.selectStock(matches[i])
			}
		} else if n := page*limit + i; n < len(syms) {
			sym := syms[n]
			a.update(func(c *state.Config) { setStockWatchlist(c, syms, sym) })
			a.fetchQuote(sym)
			a.fetchChart(sym, c.StockChartRange)
		}
		return
	}
	if query == "" {
		switch {
		case g.prev.contains(x, y), g.next.contains(x, y):
			d := 1
			if g.prev.contains(x, y) {
				d = -1
			}
			a.stockPage = (page + count + d) % count
			a.fetchVisibleStocks(c)
			invalidate(hwnd)
			return
		case g.remove.contains(x, y):
			out := make([]string, 0, len(syms))
			for _, s := range syms {
				if s != selected {
					out = append(out, s)
				}
			}
			if len(out) == 0 {
				message(hwnd, "自選股", "至少保留一項，請先新增另一個項目。")
				return
			}
			a.stockPage = 0
			a.update(func(c *state.Config) { setStockWatchlist(c, out, out[0]) })
			a.fetchVisibleStocks(a.store.Snapshot())
			a.fetchChart(out[0], c.StockChartRange)
			return
		}
	}
	if g.controls.refresh.contains(x, y) {
		a.fetchQuote(selected)
		a.fetchChart(selected, c.StockChartRange)
		return
	}
	if rangeID, ok := g.controls.selectRange(x, y, c.StockChartRange); ok {
		a.update(func(c *state.Config) { c.StockChartRange = rangeID })
		a.fetchChart(selected, rangeID)
	}
}
