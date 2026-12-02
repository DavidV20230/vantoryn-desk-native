package market

import (
	"strings"
	"time"
	_ "time/tzdata"
)

type Session struct {
	Label, Detail string
	Open          bool
	QuoteFresh    bool
}

// SessionWindow returns the exchange-local interval for the date actually plotted.
// Yahoo can publish the next session in metadata while still serving yesterday's bars.
func SessionWindow(q Snapshot) (start, end time.Time, ok bool) {
	if len(q.Times) == 0 {
		return
	}
	zone := q.ExchangeZone
	jp := IsTokyoInstrument(q.Symbol)
	if jp {
		zone = "Asia/Tokyo"
	}
	tw := strings.HasSuffix(q.Symbol, ":TPE") || strings.HasSuffix(q.Symbol, ":TWO")
	if zone == "" {
		if tw {
			zone = "Asia/Taipei"
		} else {
			zone = "America/New_York"
		}
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return
	}
	last := time.Unix(q.Times[len(q.Times)-1], 0).In(loc)
	if !jp && q.SessionStart > 0 && q.SessionEnd > q.SessionStart && q.SessionEnd-q.SessionStart <= 86400 {
		op := time.Unix(q.SessionStart, 0).In(loc)
		if op.Year() == last.Year() && op.YearDay() == last.YearDay() {
			return op, time.Unix(q.SessionEnd, 0).In(loc), true
		}
	}
	y, m, d := last.Date()
	if jp {
		return time.Date(y, m, d, 9, 0, 0, 0, loc), time.Date(y, m, d, 15, 30, 0, 0, loc), true
	}
	if tw {
		return time.Date(y, m, d, 9, 0, 0, 0, loc), time.Date(y, m, d, 13, 30, 0, 0, loc), true
	}
	if zone != "America/New_York" {
		return
	}
	return time.Date(y, m, d, 9, 30, 0, 0, loc), time.Date(y, m, d, 16, 0, 0, 0, loc), true
}

func MarketSession(symbol string, now time.Time, q Snapshot) Session {
	if strings.HasSuffix(strings.ToUpper(symbol), ":CRYPTO") {
		observed := q.Updated
		if observed.IsZero() {
			observed = q.Fetched
		}
		age := now.Sub(observed)
		fresh := q.Price > 0 && q.Err == nil && !observed.IsZero() && age >= -time.Second && age < 20*time.Second
		if fresh {
			return Session{"24 小時交易", "Kraken 現貨 · 5 秒輪詢", true, true}
		}
		return Session{"24 小時交易 · 報價未更新", "交易所報價暫不可用", true, false}
	}
	zone, start, end := "Asia/Taipei", 9*60, 13*60+30
	label := "台股"
	if !strings.HasSuffix(strings.ToUpper(symbol), ":TPE") && !strings.HasSuffix(strings.ToUpper(symbol), ":TWO") {
		zone, start, end, label = "America/New_York", 9*60+30, 16*60, "美股"
	}
	if IsTokyoInstrument(symbol) {
		zone, start, end, label = "Asia/Tokyo", 9*60, 15*60+30, "日股"
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return Session{"交易時間未知", "無法載入市場時區", false, false}
	}
	local := now.In(loc)
	minute := local.Hour()*60 + local.Minute()
	if label != "日股" && q.SessionStart > 0 && q.SessionEnd > q.SessionStart {
		op, cl := time.Unix(q.SessionStart, 0).In(loc), time.Unix(q.SessionEnd, 0).In(loc)
		if op.Year() == local.Year() && op.YearDay() == local.YearDay() && cl.YearDay() == op.YearDay() {
			start, end = op.Hour()*60+op.Minute(), cl.Hour()*60+cl.Minute()
		}
	}
	day := local.Weekday()
	if day == time.Saturday || day == time.Sunday {
		return Session{label + "週末休市", zone, false, false}
	}
	if label == "美股" && q.HasEquityTape() && q.Price > 0 && q.Err == nil && now.Sub(q.Updated) >= 0 && now.Sub(q.Updated) < 5*time.Minute {
		traded := q.Updated.In(loc)
		tradeMinute := traded.Hour()*60 + traded.Minute()
		sameDay := traded.YearDay() == local.YearDay() && traded.Year() == local.Year()
		if sameDay && minute >= 4*60 && minute < start && tradeMinute >= 4*60 && tradeMinute < start {
			return Session{"美股盤前交易", q.Source + " · 延長時段成交", true, true}
		}
		if sameDay && minute >= end && minute < 20*60 && tradeMinute >= end && tradeMinute < 20*60 {
			return Session{"美股盤後交易", q.Source + " · 延長時段成交", true, true}
		}
	}
	if minute < start {
		return Session{label + "尚未開盤", zone, false, false}
	}
	if label == "日股" && minute >= 11*60+30 && minute < 12*60+30 {
		return Session{"日股午休時段", zone, false, false}
	}
	if minute >= end {
		return Session{label + "收盤已結束", zone, false, false}
	}
	// Timetable alone cannot prove a holiday or exceptional closure. A recently
	// timestamped exchange trade is the only basis for an active-trading badge.
	maxAge := 3 * time.Minute
	if label == "美股" || label == "日股" {
		maxAge = 20 * time.Minute
	}
	fresh := q.Price > 0 && q.Err == nil && !q.Updated.IsZero() && now.Sub(q.Updated) >= -time.Minute && now.Sub(q.Updated) < maxAge
	if fresh {
		if label == "美股" || label == "日股" {
			return Session{label + "開盤時段 · 報價可能延遲", zone, true, true}
		}
		return Session{label + "盤中", zone, true, true}
	}
	return Session{label + "開盤時段 · 待報價確認", "可能休市或報價延遲", false, false}
}

func IsTokyoInstrument(symbol string) bool {
	symbol = strings.ToUpper(symbol)
	return strings.HasSuffix(symbol, ":TSE") || strings.HasSuffix(symbol, ":INDEXJP")
}
