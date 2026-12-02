package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"strings"
)

type toolMark uint8

const (
	toolNone toolMark = iota
	toolDock
	toolClock
	toolCrypto
	toolWeather
	toolNews
	toolSystem
	toolGaming
	toolController
	toolCleaner
	toolTodo
	toolNote
	toolFocus
	toolCalendar
	toolDnd
	toolStocks
	toolMarket
	toolReport
	toolWeb
	toolWorkbench
	toolYouTube
)

type toolDesign struct {
	mark     toolMark
	subtitle string
	brand    uint32
}

var toolDesigns = map[string]toolDesign{
	"dock":                {toolDock, "控制台 · CONTROL", 0x9DAEFF},
	"clock":               {toolClock, "鐘面刻度 · TIME", 0xFFC982},
	"crypto":              {toolCrypto, "幣圈快照 · CRYPTO", 0xFFD276},
	"weather":             {toolWeather, "天氣圖層 · WEATHER", 0x75D9F6},
	"news":                {toolNews, "報刊索引 · NEWS", 0xFF9A84},
	"system":              {toolSystem, "電路監測 · SYSTEM", 0x80EBC2},
	"gaming":              {toolGaming, "賽道儀表 · FPS", 0xBEA1FF},
	"cleaner":             {toolCleaner, "掃描工作台 · CLEAN", 0xA6DFAF},
	"workbench":           {toolWorkbench, "ECO · LIVE", 0x5ACDA8},
	"todo":                {toolTodo, "打勾清單 · TODO", 0xA9D8F5},
	"note":                {toolNote, "線裝筆記 · NOTE", 0xFFBCAD},
	"focus":               {toolFocus, "專注沙漏 · FOCUS", 0xF69BAC},
	"calendar":            {toolCalendar, "月曆方格 · CALENDAR", 0xFBA6BB},
	"dnd":                 {toolDnd, "靜音月相 · QUIET", 0xADA6ED},
	"stocks":              {toolStocks, "交易圖板 · STOCK", 0x7DDEC9},
	"market":              {toolMarket, "指數刻度 · INDEX", 0x81CCE8},
	"report":              {toolReport, "效能摘要 · REPORT", 0xE8BA85},
	"web_add":             {toolWeb, "網頁視窗 · WEB", 0x9CCEF8},
	state.YouTubeWidgetID: {toolYouTube, "YouTube", 0xFAA4AC},
}

func widgetDesign(id string) toolDesign {
	if d, ok := toolDesigns[id]; ok {
		return d
	}
	if state.IsWebID(id) {
		return toolDesigns["web_add"]
	}
	return toolDesign{}
}
func toolKeyKind(mark toolMark, label string) keyKind {
	k := studioKeyKind(label)
	switch label {
	case "選擇小工具":
		if mark == toolDock {
			return keySelect
		}
	case "勾選完成":
		return keySave
	case "下一檔", "下一幣種", "下一則":
		return keyNext
	case "↑", "↓", "◇", "頂", "跟", "無":
		return keyLayer
	case "−":
		return keyMinimize
	case "展":
		return keyExpand
	case "股票":
		return keyMarket
	case "市場指數":
		return keyIndex
	case "日期", "回今天":
		return keyDate
	case "A−":
		return keyFontDown
	case "A+":
		return keyFontUp
	case "開啟", "沒有可清理檔", "處理中…":
		return keyPlain
	}
	switch mark {
	case toolClock, toolFocus:
		if strings.Contains(label, "音") {
			return keySound
		}
		if strings.Contains(label, "預設") || strings.Contains(label, "鬧鐘") {
			return keyDate
		}
	case toolGaming:
		if strings.Contains(label, "報告") {
			return keyReport
		}
		if strings.Contains(label, "前景") || strings.Contains(label, "手動") || strings.Contains(label, "選擇") {
			return keyTarget
		}
	case toolController, toolSystem:
		if strings.Contains(label, "裝置") || strings.Contains(label, "軸") {
			return keyTarget
		}
	case toolCleaner:
		if k != keyClear && (strings.Contains(label, "清理") || strings.Contains(label, "掃描")) {
			return keyBroom
		}
	case toolDnd:
		if strings.Contains(label, "勿擾") {
			return keyQuiet
		}
	case toolWeather:
		if strings.Contains(label, "地點") || strings.Contains(label, "城市") {
			return keyTarget
		}
	case toolNews:
		if strings.Contains(label, "來源") || strings.Contains(label, "新聞") {
			return keyReport
		}
	case toolTodo:
		if strings.Contains(label, "優先") {
			return keyFlag
		}
	case toolWeb:
		if strings.Contains(label, "連結") {
			return keyLink
		}
	}
	return k
}
