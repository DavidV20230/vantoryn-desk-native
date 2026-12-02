package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/news"
	"strings"
)

// Compact but readable rows, synchronized between drawing, scroll wheel and
// hit testing. The native title/search bar remains fixed at the top.
const (
	newsListTop    = 196
	newsRowStep    = 75
	newsCardHeight = 69
	newsFooter     = 46
)

var newsPresetQueries = news.Presets

func newsVisibleRows(height int) int {
	rows := (height - newsListTop - newsFooter) / newsRowStep
	if rows < 1 {
		return 1
	}
	return rows
}
func newsRowAt(y, height int) int {
	if y < newsListTop || y >= height-newsFooter {
		return -1
	}
	index := (y - newsListTop) / newsRowStep
	if index < 0 || index >= newsVisibleRows(height) {
		return -1
	}
	if (y-newsListTop)%newsRowStep >= newsCardHeight {
		return -1
	}
	return index
}

var newsRegionCodes = []string{"", "TW", "US", "JP", "CN", "*"}
var newsExtraRegionCodes = []string{"GB", "CA", "AU", "FR", "DE", "KR"}

func newsRegionName(code string) string {
	switch code {
	case "TW":
		return "台灣"
	case "US":
		return "美國"
	case "JP":
		return "日本"
	case "CN":
		return "中國"
	case "*":
		return uiPick("更多", "更多", "More", "ほか")
	case "GB":
		return uiPick("英國", "英国", "United Kingdom", "イギリス")
	case "CA":
		return uiPick("加拿大", "加拿大", "Canada", "カナダ")
	case "AU":
		return uiPick("澳洲", "澳大利亚", "Australia", "オーストラリア")
	case "FR":
		return uiPick("法國", "法国", "France", "フランス")
	case "DE":
		return uiPick("德國", "德国", "Germany", "ドイツ")
	case "KR":
		return uiPick("韓國", "韩国", "South Korea", "韓国")
	default:
		return "自動"
	}
}

func newsTopicRect(w, i int) pickerRect {
	return newsChipRect(w, i, len(newsPresetQueries), 117, 27)
}
func newsRegionRect(w, i int) pickerRect {
	return newsChipRect(w, i, len(newsRegionCodes), 149, 22)
}
func newsChipRect(w, i, n, y, h int) pickerRect {
	const margin, gap = 16, 4
	inner := w - 2*margin + gap
	x := margin + i*inner/n
	end := margin + (i+1)*inner/n - gap
	return pickerRect{x, y, end - x, h}
}

func newsQueryDisplay(s string) string {
	for _, p := range newsPresetQueries {
		if p == s {
			return uiText(s)
		}
	}
	return s
}
func newsQueryFromEdit(s, existing string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return news.Headlines
	}
	if s == newsQueryDisplay(existing) {
		return existing
	}
	for _, p := range newsPresetQueries {
		if s == uiText(p) {
			return p
		}
	}
	return s
}
