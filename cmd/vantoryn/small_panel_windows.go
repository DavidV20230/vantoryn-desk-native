//go:build windows

package main

import (
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/calendar"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/weather"
	"math"
	"strings"
	"time"
)

func (a *Application) setPanelSize(hwnd uintptr, id string, size [2]int) {
	if _, collapsed := a.dockStatus(id); collapsed {
		return
	}
	if id == "crypto" {
		size[1] = max(size[1], 316)
	}
	area := workArea(hwnd)
	width, height := min(size[0], int(area.Right-area.Left)), min(size[1], int(area.Bottom-area.Top))
	r := getRect(hwnd)
	x, y := clampFloatingPosition(int(r.Left), int(r.Top), width, height, int(area.Left), int(area.Top), int(area.Right-area.Left), int(area.Bottom-area.Top))
	if ed := a.edge[id]; ed != nil {
		ed.normalW, ed.normalH = width, height
	}
	queuePanelBounds(hwnd, x, y, width, height)
	a.store.Mutate(func(c *state.Config) {
		v := c.Widgets[id]
		v.Width, v.Height = width, height
		v.NormalWidth, v.NormalHeight = width, height
		c.Widgets[id] = v
	})
	a.dirty = true
	invalidate(hwnd)
}

func smallActions(w, h int) (pickerRect, pickerRect) {
	g := compactInfoLayoutFor(w, h)
	return g.primary, g.expand
}

func (a *Application) drawSmallPanel(p *Canvas, id string, c state.Config) {
	w, h := p.W, p.H
	if id == "stocks" || id == "crypto" {
		a.trendPointer(id).plot = pickerRect{}
	}
	drawCompactToolSurface(p, id)
	label, value, detail, action := "", "", "", ""
	switch id {
	case "stocks", "crypto":
		sym, rng := stockDisplaySymbol(c), c.StockChartRange
		if id == "crypto" {
			sym, rng = c.SelectedCryptoSymbol, c.CryptoChartRange
		}
		q := a.getQuote(sym)
		chart := a.getChart(sym, rng)
		label = stockTitle(sym)
		if id == "crypto" {
			label = strings.Split(sym, ":")[0] + " / USD"
		}
		crypto := id == "crypto"
		q, historyPrice := displayTrade(q, chart, crypto)
		now := time.Now()
		value = "尚無報價"
		detail = rng + uiText(" · 等待行情來源")
		if validMarketPrice(q.Price) {
			value = formatMarketPrice(q.Price)
			if crypto {
				value = "$" + formatCryptoPrice(q.Price)
			} else if c.StockView == "indices" {
				value += uiText(" 點")
			} else if q.Currency != "" && q.Currency != "TWD" {
				value += " " + q.Currency
			}
			detail = marketDisplayStamp(sym, q, historyPrice)
			if q.Source != "" {
				detail += " · " + uiText(q.Source)
			}
		} else if q.Err != nil || chart.Err != nil {
			detail = rng + uiText(" · 稍後自動重試")
			if q.Err == nil {
				q.Err = chart.Err
			}
		}
		diff, pct, hasChange := displayMarketChange(q, crypto, historyPrice, now)
		g := compactMarketLayout(w, h, hasChange)
		if crypto {
			g.change = cryptoDeltaLayout(15, 75, w-30, 32, true)
			g.price.W = g.change.X - g.price.X - 5
		}
		if inspected := a.smallTrend(p, id, sym, chart, rng, g.plotTop, g.plotBottom); inspected != "" {
			detail = inspected
		}
		status := compactMarketStatus(sym, q, historyPrice, now)
		p.text(label, g.title.X, g.title.Y, g.title.W, g.title.H, 13, muted, true, marketLeft)
		p.text(status, g.status.X, g.status.Y, g.status.W, g.status.H, 11, muted, false, marketRight)
		p.text(value, g.price.X, g.price.Y, g.price.W, g.price.H, ternarySize(w < 300, 18, 23), ink, true, marketLeft)
		if crypto {
			drawCryptoDelta(p, g.change, diff, pct, hasChange, q.Err != nil || status == "待更新", true)
		} else if hasChange {
			ref := "昨收"
			col := marketChangeColor(diff)
			if q.Err != nil || historyPrice {
				col = muted
			}
			p.rawText(uiText(ref)+" "+fmt.Sprintf("%+.2f%%", pct), g.change.X, g.change.Y, g.change.W, g.change.H, 10, col, true, marketRight)
		}
		p.text(detail, g.detail.X, g.detail.Y, g.detail.W, g.detail.H, 11, muted, false, marketLeft)
		action = "下一檔"
		if crypto {
			action = "下一幣種"
		}
		l, r := smallActions(w, h)
		button(p, l.X, l.Y, l.W, l.H, action, false)
		button(p, r.X, r.Y, r.W, r.H, "詳細", false)
		return
	case "weather":
		a.weatherMu.Lock()
		s := a.weather
		a.weatherMu.Unlock()
		label = weather.DisplayName(c.WeatherQuery, c.Language)
		value = "讀取天氣中"
		action = "更新預報"
		if c.WeatherQuery == "" {
			value = uiPick("尚未選擇地點", "尚未选择地点", "No place selected", "地点が未設定")
			action = uiPick("選擇地點", "选择地点", "Choose place", "地点を選ぶ")
			break
		}
		if !s.Updated.IsZero() && (s.Err != nil || s.Location == c.WeatherQuery && (c.WeatherPlaceName != c.WeatherQuery || s.Latitude == c.WeatherLatitude && s.Longitude == c.WeatherLongitude)) {
			label = weather.DisplayName(s.Location, c.Language)
			if s.Err != nil && s.PlaceLabel != "" {
				label = s.PlaceLabel
			}
			value = fmt.Sprintf("%.1f°C   %s", s.Temperature, uiText(weather.Description(s.Code)))
			if len(s.Daily) > 0 {
				v := s.Daily[0]
				detail = uiText(fmt.Sprintf("今日 %.0f°–%.0f°", v.Min, v.Max))
				if v.RainProbability >= 0 {
					detail += uiText(fmt.Sprintf("   降雨 %.0f%%", v.RainProbability))
				}
			}
			if detail == "" {
				detail = s.Source + " · " + strings.ReplaceAll(s.SourceTime, "T", " ")
			}
		}
		if s.Err != nil {
			detail = ternary(s.Updated.IsZero(), "更新失敗 · 可按更新重試", "更新失敗 · 上次資料")
		}
	case "focus":
		label = c.FocusTask
		if label == "" {
			label = ternary(a.focusBreak, "休息時間", "專注時間")
		}
		seconds := max(0, a.focusSeconds)
		value = fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
		action = focusPrimaryAction(a.focusRunning, a.focusPaused)
		detail = dailyFocusLabel(c, time.Now())
	case "calendar":
		month := time.Date(a.calendarYear, time.Month(a.calendarMonth), 1, 0, 0, 0, 0, time.Local)
		g := compactCalendarLayoutFor(w, h)
		col, row := g.cellW, g.cellH
		p.text(month.Format("2006 / 01"), g.title.X, g.title.Y, g.title.W, g.title.H, 15, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		button(p, g.today.X, g.today.Y, g.today.W, g.today.H, "回今天", false)
		for i := 0; i < 7; i++ {
			p.rawText(compactWeekday(i), 12+i*col, g.gridTop, col, row, 11, muted, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		}
		now := time.Now()
		for d := 1; d <= daysInMonth(month); d++ {
			n := int(month.Weekday()) + d - 1
			x := 12 + n%7*col
			y := g.gridTop + (1+n/7)*row
			day := month.AddDate(0, 0, d-1)
			special := c.CalendarEvents[day.Format("2006-01-02")] != "" || calendar.OnRegion(day, desktopRegion).Name != ""
			if day.Format("2006-01-02") == now.Format("2006-01-02") {
				p.rounded(x+1, y, col-2, row, 4, purpleLow)
			}
			p.text(fmt.Sprint(d), x, y, col, row, 11, ternaryColor(special, teal, ink), special, DT_CENTER|DT_SINGLELINE)
		}
		l, r := smallActions(w, h)
		half := l.W / 2
		button(p, l.X, l.Y, half-2, l.H, uiPick("上月", "上月", "Prev", "前月"), false)
		button(p, l.X+half, l.Y, half, l.H, uiPick("下月", "下月", "Next", "翌月"), false)
		button(p, r.X, r.Y, r.W, r.H, "詳細", false)
		return
	case "clock":
		now := time.Now()
		label = now.Format("01/02") + " · " + uiText(chWeek(now.Weekday()))
		value = now.Format("15:04:05")
		var next time.Time
		for _, alarm := range c.Alarms {
			if !alarm.Enabled {
				continue
			}
			t, e := time.ParseInLocation("15:04", alarm.Time, time.Local)
			if e != nil {
				continue
			}
			v := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, time.Local)
			if !v.After(now) {
				v = v.AddDate(0, 0, 1)
			}
			if next.IsZero() || v.Before(next) {
				next = v
			}
		}
		detail = "沒有啟用的鬧鐘"
		if !next.IsZero() {
			detail = uiText("下次提醒   ") + next.Format("01/02 15:04")
		}
		action = "管理鬧鐘"
	case "todo":
		count := 0
		value = "今天的待辦已完成"
		for _, v := range c.Todos {
			if !v.Done {
				count++
			}
		}
		if i := nextTodoIndex(c.Todos); i >= 0 {
			value = c.Todos[i].Title
			if c.Todos[i].Priority {
				value = "★ " + value
			}
		}
		label = fmt.Sprintf("待完成 %d 項", count)
		action = "勾選完成"
		if count == 0 {
			action = "新增待辦"
		}
	case "news":
		a.newsMu.Lock()
		s := a.newsSnapshot
		a.newsMu.Unlock()
		label = uiText("新聞快訊")
		value = "正在取得新聞"
		action = "下一則"
		if s.Region != "" {
			label += " · " + uiText(newsRegionName(s.Region))
		}
		if len(s.Items) > 0 {
			it := s.Items[clamp(a.newsOffset, 0, len(s.Items)-1)]
			value = it.Title
			detail = uiText("點標題閱讀 · ") + it.Published.Local().Format("01/02 15:04")
		} else if s.Err != nil {
			value = "新聞暫不可用"
			action = "重新整理"
		}
	case "cleaner":
		a.cleanMu.Lock()
		plan, busy, err := a.cleanPlan, a.cleanBusy, a.cleanErr
		a.cleanMu.Unlock()
		label = "使用者暫存檔"
		value = "尚未掃描"
		action = "掃描暫存檔"
		if busy {
			value = "正在掃描或清理…"
		} else if err != nil {
			value = "掃描失敗"
		} else if !plan.ScannedAt.IsZero() {
			value = fmt.Sprintf("%d 個檔案 · %s", len(plan.Files), cleanupSizeLabel(plan.Bytes))
			detail = uiText("掃描於 ") + plan.ScannedAt.Local().Format("15:04:05")
		}
	case "dnd":
		label = "Windows 通知"
		action = "勿擾 30 分鐘"
		value = "勿擾未啟用"
		if a.quiet.Lease.Token != "" {
			value = "勿擾中"
			action = "結束勿擾"
			detail = "直到手動結束"
			if t := a.quiet.Lease.Until; !t.IsZero() {
				detail = uiText("還原時間 ") + t.Local().Format("15:04")
			}
		}
		if a.quietBusy {
			detail = "正在套用設定…"
		} else if a.quietError != "" {
			detail = a.quietError
		}
	case "gaming":
		label = "遊戲效能"
		action = "效能報告"
		value = "FPS —"
		if a.liveGameFPS() {
			value = fmt.Sprintf("%.0f FPS", a.liveFPSSnapshot().FPS)
		}
		a.sysMu.Lock()
		s := a.sys
		a.sysMu.Unlock()
		detail = fmt.Sprintf("CPU %.0f%%", s.CPU)
		if s.GPUUtilAvailable {
			detail += fmt.Sprintf("   GPU %.0f%%", s.GPUUtil)
		}
		if v := a.gameNetworkValue(); v != "—" {
			detail += "   TCP " + v
		}
	}
	g := compactInfoLayoutFor(w, h)
	align := uint32(DT_LEFT | DT_SINGLELINE | DT_VCENTER | DT_END_ELLIPSIS)
	r := g.label
	if id == "focus" && c.FocusTask != "" {
		p.rawText(label, r.X, r.Y, r.W, r.H, 13, muted, true, align)
	} else {
		p.text(label, r.X, r.Y, r.W, r.H, 13, muted, true, align)
	}
	r = g.value
	switch id {
	case "focus":
		p.rawText(value, r.X, r.Y, r.W, r.H, min(37, r.H-3), ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	case "news", "todo":
		if id == "todo" && nextTodoIndex(c.Todos) < 0 || id == "news" && detail == "" {
			value = uiText(value)
		}
		p.rawText(value, r.X, r.Y, r.W, r.H, 15, ink, true, DT_LEFT|0x10|DT_END_ELLIPSIS)
	default:
		p.text(value, r.X, r.Y, r.W, r.H, 22, ink, true, align)
	}
	r = g.detail
	p.text(detail, r.X, r.Y, r.W, r.H, 11, muted, false, align)
	l, r := g.primary, g.expand
	button(p, l.X, l.Y, l.W, l.H, action, false)
	button(p, r.X, r.Y, r.W, r.H, "詳細", false)
}
func (a *Application) smallTrend(p *Canvas, id, symbol string, q market.Snapshot, rng string, top, bottom int) string {
	if bottom-top < 13 {
		return ""
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	n := min(len(q.Prices), len(q.Times))
	if n < 1 {
		return ""
	}
	start, end := q.Times[0], q.Times[n-1]
	loc := marketDisplayLocation(symbol)
	if id == "stocks" && rng == "1D" {
		if s, e, ok := market.SessionWindow(q); ok {
			start, end = s.Unix(), e.Unix()
			loc = s.Location()
		}
	}
	if end <= start {
		end = start + 1
	}
	valid := func(i int) bool {
		return q.Times[i] >= start && q.Times[i] <= end && q.Prices[i] > 0 && !math.IsNaN(q.Prices[i]) && !math.IsInf(q.Prices[i], 0)
	}
	for i := 0; i < n; i++ {
		if valid(i) {
			lo = math.Min(lo, q.Prices[i])
			hi = math.Max(hi, q.Prices[i])
		}
	}
	if math.IsInf(lo, 1) {
		return ""
	}
	left, right := 15, p.W-80
	flags := uint32(DT_VCENTER | DT_SINGLELINE | DT_RIGHT)
	hasTicks := bottom-top >= 33
	if hasTicks {
		bottom -= 13
	}
	for _, y := range []int{top, bottom} {
		p.line(left, y, right, y, border, 1)
	}
	format := formatMarketPrice
	if id == "crypto" {
		format = formatCryptoPrice
	}
	p.text(format(hi), right+2, top-5, 63, 13, 10, ink, false, flags)
	if bottom-top >= 15 && hi != lo {
		p.text(format(lo), right+2, bottom-9, 63, 13, 10, muted, false, flags)
	}
	if hasTicks {
		layout := "01/02"
		switch rng {
		case "1S":
			layout = "15:04:05"
		case "1D":
			layout = "15:04"
		}
		p.text(time.Unix(start, 0).In(loc).Format(layout), left, bottom, 65, 14, 10, muted, false, DT_SINGLELINE|DT_VCENTER)
		p.text(time.Unix(end, 0).In(loc).Format(layout), right-65, bottom, 65, 14, 10, muted, false, flags)
	}
	ptr := a.trendPointer(id)
	ptr.plot = pickerRect{left, top, right - left + 1, bottom - top + 1}
	color := teal
	if diff, _, ok := displayMarketChange(q, id == "crypto", true, time.Now()); ok {
		color = marketChangeColor(diff)
	}
	lastX, lastY, lastIndex := -1, 0, -1
	nearest, distance := -1, 8
	for i := 0; i < n; i++ {
		if !valid(i) {
			continue
		}
		x := left + int(float64(q.Times[i]-start)/float64(end-start)*float64(right-left))
		y := (top + bottom) / 2
		if hi > lo {
			y = bottom - int((q.Prices[i]-lo)/(hi-lo)*float64(bottom-top))
		}
		link := false
		if lastIndex >= 0 {
			link = rng != "1S" || q.Times[i]-q.Times[lastIndex] <= int64(historySampleGap(q.Interval))
			if id == "crypto" && rng != "1S" {
				link = i == lastIndex+1
			}
		}
		if link {
			p.line(lastX, lastY, x, y, color, 2)
		} else {
			p.circle(x, y, 1, color)
		}
		d := int(math.Abs(float64(ptr.x - x)))
		if ptr.x > 0 && d < distance {
			nearest, distance = i, d
		}
		lastX, lastY, lastIndex = x, y, i
	}
	p.circle(lastX, lastY, 2, color)
	if nearest >= 0 {
		x := left + int(float64(q.Times[nearest]-start)/float64(end-start)*float64(right-left))
		p.line(x, top, x, bottom, ink, 1)
		return time.Unix(q.Times[nearest], 0).In(loc).Format("01/02 15:04:05") + "   " + format(q.Prices[nearest])
	}
	return ""
}

func (a *Application) clickSmallPanel(hwnd uintptr, id string, w, h, x, y int) {
	c := a.store.Snapshot()
	l, r := smallActions(w, h)
	if id == "calendar" && compactCalendarTodayRect(w).contains(x, y) {
		a.calendarGoToday(time.Now())
		invalidate(hwnd)
		return
	}
	if r.contains(x, y) {
		if id == "gaming" {
			a.gameReportOpen = false
		}
		a.setPanelSize(hwnd, id, state.WidgetDetailSize[id])
		return
	}
	if id == "news" && compactInfoLayoutFor(w, h).value.contains(x, y) {
		a.newsMu.Lock()
		items := a.newsSnapshot.Items
		a.newsMu.Unlock()
		if len(items) > 0 {
			goToURL(items[clamp(a.newsOffset, 0, len(items)-1)].URL)
		}
		return
	}
	if !l.contains(x, y) {
		return
	}
	switch id {
	case "stocks", "crypto":
		syms, sel, rng := stockWatchlist(c), stockDisplaySymbol(c), c.StockChartRange
		if id == "crypto" {
			syms, sel, rng = splitSymbols(c.CryptoSymbols), c.SelectedCryptoSymbol, c.CryptoChartRange
		}
		if len(syms) == 0 {
			a.setPanelSize(hwnd, id, state.WidgetDetailSize[id])
			return
		}
		next := syms[0]
		for i, s := range syms {
			if s == sel {
				next = syms[(i+1)%len(syms)]
				break
			}
		}
		a.update(func(c *state.Config) {
			if id == "crypto" {
				c.SelectedCryptoSymbol = next
			} else {
				setStockWatchlist(c, syms, next)
			}
		})
		a.fetchQuote(next)
		a.fetchChart(next, rng)
	case "calendar":
		delta := -1
		if x >= l.X+l.W/2 {
			delta = 1
		}
		a.calendarMoveMonth(delta)
	case "weather":
		if c.WeatherQuery == "" {
			a.setPanelSize(hwnd, id, state.WidgetDetailSize[id])
			return
		}
		a.fetchWeather(c.WeatherQuery)
	case "focus":
		a.toggleFocusTimer()
	case "news":
		a.newsMu.Lock()
		n := len(a.newsSnapshot.Items)
		a.newsMu.Unlock()
		if n > 0 {
			a.newsOffset = (a.newsOffset + 1) % n
		} else {
			a.fetchNews(c.NewsQuery)
		}
	case "todo":
		if i := nextTodoIndex(c.Todos); i >= 0 {
			a.update(func(c *state.Config) { c.Todos[i].Done = true })
			return
		}
		a.setPanelSize(hwnd, id, state.WidgetDetailSize[id])
	case "cleaner":
		a.previewTempCleanup()
	case "dnd":
		if a.quiet.Lease.Token != "" {
			a.requestQuiet("stop", time.Time{})
		} else {
			a.requestQuiet("start", time.Now().Add(30*time.Minute).Truncate(time.Second))
		}
	case "gaming":
		a.gameReportOpen = true
		a.setPanelSize(hwnd, id, state.WidgetDetailSize[id])
	default:
		a.setPanelSize(hwnd, id, state.WidgetDetailSize[id])
	}
	invalidate(hwnd)
}
