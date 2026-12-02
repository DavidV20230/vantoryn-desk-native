//go:build windows

package main

import (
	"context"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
)

// The UI thread owns subscription changes. Only the selected visible crypto pair
// holds a socket; REST history keeps gaps recoverable after a reconnect.
func (a *Application) selectCryptoStream(symbol string) {
	if a.streamSymbol == symbol {
		return
	}
	if a.streamCancel != nil {
		a.streamCancel()
		a.streamCancel = nil
	}
	a.streamSymbol = symbol
	a.quoteMu.Lock()
	a.secondCharts.invalidate(a.streamTrade.Symbol)
	a.streamTrade = market.Snapshot{}
	a.quoteMu.Unlock()
	if symbol == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.streamCancel = cancel
	go func() {
		delay := 3 * time.Second
		var lastPaint time.Time
		for ctx.Err() == nil {
			market.StreamKrakenTrades(ctx, symbol, func(at time.Time, price float64) {
				a.quoteMu.Lock()
				if ctx.Err() != nil {
					a.quoteMu.Unlock()
					return
				}
				q := market.Snapshot{Symbol: symbol, Price: price, Updated: at, Fetched: time.Now(), Source: "Kraken", Currency: "USD"}
				latest := !a.streamTrade.Updated.After(at)
				if latest {
					a.streamTrade = q
				}
				a.liveTrace[symbol] = appendCryptoTrade(a.liveTrace[symbol], q)
				a.secondCharts.invalidate(symbol)
				a.quoteMu.Unlock()
				if latest && q.Fetched.Sub(lastPaint) >= 400*time.Millisecond {
					lastPaint = q.Fetched
					a.requestMarketRedraw(symbol)
				}
				delay = 3 * time.Second
			})
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			delay = min(30*time.Second, delay*2)
		}
	}()
}

func (a *Application) currentQuoteLocked(symbol string) market.Snapshot {
	q := a.quote[symbol]
	history := a.stockCharts[chartKey(symbol, "1S")]
	if history.HasEquityTape() || history.Interval == "5 秒彙整" || history.Interval == "逐筆成交" {
		q = applyTrade(q, history)
	}
	if t := a.streamTrade; t.Symbol == symbol {
		q = applyTrade(q, t)
	}
	return q
}
