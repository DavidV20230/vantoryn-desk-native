//go:build windows

package main

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/calendar"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/news"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/weather"
)

func (a *Application) paintWidget(p *Canvas, id string) {
	w, h := p.W, p.H
	p.tool = widgetDesign(id)
	// A collapsed tool is a true 38px icon, never a shrunken content panel.
	if _, collapsed := a.dockStatus(id); collapsed {
		drawCollapsedIcon(p, a.store.Snapshot(), id)
		return
	}
	if w < 40 || h < 60 {
		return
	}
	c := a.store.Snapshot()
	cfg := c.Widgets[id]
	p.fill(0, 0, w, h, backdrop)
	p.rounded(0, 0, w, h, 20, backdrop)
	pattern, path := studioWallpaper(c, id)
	if state.IsWebID(id) {
		// WebView2 renders the full page; keep only the native frame static.
		pattern, path = "", "none"
	} else {
		paintWidgetWallpaper(p, pattern, path, c.BackgroundAlpha(id), a.sizingWindow != 0 && a.windows[a.sizingWindow] == id)
	}
	// Keep text legible over detailed photos while still letting the image
	// opacity slider affect the cards beneath each tool's content.
	// More visible wallpaper means a lighter veil over every information card.
	// This includes the title surface, while text and controls remain opaque.
	p.PanelAlpha = uint8(220 - int(c.BackgroundAlpha(id))*150/255)
	if pattern == "" && (path == "" || path == "none") {
		p.PanelAlpha = 255
	}
	drawWidgetShell(p, pattern != "" || (path != "" && path != "none"))
	if !p.roundedPanel(0, 0, w, min(57, h), 12, backdrop) {
		p.fill(0, 0, w, min(57, h), backdrop)
	}
	accent := toolAccent(p.tool)
	drawToolHeader(p, p.tool)
	drawToolBadge(p, p.tool, pickerRect{9, 7, 40, 41})
	drawConfiguredToolIcon(p, c, id, 28, 27, 24, comicPaper)
	title := state.WidgetTitles[id]
	if id == "workbench" {
		title = uiCompactWidget(c, id)
	}
	if state.IsWebID(id) {
		title = state.WidgetTitle(c, id)
	}
	titleWidth := max(18, w-180)
	if id == "gaming" && cfg.Compact {
		titleWidth = max(18, w-216)
	}
	if state.IsWebID(id) {
		if r := webComfortRect(w); r.W > 0 {
			button(p, r.X, r.Y, r.W, r.H, "放大網頁", false)
			titleWidth = min(titleWidth, r.X-60)
		}
	}
	if r := smallPanelButton(id, w, h); r.W > 0 && !cfg.Compact {
		label := "小面板"
		if id == "stocks" && stockUseDetailSize(w, h) {
			label = "詳細"
		}
		if id == "system" && systemPanelIsSmall(w, h) {
			label = "↗"
		}
		button(p, r.X, r.Y, r.W, r.H, label, false)
		titleWidth = max(18, r.X-59)
	}
	titleSize := 17
	if titleWidth < 70 {
		titleSize = 13
	}
	if !state.IsWebID(id) {
		title = uiText(title)
	}
	titleRect := pickerRect{54, 6, titleWidth, 27}
	if !state.IsWebID(id) && !nativeLabelFits(p.HDC, title, titleRect, 10, true) {
		title = compactHeaderTitle(c, id)
	}
	p.fitLabel(title, titleRect, titleSize, 10, comicPaper, true, DT_LEFT)
	if titleWidth >= 68 {
		subtitle := uiText(p.tool.subtitle)
		if c.IsYouTubeWidget(id) {
			subtitle = youtubeCaption()
		}
		if id == "gaming" && cfg.Compact {
			if a.gameTargetPID != 0 && a.gameTargetTitle != "" {
				subtitle = a.gameTargetTitle
			} else {
				subtitle = uiPick("切換到要量測的程式", "切换到要测量的程序", "Focus the app to measure", "計測するアプリを前面に")
			}
		}
		subtitleBox := pickerRect{55, 32, titleWidth, 14}
		// Hide a redundant decorative subtitle rather than showing a broken fragment.
		if state.IsWebID(id) || id == "gaming" || nativeLabelFits(p.HDC, subtitle, subtitleBox, 8, true) {
			p.fitLabel(subtitle, subtitleBox, 11, 8, accent, true, DT_LEFT)
		}
	}
	// No redundant subtitle: panel title and icon convey identity.
	symbol := "◇"
	if widgetLayer(cfg) == "top" {
		symbol = "↑"
	} else if cfg.LayerMode == "bottom" {
		symbol = "↓"
	}
	comicButton(p, w-119, 14, 30, 27, symbol, false, 13)
	compactLabel := "−"
	if id == "gaming" {
		compactLabel = uiPick("縮小", "缩小", "Mini", "縮小")
	}
	if id == "gaming" && cfg.Compact {
		compactLabel = uiPick("詳細", "详细", "Full", "詳細")
		r := gamingIconButton(w)
		comicButton(p, r.X, r.Y, r.W, r.H, "−", false, 14)
	}
	compactSize := 14
	if id == "gaming" {
		compactSize = 10
	}
	comicButton(p, w-83, 14, 30, 27, compactLabel, false, compactSize)
	comicButton(p, w-47, 14, 30, 27, "×", false, 15)
	if !cfg.Compact && smallPanel(id, w, h) {
		a.drawSmallPanel(p, id, c)
		return
	}
	p.line(14, 56, w-14, 56, border, 1)
	if id == "gaming" && cfg.Compact {
		a.drawGamingLite(p)
		return
	}
	if compactVisualMode(cfg.Compact, h) {
		p.rounded(13, 66, w-26, 30, 9, card)
		if id == "weather" {
			a.weatherMu.Lock()
			wx := a.weather
			a.weatherMu.Unlock()
			value := weather.DisplayName(c.WeatherQuery, c.Language) + " · —"
			if wx.Err == nil && !wx.Updated.IsZero() && wx.Location == c.WeatherQuery {
				value = fmt.Sprintf("%s %.0f°C · %s", weather.DisplayName(c.WeatherQuery, c.Language), wx.Temperature, uiText(weather.Description(wx.Code)))
			}
			p.text(value, 23, 66, w-47, 30, 12, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		} else if id == "dock" {
			p.text("選擇小工具", 21, 66, w-44, 30, 12, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		} else if id == "workbench" {
			p.rawText(workbenchDescription(), 23, 66, w-47, 30, 12, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		} else if state.IsWebID(id) {
			p.text(c.Website(id).URL, 23, 66, w-47, 30, 12, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		} else {
			p.text(descriptions[id], 23, 66, w-47, 30, 12, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		}
		return
	}
	switch id {
	case "clock":
		a.drawClock(p)
	case "calendar":
		a.drawCalendar(p)
	case "focus":
		a.drawFocus(p, c)
	case "note":
		a.drawNote(p, c)

	case "todo":
		a.drawTodo(p, c)
	case "stocks":
		a.drawStocks(p, c)
	case "market":
		a.drawMarket(p, c)
	case "crypto":
		a.drawCrypto(p, c)
	case "system":
		a.drawSystem(p)
	case "gaming":
		a.drawGaming(p, c)
	case "weather":
		a.drawWeather(p, c)
		a.drawWeatherSuggestions(p)
	case "news":
		a.drawNews(p, c)
	case "cleaner":
		a.drawCleaner(p)
	case "workbench":
		a.drawWorkbench(p, c)
	case "dnd":
		a.drawDND(p)
	case "dock":
		a.drawDock(p, c)
	default:
		if strings.HasPrefix(id, "web") {
			a.drawWeb(p, c, id)
		} else {
			p.text("工具資料尚未恢復", 17, 86, w-34, 34, 16, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		}
	}
}
func (a *Application) drawWeatherSuggestions(p *Canvas) {
	if len(a.weatherSuggestions) == 0 {
		return
	}
	n := min(6, len(a.weatherSuggestions))
	p.rounded(17, 117, p.W-34, n*33+8, 9, sidebar)
	for i := 0; i < n; i++ {
		y := 121 + i*33
		p.rounded(21, y, p.W-42, 30, 6, cardAlt)
		p.rawText(a.weatherSuggestions[i].Label, 29, y, p.W-58, 30, 12, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
}
func (a *Application) drawClock(p *Canvas) {
	now := time.Now()
	w, h := p.W, p.H
	c := a.store.Snapshot()
	p.rounded(14, 68, w-28, 86, 13, card)
	p.text(now.Format("15:04:05"), 24, 70, w-48, 55, 43, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	p.text(fmt.Sprintf("%d/%02d/%02d · %s", now.Year(), now.Month(), now.Day(), chWeek(now.Weekday())), 24, 123, w-48, 25, 12, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	p.text(fmt.Sprintf("每日鬧鐘 · %d 個", len(c.Alarms)), 20, 160, w-125, 22, 12, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	button(p, w-91, 158, 33, 25, "‹", false)
	button(p, w-53, 158, 33, 25, "›", false)
	a.clockAlarmPage = min(a.clockAlarmPage, max(0, (len(c.Alarms)-1)/clockPageSize(h)))
	for row := 0; row < clockPageSize(h); row++ {
		idx := a.clockAlarmPage*clockPageSize(h) + row
		if idx >= len(c.Alarms) {
			break
		}
		alarm, y := c.Alarms[idx], 187+row*34
		p.rounded(17, y, w-34, 30, 8, cardAlt)
		p.text(alarm.Time, 27, y, w-145, 30, 17, ink, alarm.Enabled, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		button(p, w-103, y+2, 51, 26, ternary(alarm.Enabled, "開啟", "關閉"), alarm.Enabled)
		button(p, w-48, y+2, 30, 26, "×", false)
	}
	if len(c.Alarms) == 0 {
		p.text("輸入時間並按新增", 24, 195, w-48, 33, 12, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	}
	p.rounded(14, h-96, w-28, 84, 11, cardAlt)
	status := "輸入 HH:MM 新增每日提醒"
	for _, alarm := range c.Alarms {
		if alarm.Enabled {
			status = "下一次：" + nextAlarmLabel(now, alarm.Time)
			break
		}
	}
	p.text(status, 24, h-91, w-133, 27, 11, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	_, saveX, saveW, toggleX, toggleW := clockControlBounds(w)
	button(p, saveX, h-56, saveW, 34, "＋ 新增", true)
	button(p, toggleX, h-56, toggleW, 34, "全部關閉", false)
	button(p, w-105, h-91, 82, 27, timedReminderLabel(c, timedAlarm), false)
}
func chWeek(d time.Weekday) string {
	switch uiLanguage() {
	case "en":
		return d.String()
	case "ja":
		return []string{"日曜日", "月曜日", "火曜日", "水曜日", "木曜日", "金曜日", "土曜日"}[int(d)]
	default:
		return []string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}[int(d)]
	}
}
func (a *Application) drawCalendar(p *Canvas) {
	w, h := p.W, p.H
	cfg := a.store.Snapshot()
	day := time.Date(a.calendarYear, time.Month(a.calendarMonth), 1, 0, 0, 0, 0, time.Local)
	current := time.Now()
	p.text(fmt.Sprintf("%d 年 %02d 月", a.calendarYear, a.calendarMonth), 62, 62, w-124, 28, 19, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	button(p, 17, 73, 34, 31, "‹", false)
	button(p, w-51, 73, 34, 31, "›", false)
	jump := detailCalendarTodayRect(w)
	button(p, jump.X, jump.Y, jump.W, jump.H, "回今天", false)
	// Day cells and their festival labels share a restrained dark surface.
	p.rounded(16, 112, w-32, h-165, 12, cardAlt)
	names := []string{"日", "一", "二", "三", "四", "五", "六"}
	col, cellsH := calendarCellSize(w, h)
	for i, n := range names {
		p.text(n, 17+i*col, 119, col, 25, 12, muted, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	}
	start := int(day.Weekday())
	for i := 0; i < 42; i++ {
		d := i - start + 1
		x := 17 + i%7*col
		y := 150 + i/7*cellsH
		if d < 1 || d > daysInMonth(day) {
			continue
		}
		today := current.Year() == a.calendarYear && int(current.Month()) == a.calendarMonth && current.Day() == d
		selected := a.calendarSelectedDay == d
		if today || selected {
			bg := purpleLow
			if today {
				bg = purple
			}
			p.rounded(x+3, y+1, col-6, cellsH-2, 6, bg)
		}
		tc := ink
		if !today && i%7 == 0 {
			tc = red
		}
		p.text(fmt.Sprintf("%d", d), x, y, col, cellsH/2+3, 12, tc, today, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		festival := calendar.OnRegion(time.Date(a.calendarYear, time.Month(a.calendarMonth), d, 0, 0, 0, 0, time.Local), desktopRegion)
		custom := cfg.CalendarEvents[fmt.Sprintf("%04d-%02d-%02d", a.calendarYear, a.calendarMonth, d)]
		if festival.Name != "" || custom != "" {
			label := calendar.Short(festival.Name)
			if custom != "" {
				label = custom
			}
			p.text(label, x+1, y+cellsH/2, col-2, cellsH/2+1, 10, ternaryColor(festival.DayOff && custom == "", red, teal), false, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		}
	}
	p.rounded(16, h-47, w-32, 35, 9, card)
	dateLabel := "日期"
	if a.calendarSelectedDay > 0 {
		dateLabel = fmt.Sprintf("%02d/%02d", a.calendarMonth, a.calendarSelectedDay)
	}
	p.text(dateLabel, 23, h-45, 45, 29, 11, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	button(p, w-123, h-45, 55, 29, "標註", true)
	button(p, w-63, h-45, 45, 29, "刪除", false)
}
func compactHeaderTitle(c state.Config, id string) string {
	switch id {
	case "dock":
		return uiPick("控制中心", "控制中心", "Controls", "操作パネル")
	case "clock":
		return uiPick("時鐘", "时钟", "Clock", "時計")
	case "system":
		return uiPick("系統", "系统", "System", "システム")
	case "stocks":
		return uiPick("股票", "股票", "Stocks", "株価")
	case "cleaner":
		return uiPick("清理", "清理", "Cleanup", "クリーンアップ")
	case "dnd":
		return uiPick("勿擾", "勿扰", "Quiet", "おやすみ")
	}
	return uiCompactWidget(c, id)
}

func (a *Application) drawFocus(p *Canvas, c state.Config) {
	g := focusLayoutFor(p.W, p.H)
	seconds := max(0, a.focusSeconds)
	r := g.timer
	p.rounded(r.X, r.Y, r.W, r.H, 22, card)
	r = g.phase
	p.text(ternary(a.focusBreak, "休息階段", "專注階段"), r.X, r.Y, r.W, r.H, 13, muted, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	d := g.digits
	p.text(fmt.Sprintf("%02d:%02d", seconds/60, seconds%60), d.X, d.Y, d.W, d.H, g.font, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	r = g.progress
	bar(p, r.X, r.Y, r.W, r.H, focusProgress(seconds, a.focusPeriodSeconds), purple)
	r = g.task
	p.rounded(r.X, r.Y, r.W, r.H, 13, cardAlt)
	button(p, g.preset.X, g.preset.Y, g.preset.W, g.preset.H, "預設 ▾", false)
	r = g.taskLabel
	p.text("目前任務", r.X, r.Y, r.W, r.H, 11, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	for i, label := range []string{"工作分鐘", "短休分鐘", "長休分鐘"} {
		r = g.minutes[i]
		p.rounded(r.X, r.Y, r.W, r.H, 12, cardAlt)
		r = g.minuteLabels[i]
		p.text(label, r.X, r.Y, r.W, r.H, 10, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	for i, label := range []string{fmt.Sprintf("每 %d 輪長休", c.FocusLongBreakEvery), ternary(c.FocusAutoStart, "自動接續 開", "自動接續 關"), "套用分鐘"} {
		r = g.options[i]
		comicButton(p, r.X, r.Y, r.W, r.H, label, i == 2 || (i == 1 && c.FocusAutoStart), 11)
	}
	r = g.sound
	button(p, r.X, r.Y, r.W, r.H, uiPick("完成提示音", "完成提示音", "Completion sound", "完了通知音")+" · "+timedReminderLabel(c, timedFocus), false)
	for i, label := range []string{focusPrimaryAction(a.focusRunning, a.focusPaused), "重設", "跳過"} {
		r = g.actions[i]
		button(p, r.X, r.Y, r.W, r.H, label, i == 0)
	}
	r = g.summary
	summary := uiText(dailyFocusLabel(c, time.Now())) + uiText(fmt.Sprintf(" · 累計 %d 輪", c.FocusCompleted))
	p.rawText(summary, r.X, r.Y, r.W, r.H, 11, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
}
func ternary(b bool, s1, s2 string) string {
	if b {
		return s1
	}
	return s2
}
func (a *Application) drawTodo(p *Canvas, c state.Config) {
	w, h := p.W, p.H
	completed, starred := 0, 0
	for _, item := range c.Todos {
		if item.Done {
			completed++
		} else if item.Priority {
			starred++
		}
	}
	indices := todoOrderedIndices(c.Todos, a.todoFilter)
	visible := todoVisibleRows(h)
	a.todoOffset = clamp(a.todoOffset, 0, max(0, len(indices)-visible))
	summaryW := w - 38
	if a.todoUndo.valid {
		undo := todoUndoRect(w)
		summaryW = undo.X - 24
		button(p, undo.X, undo.Y, undo.W, undo.H, "復原刪除", false)
	}
	p.text(fmt.Sprintf("待辦 %d  ·  完成 %d", len(c.Todos)-completed, completed), 19, 67, summaryW, 27, 14, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.rounded(18, 101, w-36, 7, 4, cardAlt)
	if len(c.Todos) > 0 {
		p.rounded(18, 101, (w-36)*completed/len(c.Todos), 7, 4, purple)
	}
	labels := []string{fmt.Sprintf("全部 %d", len(c.Todos)), fmt.Sprintf("待辦 %d", len(c.Todos)-completed), fmt.Sprintf("完成 %d", completed), fmt.Sprintf("★ %d", starred)}
	for i, label := range labels {
		r := todoTabRect(w, i)
		p.rounded(r.X, r.Y, r.W, r.H, 7, ternaryColor(a.todoFilter == i, purpleLow, cardAlt))
		p.text(label, r.X+2, r.Y, r.W-4, r.H, 11, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	for i := 0; i < visible && a.todoOffset+i < len(indices); i++ {
		t := c.Todos[indices[a.todoOffset+i]]
		y := 157 + i*44
		if a.todoFilter == 0 && t.Done && (a.todoOffset+i == 0 || !c.Todos[indices[a.todoOffset+i-1]].Done) {
			p.line(17, y-2, w-17, y-2, purple, 2)
		}
		p.rounded(15, y, w-30, 39, 8, card)
		boxc := cardAlt
		if t.Done {
			boxc = purple
		}
		p.rounded(23, y+10, 19, 19, 5, boxc)
		if t.Done {
			p.text("✓", 23, y+10, 19, 19, 14, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		}
		p.rawText(t.Title, 51, y, w-144, 39, 13, ink, !t.Done, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		g := todoRowLayout(w, y)
		p.rounded(g.priority.X, g.priority.Y, g.priority.W, g.priority.H, 6, ternaryColor(t.Priority, purpleLow, cardAlt))
		p.text(ternary(t.Priority, "★", "☆"), g.priority.X, g.priority.Y, g.priority.W, g.priority.H, 17, ternaryColor(t.Priority, ink, muted), true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		p.text("×", g.remove.X, g.remove.Y, g.remove.W, g.remove.H, 18, muted, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	}
	if len(indices) == 0 {
		p.text(ternary(a.todoFilter == 0, "輸入下方任務並按新增", "這個分類沒有任務"), 20, 170, w-40, 48, 14, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	}
	if len(indices) > visible {
		button(p, 17, h-97, 52, 29, "‹", false)
		p.text(fmt.Sprintf("%d–%d / %d", a.todoOffset+1, min(len(indices), a.todoOffset+visible), len(indices)), 75, h-97, w-150, 29, 11, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		button(p, w-69, h-97, 52, 29, "›", false)
	}
	button(p, w-95, h-55, 78, 32, "＋ 新增", true)
}
func ternaryColor(condition bool, yes, no uintptr) uintptr {
	if condition {
		return yes
	}
	return no
}
func drawMarketFooter(p *Canvas, g marketControls, current string) {
	for i, r := range g.ranges {
		label := market.RangeOrder[i]
		if g.cycle {
			label = "區間 " + current + " ›"
		}
		button(p, r.X, r.Y, r.W, r.H, label, g.cycle || label == current)
	}
	r := g.refresh
	button(p, r.X, r.Y, r.W, r.H, "↻ 更新", false)
}
func quoteChangePct(q market.Snapshot) float64 {
	if q.PreviousClose <= 0 {
		return 0
	}
	return (q.Price - q.PreviousClose) / q.PreviousClose * 100
}
func formatCryptoPrice(v float64) string {
	switch {
	case v >= 100:
		return formatMarketPrice(v)
	case v >= 1:
		return fmt.Sprintf("%.4f", v)
	case v >= .01:
		return fmt.Sprintf("%.5f", v)
	default:
		return fmt.Sprintf("%.8f", v)
	}
}
func stockTitle(symbol string) string {
	if indices := market.FindIndices(symbol, 1); len(indices) > 0 && indices[0].Symbol == symbol {
		return indices[0].Code + " " + market.LocalizedStockName(indices[0], uiLanguage())
	}
	if item, ok := market.StockBySymbol(symbol); ok {
		return item.Code + " " + market.LocalizedStockName(item, uiLanguage())
	}
	dict := map[string]string{"2330:TPE": "2330 台積電", "2308:TPE": "2308 台達電", "2317:TPE": "2317 鴻海", "NVDA:NASDAQ": "NVDA NVIDIA", "0050:TPE": "0050 台灣50", ".IXIC:INDEXNASDAQ": "NASDAQ 指數"}
	if v, ok := dict[symbol]; ok {
		return v
	}
	return strings.ReplaceAll(symbol, ":", " · ")
}
func (a *Application) drawMarket(p *Canvas, _ state.Config) {
	w, h := p.W, p.H
	p.text("台灣加權指數 · 獨立查詢", 19, 67, w-145, 24, 14, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	button(p, w-111, 66, 92, 28, "↻ 查詢", true)
	p.rounded(17, 101, w-34, 120, 11, card)
	idx := a.getQuote("IX0001:TPE")
	status := market.MarketSession("IX0001:TPE", time.Now(), idx)
	if idx.Price > 0 && idx.Err == nil {
		p.text(fmt.Sprintf("%s", formatMarketPrice(idx.Price)), 30, 112, w-60, 42, 28, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		change := idx.Price - idx.PreviousClose
		col := good
		if change >= 0 {
			col = red
		}
		p.text(fmt.Sprintf("%+.2f  (%+.2f%%)  TWD", change, quoteChangePct(idx)), 31, 155, w-61, 21, 13, col, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	} else {
		p.text("報價讀取中 / 暫不可用", 30, 120, w-58, 37, 19, muted, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	}
	stamp := "尚無交易所成交時間"
	if !idx.Updated.IsZero() {
		stamp = idx.Updated.Local().Format("01/02 15:04:05")
	}
	p.text(status.Label+" · TWSE MIS · "+stamp, 30, 187, w-60, 22, 11, ternaryColor(status.QuoteFresh, good, muted), false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	for i, row := range []struct{ name, symbol string }{{"NASDAQ 綜合指數", ".IXIC:INDEXNASDAQ"}, {"費城半導體 SOX", "SOX:INDEXNASDAQ"}} {
		y := 230 + i*58
		if y+51 > h {
			break
		}
		p.rounded(17, y, w-34, 52, 9, card)
		p.text(row.name, 29, y+4, w-180, 22, 13, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		q := a.getQuote(row.symbol)
		label := "尚無報價"
		if q.Price > 0 && q.Err == nil {
			label = formatMarketPrice(q.Price)
		}
		p.text(label, w-168, y+5, 136, 22, 15, ink, true, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
		stamp := market.MarketSession(row.symbol, time.Now(), q).Label
		if !q.Updated.IsZero() {
			stamp += " · " + q.Updated.Local().Format("15:04")
		}
		p.text(stamp+" · 供應商可能延遲", 29, y+27, w-57, 19, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	}
}

func formatMarketPrice(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	whole, fraction, _ := strings.Cut(s, ".")
	start := 0
	if strings.HasPrefix(whole, "-") {
		start = 1
	}
	for i := len(whole) - 3; i > start; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	return whole + "." + fraction
}
func (a *Application) drawCrypto(p *Canvas, c state.Config) {
	if cryptoUsesOriginalDetail(p.W, p.H) {
		a.drawCryptoLegacyDetail(p, c)
		return
	}
	a.drawCryptoResponsive(p, c)
}

func (a *Application) drawCryptoLegacyDetail(p *Canvas, c state.Config) {
	a.cryptoPointer.plot = pickerRect{}
	w, h := p.W, p.H
	syms := splitSymbols(c.CryptoSymbols)
	p.rounded(18, 77, w-36, 34, 8, cardAlt)
	button(p, w-101, 78, 83, 33, "＋ 搜尋", true)
	query := strings.TrimSpace(windowText(a.cryptoEdit))
	if query != "" {
		matches := market.FindCrypto(query, 3)
		for i, item := range matches {
			y := 116 + i*30
			p.rounded(18, y, w-36, 28, 7, card)
			p.text(item.Code+" / USD  ·  "+market.LocalizedCryptoName(item, uiLanguage()), 27, y+3, w-55, 22, 11, ink, false, marketLeft)
		}
		if len(matches) == 0 {
			p.text("搜尋交易對中 / 無符合代碼", 27, 128, w-50, 23, 12, muted, false, marketLeft)
		}
	} else {
		for i := 0; i < 2; i++ {
			n := a.cryptoPage*2 + i
			if n >= len(syms) {
				break
			}
			sym := syms[n]
			y := 119 + i*37
			sel := sym == c.SelectedCryptoSymbol
			bg := card
			if sel {
				bg = purpleLow
			}
			p.rounded(17, y, w-34, 34, 8, bg)
			nameWidth := min(125, (w-60)/2)
			p.text(strings.Split(sym, ":")[0]+" / USD", 28, y+4, nameWidth, 25, 13, ink, sel, marketLeft)
			snap := a.getQuote(sym)
			txt, col := "等待報價", muted
			if validMarketPrice(snap.Price) {
				txt = "$" + formatCryptoPrice(snap.Price)
				if diff, _, ok := displayMarketChange(snap, true, false, time.Now()); ok {
					col = cryptoChangeColor(diff)
				}
				if snap.Err != nil {
					txt, col = "上次 "+txt, muted
				}
			} else if snap.Err != nil {
				txt = "暫不可用"
			}
			p.text(txt, 34+nameWidth, y+4, w-63-nameWidth, 25, 12, col, true, marketRight)
		}
	}
	if query == "" {
		pages := max(1, (len(syms)+1)/2)
		button(p, 18, 196, 36, 23, "‹", false)
		p.text(fmt.Sprintf("%d / %d", min(a.cryptoPage+1, pages), pages), 57, 196, 66, 23, 11, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		button(p, 126, 196, 36, 23, "›", false)
		button(p, w-112, 196, 94, 23, "－ 移除選取", false)
	}
	selected, rng := c.SelectedCryptoSymbol, c.CryptoChartRange
	base := strings.TrimSuffix(selected, ":CRYPTO")
	quote := a.getChart(selected, rng)
	real := a.getQuote(selected)
	trade, historyPrice := displayTrade(real, quote, true)
	now := time.Now()
	badge := market.MarketSession(selected, now, real)
	status := "24H 現貨"
	switch {
	case historyPrice:
		status = "24H 現貨 · 走勢樣本"
	case real.Err != nil && validMarketPrice(real.Price):
		status = "24H 現貨 · 上次報價"
	case real.Err != nil:
		status = "24H 現貨 · 暫不可用"
	case !badge.QuoteFresh:
		status = "24H 現貨 · 待更新"
	}
	contentW := w - 58
	p.rounded(17, 223, w-34, h-333, 11, card)
	p.text(base+" / USD", 29, 230, contentW/2, 27, 18, ink, true, marketLeft)
	p.text(status, 29+contentW/2, 231, contentW-contentW/2, 25, 11, ternaryColor(badge.QuoteFresh && !historyPrice, good, muted), true, marketRight)
	price, priceCol := "尚無報價", muted
	if validMarketPrice(trade.Price) {
		price, priceCol = "$"+formatCryptoPrice(trade.Price), ink
	}
	change, pct, hasChange := displayMarketChange(trade, true, historyPrice, now)
	strip := cryptoDeltaLayout(29, 259, contentW, 38, false)
	p.text(price, 29, 259, max(100, strip.X-37), 38, ternarySize(w < 475, 23, 28), priceCol, true, marketLeft)
	drawCryptoDelta(p, strip, change, pct, hasChange, trade.Err != nil || !badge.QuoteFresh, w < 445)
	stamp := marketDisplayStamp(selected, trade, historyPrice)
	if trade.Source != "" {
		stamp = uiText(trade.Source) + " · " + stamp
	}
	p.text(stamp, 29, 298, contentW, 17, 11, muted, false, marketLeft)
	if validMarketPrice(real.Price) {
		stats := []string{uiText("買") + " " + displayOptionalNumber(real.Bid, true), uiText("賣") + " " + displayOptionalNumber(real.Ask, true), uiText("24h 高") + " " + displayOptionalNumber(real.High, true), uiText("24h 低") + " " + displayOptionalNumber(real.Low, true)}
		cols := 2
		if contentW >= 530 {
			cols = 4
		}
		for i, stat := range stats {
			colW := contentW / cols
			p.text(stat, 29+(i%cols)*colW, 316+(i/cols)*15, colW-5, 16, 10, muted, false, marketLeft)
		}
		volText := "24h 成交量 —"
		if validMarketPrice(real.Volume) {
			volText = uiText("24h 成交量") + fmt.Sprintf(" %.2f %s", real.Volume, base)
		}
		p.text(volText, 29, 317+len(stats)/cols*15, contentW, 16, 10, muted, false, marketLeft)
	}
	plotX, plotY := 31, 367
	if contentW >= 530 {
		plotY = 352
	}
	plotW, plotH := w-118, h-140-plotY
	if plotH >= 30 && plotW > 75 {
		lo, hi, ok := marketPlotBounds(quote.Prices, 0, 1e-10)
		if !ok {
			hint := "正在取得走勢資料"
			if quote.Err != nil {
				hint = "走勢來源暫不可用"
			}
			p.text(hint, plotX, plotY, plotW, plotH, 13, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		} else {
			for i := 0; i < 4; i++ {
				gy := plotY + i*plotH/3
				p.line(plotX, gy, plotX+plotW, gy, border, 1)
			}
			clr := ink
			if hasChange {
				clr = cryptoChangeColor(change)
			}
			if rng != "1S" {
				drawMarketHistoryLine(p, cryptoObservedSMA(quote.Prices, 5), plotX, plotY, plotW, plotH, dRGB(255, 195, 89), lo, hi, 1)
				drawMarketHistoryLine(p, cryptoObservedSMA(quote.Prices, 10), plotX, plotY, plotW, plotH, teal, lo, hi, 1)
				drawMarketHistoryLine(p, quote.Prices, plotX, plotY, plotW, plotH, clr, lo, hi, 2)
				chartLatestMarker(p, quote.Prices, plotX, plotY, plotW, plotH, clr, lo, hi)
			} else {
				drawSecondPrices(p, quote.Prices, plotX, plotY, plotW, plotH, clr, lo, hi, historySampleGap(quote.Interval))
			}
			a.inspectTrend(p, "crypto", quote, pickerRect{plotX, plotY, plotW, plotH}, lo, hi)
			p.text(formatCryptoPrice(hi), plotX+plotW+5, plotY-8, 68, 18, 10, muted, false, marketRight)
			p.text(formatCryptoPrice(lo), plotX+plotW+5, plotY+plotH-11, 68, 18, 10, muted, false, marketRight)
		}
		format := "01/02"
		if rng == "1S" {
			format = "15:04:05"
		} else if rng == "1D" {
			format = "15:04"
		}
		drawMarketTicks(p, selected, quote.Times, plotX, plotY+plotH, plotW, format)
	}
	legend := "價格 · MA5 · MA10"
	if quote.Interval != "" {
		legend = uiText(legend) + " · " + uiText("每") + " " + uiText(quote.Interval)
	}
	if rng == "1S" {
		legend = a.secondLegend(selected, quote)
	}
	p.text(legend, 21, h-119, w-42, 16, 10, muted, false, marketLeft)
	p.text(chartSourceText(selected, quote), 21, h-103, w-42, 16, 10, muted, false, marketLeft)
	drawMarketFooter(p, marketFooter(true, w, h), rng)
}

func (a *Application) drawCryptoResponsive(p *Canvas, c state.Config) {
	a.cryptoPointer.plot = pickerRect{}
	g := cryptoPanelLayout(p.W, p.H)
	panel := func(r pickerRect, color uintptr) { p.rounded(r.X, r.Y, r.W, r.H, 8, color) }
	draw := func(s string, r pickerRect, font int, color uintptr, strong bool, align uint32) {
		p.fitLabel(s, r, font, min(9, font), color, strong, align)
	}
	btn := func(r pickerRect, label string, active bool) { button(p, r.X, r.Y, r.W, r.H, label, active) }
	panel(g.search, cardAlt)
	btn(g.add, "＋ 搜尋", true)
	panel(g.quote, card)
	panel(g.stats, card)
	panel(g.watch, card)
	selected, rng := c.SelectedCryptoSymbol, c.CryptoChartRange
	base := strings.TrimSuffix(selected, ":CRYPTO")
	q, live := a.getChart(selected, rng), a.getQuote(selected)
	trade, historyPrice := displayTrade(live, q, true)
	now := time.Now()
	badge := market.MarketSession(selected, now, live)
	status := "24H 現貨"
	switch {
	case historyPrice:
		status = "24H 現貨 · 走勢樣本"
	case live.Err != nil && validMarketPrice(live.Price):
		status = "24H 現貨 · 上次報價"
	case live.Err != nil:
		status = "24H 現貨 · 暫不可用"
	case !badge.QuoteFresh:
		status = "24H 現貨 · 待更新"
	}
	draw(base+" / USD", g.title, 15, ink, true, DT_LEFT)
	if g.status.W < 140 {
		switch status {
		case "24H 現貨 · 上次報價":
			status = uiPick("上次報價", "上次报价", "Last quote", "前回の価格")
		case "24H 現貨 · 走勢樣本":
			status = uiPick("走勢樣本", "走势样本", "Chart sample", "チャート標本")
		case "24H 現貨 · 待更新":
			status = uiPick("待更新", "待更新", "Awaiting update", "更新待ち")
		case "24H 現貨 · 暫不可用":
			status = uiPick("暫不可用", "暂不可用", "Unavailable", "取得不可")
		}
	}
	draw(uiText(status), g.status, 11, ternaryColor(badge.QuoteFresh && !historyPrice, good, muted), true, DT_RIGHT)
	price, priceCol := "尚無報價", muted
	if validMarketPrice(trade.Price) {
		price, priceCol = "$"+formatCryptoPrice(trade.Price), ink
	}
	change, pct, hasChange := displayMarketChange(trade, true, historyPrice, now)
	draw(uiText(price), g.price, 24, priceCol, true, DT_LEFT)
	drawCryptoDelta(p, g.change, change, pct, hasChange, trade.Err != nil || !badge.QuoteFresh, g.change.W < 150)
	r := g.plot
	lo, hi, ok := marketPlotBounds(q.Prices, 0, 1e-10)
	if !ok {
		hint := "正在取得走勢資料"
		if q.Err != nil {
			hint = "走勢來源暫不可用"
		}
		p.text(hint, r.X, r.Y, r.W, r.H, 12, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	} else {
		for i := 0; i < 4; i++ {
			y := r.Y + i*r.H/3
			p.line(r.X, y, r.X+r.W, y, border, 1)
		}
		clr := ink
		if hasChange {
			clr = cryptoChangeColor(change)
		}
		if rng == "1S" {
			drawSecondPrices(p, q.Prices, r.X, r.Y, r.W, r.H, clr, lo, hi, historySampleGap(q.Interval))
		} else {
			drawMarketHistoryLine(p, cryptoObservedSMA(q.Prices, 5), r.X, r.Y, r.W, r.H, dRGB(255, 195, 89), lo, hi, 1)
			drawMarketHistoryLine(p, cryptoObservedSMA(q.Prices, 10), r.X, r.Y, r.W, r.H, teal, lo, hi, 1)
			drawMarketHistoryLine(p, q.Prices, r.X, r.Y, r.W, r.H, clr, lo, hi, 2)
			chartLatestMarker(p, q.Prices, r.X, r.Y, r.W, r.H, clr, lo, hi)
		}
		a.inspectTrend(p, "crypto", q, r, lo, hi)
		draw(formatCryptoPrice(hi), pickerRect{r.X + r.W + 4, r.Y - 7, 53, 15}, 10, muted, false, DT_RIGHT)
		draw(formatCryptoPrice(lo), pickerRect{r.X + r.W + 4, r.Y + r.H - 10, 53, 15}, 10, muted, false, DT_RIGHT)
	}
	format := "01/02"
	if rng == "1S" {
		format = "15:04:05"
	} else if rng == "1D" {
		format = "15:04"
	}
	drawMarketTicks(p, selected, q.Times, r.X, r.Y+r.H, r.W, format)
	drawMarketFooter(p, g.controls, rng)
	legend := "價格 · MA5 · MA10"
	if q.Interval != "" {
		legend = uiText(legend) + " · " + uiText("每") + " " + uiText(q.Interval)
	}
	if rng == "1S" {
		legend = a.secondLegend(selected, q)
	}
	draw(uiText(legend), g.legend, 10, muted, false, DT_LEFT)
	stamp := marketDisplayStamp(selected, trade, historyPrice)
	if trade.Source != "" {
		stamp = uiText(trade.Source) + " · " + stamp
	} else {
		stamp = chartSourceText(selected, q)
	}
	draw(stamp, g.source, 10, muted, false, DT_LEFT)
	stats := [4]string{
		uiText("買") + " " + displayOptionalNumber(live.Bid, true), uiText("賣") + " " + displayOptionalNumber(live.Ask, true),
		uiText("24h 高") + " " + displayOptionalNumber(live.High, true), uiText("24h 低") + " " + displayOptionalNumber(live.Low, true),
	}
	sx, sy, sw := g.stats.X+7, g.stats.Y+2, g.stats.W-14
	for i, s := range stats {
		draw(s, pickerRect{sx + (i%2)*sw/2, sy + (i/2)*15, sw/2 - 2, 15}, 11, muted, false, DT_LEFT)
	}
	vol := "24h 成交量 —"
	if validMarketPrice(live.Volume) {
		vol = fmt.Sprintf("24h 成交量 %.2f %s", live.Volume, base)
	}
	draw(uiText(vol), pickerRect{sx, sy + 31, sw, 16}, 11, muted, false, DT_LEFT)
	syms := splitSymbols(c.CryptoSymbols)
	pages := max(1, (len(syms)+1)/2)
	page := clamp(a.cryptoPage, 0, pages-1)
	draw(uiPick("自選幣種", "自选币种", "Watchlist", "ウォッチリスト"), g.watchTitle, 12, ink, true, DT_LEFT)
	for i, row := range g.rows {
		n := page*2 + i
		if n >= len(syms) {
			break
		}
		sym := syms[n]
		sel := sym == selected
		panel(row, ternaryColor(sel, purpleLow, cardAlt))
		nw := row.W * 43 / 100
		draw(strings.TrimSuffix(sym, ":CRYPTO")+" / USD", pickerRect{row.X + 6, row.Y, nw - 6, row.H}, 12, ink, sel, DT_LEFT)
		snap := a.getQuote(sym)
		label, col := "等待報價", muted
		if validMarketPrice(snap.Price) {
			label = "$" + formatCryptoPrice(snap.Price)
			if diff, _, ok := displayMarketChange(snap, true, false, now); ok {
				col = cryptoChangeColor(diff)
			}
			if snap.Err != nil {
				label, col = "上次 "+label, muted
			}
		} else if snap.Err != nil {
			label = "暫不可用"
		}
		draw(uiText(label), pickerRect{row.X + nw, row.Y, row.W - nw - 6, row.H}, 12, col, true, DT_RIGHT)
	}
	btn(g.prev, "‹", false)
	draw(fmt.Sprintf("%d / %d", page+1, pages), g.page, 11, muted, false, DT_CENTER)
	btn(g.next, "›", false)
	btn(g.remove, "移除選取", false)
	if query := strings.TrimSpace(windowText(a.cryptoEdit)); query != "" {
		matches := market.FindCrypto(query, len(g.suggestions))
		if len(matches) == 0 {
			panel(g.suggestions[0], cardAlt)
			p.text("搜尋交易對中 / 無符合代碼", g.suggestions[0].X+8, g.suggestions[0].Y, g.suggestions[0].W-16, g.suggestions[0].H, 12, muted, false, marketLeft)
		}
		for i, item := range matches {
			r := g.suggestions[i]
			panel(r, cardAlt)
			draw(item.Code+" / USD · "+market.LocalizedCryptoName(item, uiLanguage()), pickerRect{r.X + 8, r.Y, r.W - 16, r.H}, 12, ink, true, DT_LEFT)
		}
	}
}

func (a *Application) drawSystem(p *Canvas) {
	w, h := p.W, p.H
	drive := a.store.Snapshot().SystemDrive
	if drive == "" {
		drive = "C:"
	}
	a.sysMu.Lock()
	sys := a.sys
	a.sysMu.Unlock()
	type metric struct {
		title, val string
		ratio      float64
		col        uintptr
		available  bool
	}
	gpu := metric{title: "GPU", val: "—", col: purple, available: sys.GPUUtilAvailable}
	if gpu.available {
		gpu.val = fmt.Sprintf("%.0f%%", sys.GPUUtil)
		gpu.ratio = sys.GPUUtil / 100
	}
	vram := metric{title: "VRAM 已使用", val: "—", col: teal, available: sys.GPUMemoryAvailable}
	if vram.available {
		vram.val = fmt.Sprintf("%.2f GB", sys.GPUUsedGB)
		vram.ratio = 0
	}
	rows := []metric{
		{title: "CPU", val: fmt.Sprintf("%.0f%%", sys.CPU), ratio: sys.CPU / 100, col: purple, available: true},
		gpu,
		{title: "RAM", val: fmt.Sprintf("%.1f / %.1f GB", sys.MemoryUsedGB, sys.MemoryTotalGB), ratio: sys.MemoryUsedGB / math.Max(sys.MemoryTotalGB, 1), col: good, available: sys.MemoryTotalGB > 0},
		vram,
		{title: uiPick("磁碟 ", "磁盘 ", "Drive ", "ドライブ ") + drive + " ▾", val: fmt.Sprintf("%.0f%%", sys.DiskUsedPercent), ratio: sys.DiskUsedPercent / 100, col: teal, available: sys.DiskTotalGB > 0},
	}
	// The small dashboard is five complete rows. A wider/taller window
	// becomes a two-column dashboard, with no virtual scroll in either mode.
	if systemPanelIsSmall(w, h) {
		gap := 4
		rowH := (h - 74 - 4*gap) / 5
		for i, r := range rows {
			y := 66 + i*(rowH+gap)
			p.rounded(13, y, w-26, rowH, 8, card)
			labelW := (w - 48) / 2
			p.text(r.title, 21, y+2, labelW, rowH-8, 12, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
			p.text(r.val, 21+labelW, y+2, labelW, rowH-8, 12, muted, true, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
			if r.available && r.ratio > 0 {
				bar(p, 21, y+rowH-7, w-42, 4, r.ratio, r.col)
			}
		}
		return
	}
	network := "—"
	if sys.NetworkMs > 0 {
		network = fmt.Sprintf("%d ms", sys.NetworkMs)
	}
	rows = append(rows,
		metric{title: "網路 RTT · 外部", val: network, col: good, available: sys.NetworkMs > 0},
		metric{title: "磁碟可用", val: fmt.Sprintf("%.1f / %.1f GB", sys.DiskFreeGB, sys.DiskTotalGB), ratio: sys.DiskFreeGB / math.Max(sys.DiskTotalGB, 1), col: teal, available: sys.DiskTotalGB > 0},
		metric{title: "記憶體可用", val: fmt.Sprintf("%.1f GB", math.Max(0, sys.MemoryTotalGB-sys.MemoryUsedGB)), ratio: math.Max(0, sys.MemoryTotalGB-sys.MemoryUsedGB) / math.Max(sys.MemoryTotalGB, 1), col: good, available: sys.MemoryTotalGB > 0},
	)
	gap := 8
	colW := (w - 34 - gap) / 2
	rowH := (h - 77 - 3*gap) / 4
	for i, r := range rows {
		col, row := i%2, i/2
		x := 13 + col*(colW+gap)
		y := 66 + row*(rowH+gap)
		cardW := colW
		p.rounded(x, y, cardW, rowH, 9, card)
		p.text(r.title, x+10, y+5, cardW-20, 23, 12, muted, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		p.text(r.val, x+10, y+rowH/2-13, cardW-20, 28, 17, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		if r.available && r.ratio > 0 {
			bar(p, x+10, y+rowH-14, cardW-20, 5, r.ratio, r.col)
		}
	}
}
func (a *Application) gameFPSPending() bool {
	if a.gameTargetPID == 0 || a.liveGameFPS() || a.fpsServiceUnavailable() {
		return false
	}
	age := time.Since(a.gameTargetSince)
	return !a.gameTargetSince.IsZero() && age >= 0 && age < 4*time.Second &&
		(a.fpsSetup == fpsChecking || (a.pmFPSWorker != nil && a.pmFPSWorker.pid == a.gameTargetPID) || !a.presentMonPermissionDenied())
}
func (a *Application) gameLiteFPSValue() string {
	if v := a.liveFPSSnapshot(); v.Active {
		return gamingFPSReadout(v.FPS)
	}
	if a.gameTargetPID == 0 {
		return uiPick("未辨識", "未识别", "No game", "ゲームなし")
	}
	if a.gameFPSPending() {
		return uiPick("擷取中", "捕获中", "Reading", "取得中")
	}
	if a.fpsServiceUnavailable() {
		return uiPick("擷取失敗", "捕获失败", "Unavailable", "取得不可")
	}
	return uiPick("無資料", "无数据", "No data", "データなし")
}
func (a *Application) gameLiteMetricValues() [4]string {
	a.sysMu.Lock()
	s := a.sys
	a.sysMu.Unlock()
	fps := a.gameLiteFPSValue()
	ping, general := a.gamingLatencyReadout(s)
	if general {
		ping = uiPick("一般 ", "一般 ", "Net ", "一般 ") + ping
	}
	if ping == "—" {
		switch a.gameConnectionState() {
		case "尚未辨識遊戲":
			ping = uiPick("未開遊戲", "未开游戏", "No game", "ゲームなし")
		case "正在查看連線":
			ping = uiPick("檢查中", "检查中", "Checking", "確認中")
		case "無 TCP 連線":
			ping = uiPick("無連線", "无连接", "No TCP", "接続なし")
		default:
			ping = uiPick("無資料", "无数据", "No data", "データなし")
		}
	}
	gpu := uiPick("無資料", "无数据", "No data", "データなし")
	if s.GPUUtilAvailable {
		gpu = fmt.Sprintf("%.0f%%", s.GPUUtil)
	}
	vram := uiPick("無資料", "无数据", "No data", "データなし")
	if s.GPUMemoryAvailable {
		vram = fmt.Sprintf("%.1f GB", s.GPUUsedGB)
	}
	return [4]string{fps, ping, gpu, vram}
}

func (a *Application) drawGamingLite(p *Canvas) {
	w, h := p.W, p.H
	values := a.gameLiteMetricValues()
	labels := [...]string{"FPS", uiPick("網路延遲", "网络延迟", "Latency", "通信遅延"), "GPU", "VRAM"}
	for i, r := range gamingStatsRects(w) {
		materialPlate(p, pickerRect{r.X, r.Y, r.W, r.H}, cardAlt)
		p.text(labels[i], r.X+3, r.Y+1, r.W-6, 12, 9, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)

		p.rawText(values[i], r.X+3, r.Y+12, r.W-6, 15, 12, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	a.drawGamingLiveChart(p, gamingLiteTrendRect(w, h), time.Now(), true)
	r := gamingLiteVolumeRect(w, h)
	p.rounded(r.X, r.Y, r.W, r.H, 8, cardAlt)
	label := "音量 —"
	if a.audioVolumeAvailable {
		label = fmt.Sprintf("音量 %d%%", a.audioVolumePercent)
	}
	p.text(label, r.X+7, r.Y, 68, r.H, 11, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	trackX, trackW := r.X+80, r.W-91
	p.rounded(trackX, r.Y+11, trackW, 5, 3, border)
	if a.audioVolumeAvailable && a.audioVolumeSteps > 1 {
		fill := int(float64(trackW-1) * float64(a.audioVolumeStep) / float64(a.audioVolumeSteps-1))
		p.rounded(trackX, r.Y+11, fill, 5, 3, purple)
		p.circle(trackX+fill, r.Y+13, 6, ink)
	}

}
func (a *Application) drawWeather(p *Canvas, c state.Config) {
	w, h := p.W, p.H
	a.weatherMu.Lock()
	s := a.weather
	a.weatherMu.Unlock()
	p.text("全球城市、郵遞區號或座標", 20, 64, w-40, 18, 12, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.rounded(17, 80, w-133, 33, 8, cardAlt)
	button(p, w-105, 80, 89, 33, "↻ 查詢", true)
	if c.WeatherQuery == "" && len(a.weatherSuggestions) == 0 {
		p.rounded(17, 122, w-34, 65, 12, card)
		p.fitLabel(uiPick("先輸入你的城市", "先输入你的城市", "Enter a city to get started", "まず都市名を入力"), pickerRect{29, 129, w - 58, 38}, 14, 9, ink, true, DT_LEFT)
		return
	}
	if len(a.weatherSuggestions) > 0 {
		p.text("選擇下方地點以查看天氣", 20, 317, w-40, 26, 12, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		return
	}
	if s.Updated.IsZero() || s.Err == nil && (s.Location != c.WeatherQuery || c.WeatherPlaceName == c.WeatherQuery && (s.Latitude != c.WeatherLatitude || s.Longitude != c.WeatherLongitude)) {
		p.rounded(17, 122, w-34, 66, 12, card)
		status := "正在讀取天氣…"
		if s.Err != nil {
			status = "天氣讀取失敗，點擊查詢重試"
		}
		p.text(status, 29, 130, w-58, 28, 14, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		if s.Err != nil {
			p.text(s.Err.Error(), 29, 157, w-58, 23, 11, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		}
		return // only weather section exits; combined view ALWAYS draws news below
	}
	squeeze := 0
	if h < 735 {
		squeeze = 29
	}
	p.rounded(17, 122, w-34, 112-squeeze, 12, card)
	place := weather.DisplayName(s.Location, c.Language)
	if s.Err != nil && s.PlaceLabel != "" {
		place = s.PlaceLabel
	}
	p.rawText(place+" · "+uiText(weather.Description(s.Code)), 31, 127, w-63, 23, 15, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	tempY, tempH, tempSize, ageY := 151, 53, 38, 207
	if squeeze > 0 {
		tempH, tempSize, ageY = 33, 29, 184
	}
	p.text(fmt.Sprintf("%.1f°C", s.Temperature), 29, tempY, w/2-30, tempH, tempSize, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	feels := "體感 —"
	if s.HasApparent {
		feels = fmt.Sprintf("體感 %.1f°", s.Apparent)
	}
	p.text(feels, w/2, tempY, w/2-30, tempH, 15, purple, true, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	when := strings.ReplaceAll(s.SourceTime, "T", " ")
	// MET reports UTC when the geocoder did not supply a trustworthy location zone.
	if s.Timezone == "UTC" || s.Timezone == "GMT" {
		when += " UTC"
	}
	ageLine := s.Source + " · " + uiText("資料") + " " + when
	if s.Err != nil {
		ageLine = uiText("連線失敗 · 上次成功 ") + when
	}
	p.rawText(ageLine, 31, ageY, w-55, 18, 11, subtle, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	metric := func(available bool, pattern string, value float64) string {
		if !available {
			return "—"
		}
		return fmt.Sprintf(pattern, value)
	}
	metrics := []struct{ label, val string }{{"濕度", metric(s.HasHumidity, "%.0f%%", s.Humidity)}, {"風速", metric(s.HasWind, "%.1f km/h", s.Wind)}, {"降雨量", metric(s.HasPrecipitation, "%.1f mm", s.Precipitation)}, {"氣壓", metric(s.HasPressure, "%.0f hPa", s.Pressure)}, {"露點", metric(s.HasDewPoint, "%.1f°C", s.DewPoint)}, {"能見度", metric(s.HasVisibility, "%.1f km", s.Visibility/1000)}}
	for i, m := range metrics {
		col, row := i%2, i/2
		x := 18 + col*(w-30)/2
		step := 29 - squeeze/5
		y := 241 - squeeze + row*step
		p.rounded(x, y, (w-38)/2, step-2, 6, cardAlt)
		p.text(m.label, x+8, y, (w-38)/4, step-2, 11, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		p.text(m.val, x+((w-38)/4)-5, y, (w-38)/4, step-2, 12, ink, true, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
	}
	layout := standaloneWeatherLayout(h)
	a.drawWeatherTrend(p, layout.HourlyTop, w, layout.DailyTitle, s)
	if h > 520 {
		p.rounded(17, layout.DailyTitle-2, w-34, 165, 11, cardAlt)
		p.text("未來五日預報", 28, layout.DailyTitle+2, w-56, 25, 14, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		rows := min(5, len(s.Daily))
		for i := 0; i < rows; i++ {
			dy := layout.DailyTop + i*25
			if dy > layout.WeatherHeight-23 {
				break
			}
			if i > 0 {
				p.line(28, dy-2, w-28, dy-2, border, 1)
			}
			v := s.Daily[i]
			day := v.Date
			if len(day) > 5 {
				day = day[5:]
			}
			if w < 430 {
				p.text(day, 28, dy, 49, 23, 12, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
				p.text(weather.Description(v.Code), 79, dy, 74, 23, 12, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
				p.text(fmt.Sprintf("%.0f°/%.0f°", v.Max, v.Min), w-153, dy, 83, 23, 12, ink, true, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
				rainLabel := "—"
				if v.RainProbability >= 0 {
					rainLabel = fmt.Sprintf("%.0f%%", v.RainProbability)
				} else if v.RainMM >= 0 {
					rainLabel = fmt.Sprintf("%.1fmm", v.RainMM)
				}
				p.text(rainLabel, w-72, dy, 48, 23, 11, teal, false, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
			} else {
				p.text(day, 29, dy, 54, 23, 12, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
				p.text(weather.Description(v.Code), 87, dy, 87, 23, 12, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
				p.text(fmt.Sprintf("%.0f° / %.0f°", v.Max, v.Min), w-222, dy, 107, 23, 13, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
				rainLabel := "雨 —"
				if v.RainProbability >= 0 {
					rainLabel = fmt.Sprintf("雨 %.0f%%", v.RainProbability)
				} else if v.RainMM >= 0 {
					rainLabel = fmt.Sprintf("雨 %.1f mm", v.RainMM)
				}
				p.text(rainLabel, w-113, dy, 84, 23, 12, teal, false, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
			}
		}
	}
	if h > 575 {
		p.rawText(s.Source+" · "+uiText("預報取得時間")+" "+s.Updated.Local().Format("15:04"), 23, min(h-21, layout.DailyTop+5*25+11), w-46, 20, 11, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	}
}

// A restrained graph shows the provider's actual temperature samples.
// Precipitation stays in its labelled daily values rather than filling the
// graph below the temperature line with bars on a different scale.
func (a *Application) drawWeatherTrend(p *Canvas, top, width, bottom int, s weather.Snapshot) {
	p.text("未來 12 小時 · 氣溫趨勢", 20, top-21, width-40, 20, 13, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	chartY := top + 3
	chartH := bottom - chartY - 17
	if chartH < 78 {
		chartH = 78
	}
	p.rounded(17, chartY, width-34, chartH, 10, card)
	n := len(s.Hourly)
	if n < 2 {
		p.text("暫無逐時預報", 27, chartY+12, width-54, 30, 13, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		return
	}
	minTemp, maxTemp := s.Hourly[0].Temperature, s.Hourly[0].Temperature
	for _, v := range s.Hourly {
		minTemp = math.Min(minTemp, v.Temperature)
		maxTemp = math.Max(maxTemp, v.Temperature)
	}
	minTemp -= 1.5
	maxTemp += 1.5
	span := math.Max(2, maxTemp-minTemp)
	chartLeft := 45
	chartRight := width - 33
	chartTop := chartY + 25
	// Two staggered label rows fit every hourly sample, including at the
	// minimum weather width, without collisions or a hidden time axis.
	chartBottom := chartY + chartH - 43
	if chartBottom-chartTop < 32 {
		return
	}
	for i := 0; i <= 2; i++ {
		gy := chartTop + (chartBottom-chartTop)*i/2
		p.line(chartLeft, gy, chartRight, gy, border, 1)
		tick := maxTemp - span*float64(i)/2
		p.text(fmt.Sprintf("%.0f°", tick), 19, gy-9, 29, 17, 10, muted, false, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
	}
	if chartRight-chartLeft < 45 {
		return
	}
	lastX, lastY := 0, 0
	for i, v := range s.Hourly {
		x := chartLeft + i*(chartRight-chartLeft)/max(1, n-1)
		y := chartBottom - int((v.Temperature-minTemp)/span*float64(chartBottom-chartTop))
		if i > 0 {
			p.line(lastX, lastY, x, y, teal, 2)
		}
		p.circle(x, y, 2, teal)
		clock := v.Time
		if len(clock) >= 16 {
			clock = clock[11:16]
		}
		labelY := chartBottom + 3 + (i%2)*18
		p.line(x, chartBottom, x, chartBottom+3, border, 1)
		p.text(clock, x-23, labelY, 46, 16, 9, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		lastX, lastY = x, y
	}
}

func (a *Application) drawNews(p *Canvas, c state.Config) {
	w, h := p.W, p.H
	// Fixed search and refresh controls; cards below use one consistent
	// viewport/row geometry with click and wheel handling.
	p.rounded(16, 78, max(52, w-128), 35, 8, cardAlt)
	button(p, w-105, 78, 88, 35, "↻ 更新", true)
	for i, query := range newsPresetQueries {
		r := newsTopicRect(w, i)
		comicButton(p, r.X, r.Y, r.W, r.H, query, c.NewsQuery == query, 11)
	}
	for i, region := range newsRegionCodes {
		r := newsRegionRect(w, i)
		active := c.NewsRegion == region
		if region == "*" {
			for _, code := range newsExtraRegionCodes {
				active = active || c.NewsRegion == code
			}
		}
		comicButton(p, r.X, r.Y, r.W, r.H, newsRegionName(region), active, 10)
	}
	a.newsMu.Lock()
	snap := a.newsSnapshot
	hero := a.newsHero
	a.newsMu.Unlock()
	if snap.Err != nil && len(snap.Items) == 0 {
		p.rounded(16, newsListTop, w-32, 82, 10, cardAlt)
		p.text("更新失敗", 26, newsListTop+4, w-52, 29, 14, red, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		p.text(snap.Err.Error(), 26, newsListTop+34, w-52, 35, 11, muted, false, DT_LEFT|DT_END_ELLIPSIS)
		return
	}
	if len(snap.Items) == 0 {
		p.text("正在取得新聞…", 19, newsListTop+5, w-38, 30, 14, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		return
	}
	stamp := ""
	if !snap.Updated.IsZero() {
		stamp = snap.Updated.Local().Format("15:04")
	}
	p.text(fmt.Sprintf("%s版 · %d 則 · 更新 %s", uiText(newsRegionName(snap.Region)), len(snap.Items), stamp), 20, 173, w-40, 18, 11, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	visible := newsVisibleRows(h)
	a.newsOffset = clamp(a.newsOffset, 0, max(0, len(snap.Items)-visible))
	for i := 0; i < visible && a.newsOffset+i < len(snap.Items); i++ {
		item := snap.Items[a.newsOffset+i]
		title, source := news.HeadlineParts(item.Title)
		y := newsListTop + i*newsRowStep
		p.rounded(16, y, w-32, newsCardHeight, 10, cardAlt)
		p.rounded(16, y, 4, newsCardHeight, 2, purple)
		textX := 29
		if a.newsOffset+i == 0 && hero.W > 0 {
			paintNewsThumbnail(p, hero, 23, y+5, 74, 59)
			textX = 106
		}
		if a.newsOffset+i == 0 {
			p.text("頭條", textX, y+3, 38, 15, 10, purple, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		}
		p.rawText(title, textX, y+16, w-textX-24, 31, 13, ink, true, DT_LEFT|0x10|DT_END_ELLIPSIS)
		if source != "" {
			p.rawText(source, textX, y+47, max(48, w-textX-124), 16, 10, purple, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		}
		if !item.Published.IsZero() {
			p.text(item.Published.Local().Format("01/02 15:04"), w-114, y+45, 89, 16, 10, muted, false, DT_RIGHT|DT_VCENTER|DT_SINGLELINE)
		}
	}
	if len(snap.Items) > visible {
		button(p, 17, h-39, 51, 27, "‹", false)
		p.text(fmt.Sprintf("%d–%d / %d", a.newsOffset+1, min(len(snap.Items), a.newsOffset+visible), len(snap.Items)), 76, h-39, w-152, 27, 11, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		button(p, w-68, h-39, 51, 27, "›", false)
	}
}

func (a *Application) drawCleaner(p *Canvas) {
	w, h := p.W, p.H
	g := makeCleanerGeometry(w, h)
	a.sysMu.Lock()
	disk := a.sys.DiskUsedPercent
	a.sysMu.Unlock()
	c := a.store.Snapshot()
	a.cleanMu.Lock()
	plan, err, busy, lastN, lastBytes := a.cleanPlan, a.cleanErr, a.cleanBusy, a.cleanLastCount, a.cleanLastBytes
	a.cleanMu.Unlock()
	if c.TempCleanLast != "" {
		lastN, lastBytes = c.TempCleanLastCount, c.TempCleanLastBytes
	}
	p.text("使用者暫存檔", 19, 69, w-38, 29, 17, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	p.rounded(g.Summary.X, g.Summary.Y, g.Summary.W, g.Summary.H, 10, card)
	if busy {
		p.text("正在掃描或清理…", 28, 111, w-56, 31, 18, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		frame := int(time.Now().UnixMilli()/180) % 8
		for i := 0; i < 8; i++ {
			p.rounded(29+i*20, 143, 13, 5, 3, ternaryColor(i == frame, purple, border))
		}
	} else if err != nil {
		p.text("無法掃描暫存檔", 28, 111, w-56, 36, 19, red, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	} else if !plan.ScannedAt.IsZero() {
		if len(plan.Files) == 0 {
			p.text("掃描完成 · 沒有可清理檔案", 28, 111, w-56, 36, 17, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		} else {
			p.text(fmt.Sprintf("可清理 %d 個 · %s", len(plan.Files), cleanupSizeLabel(plan.Bytes)), 28, 111, w-56, 36, 19, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		}
	} else {
		p.text(fmt.Sprintf("實際刪除 %d 個 · %s", lastN, cleanupSizeLabel(lastBytes)), 28, 111, w-56, 36, 18, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	}
	last := "尚未執行清理"
	if at, e := time.Parse(time.RFC3339, c.TempCleanLast); e == nil {
		last = "最後執行 " + at.Local().Format("01/02 15:04")
	}
	if !plan.ScannedAt.IsZero() {
		last = "掃描於 " + plan.ScannedAt.Local().Format("15:04")
	}
	if len(plan.Files) > 0 {
		last = "範例 " + filepath.Base(plan.Files[0].Path) + " · 點擊查看候選清單"
	}
	p.text(fmt.Sprintf("僅 TEMP 的 .tmp/.temp，保留 %d 天 · %s", c.TempCleanDays, last), 28, 148, w-56, 24, 11, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	if h > 235 {
		bar(p, 26, g.BarY, w-52, 8, disk/100, purple)
	}
	button(p, g.Scan.X, g.Scan.Y, g.Scan.W, g.Scan.H, ternary(busy, "處理中…", "重新掃描"), false)
	ready := !busy && err == nil && len(plan.Files) > 0
	button(p, g.Confirm.X, g.Confirm.Y, g.Confirm.W, g.Confirm.H, ternary(ready, "確認清理", "沒有可清理檔"), ready)
	button(p, g.Automatic.X, g.Automatic.Y, g.Automatic.W, g.Automatic.H, ternary(c.AutoTempCleanupOptIn, "每日清理：開", "每日清理：關"), c.AutoTempCleanupOptIn)
}

// Compact independent quick control. Full tool cards belong only to the
// large picker; the original screenshot shows a small desktop control panel.
func (a *Application) drawDock(p *Canvas, c state.Config) {
	g := makeDockGeometry(p.W)
	for i, r := range g.Actions {
		comicButton(p, r.X, r.Y, r.W, r.H, dockActionLabels[i], i == 1, 12)
	}
	if a.dockKeyboardActive && a.dockKeyboardIndex >= 0 && a.dockKeyboardIndex < len(g.Actions) {
		r := g.Actions[a.dockKeyboardIndex]
		p.focusRect(r.X, r.Y, r.W, r.H, 2, ink)
	}
}

// A real WebView2 child window paints its own website content. GDI only
// draws an actionable fallback when the browser runtime is unavailable.
func (a *Application) drawWeb(p *Canvas, c state.Config, id string) {
	w, h := p.W, p.H
	v := a.webViews[id]
	if v != nil && v.controller != 0 && v.errorText == "" {
		// Bounds and visibility come exclusively from the parent widget HWND.
		return
	}
	p.rounded(12, 66, w-24, max(65, h-81), 10, cardAlt)
	status := a.webviewMessage(id)
	if status == "" {
		status = "正在開啟網頁…"
	}
	p.text(status, 25, 92, w-50, 72, 15, ink, true, DT_CENTER|0x10)
	if h < 230 {
		return
	}
	if missingWebLoader(v) || (v != nil && strings.Contains(v.errorText, "元件安裝失敗")) {
		button(p, 24, 183, w-48, 41, "安裝 WebView2 元件", true)
	} else if v != nil && v.errorText != "" {
		button(p, 24, 183, w-48, 41, "重試", true)
	}
}
