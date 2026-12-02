package main

import "strings"

type keyKind uint8

const (
	keyPlain keyKind = iota
	keySelect
	keyClear
	keyLaunch
	keyTheme
	keyClose
	keyExit
	keyMimi
	keyMimiHide
	keyReset
	key75
	key100
	key125
	key150
	keyMarket
	keyWork
	keyGame
	keyMinimal
	keyAdd
	keySave
	keyPlay
	keyPause
	keyExpand
	keySearch
	keyPrev
	keyNext
	keyMinimize
	keySettings
	keyLayer
	keyIndex
	keyDate
	keyFontUp
	keyFontDown
	keySound
	keyReport
	keyTarget
	keyBroom
	keyQuiet
	keyFlag
	keyLink
)

func studioKeyKind(s string) keyKind {
	s = strings.TrimSpace(s)
	if len([]rune(s)) > 1 {
		s = strings.TrimLeft(s, "＋－↻ ")
	}
	switch s {
	case "全選", "全選工具":
		return keySelect
	case "清除", "取消全選", "清空", "刪除", "取消", "全部關閉":
		return keyClear
	case "×", "✕", "X", "關閉":
		return keyClose
	case "75%":
		return key75
	case "100%":
		return key100
	case "125%":
		return key125
	case "150%":
		return key150
	case "市場模式":
		return keyMarket
	case "工作模式":
		return keyWork
	case "遊戲模式":
		return keyGame
	case "極簡模式":
		return keyMinimal
	case "‹", "←", "◀", "上一頁", "上一月", "上個月", "返回面板":
		return keyPrev
	case "›", "→", "▶", "下一頁", "下一月", "下個月":
		return keyNext
	case "+", "＋":
		return keyAdd
	case "－", "—", "─", "_", "縮小", "最小化":
		return keyMinimize
	case "展開", "全部放大", "詳情", "詳細", "小面板", "裝置詳情":
		return keyExpand
	case "齒輪", "設定", "⚙":
		return keySettings
	}
	switch {
	case strings.Contains(s, "並結束"):
		return keyExit
	case strings.HasPrefix(s, "開啟已選"), strings.HasPrefix(s, "啟動"), strings.HasPrefix(s, "選擇小工具"):
		return keyLaunch
	case strings.Contains(s, "主題"), strings.Contains(s, "背景"), strings.Contains(s, "輸出"), strings.Contains(s, "麥克風"), strings.Contains(s, "音效"):
		return keyTheme
	case strings.HasPrefix(s, "召喚咪咪"):
		return keyMimi
	case strings.HasPrefix(s, "收起咪咪"):
		return keyMimiHide
	case strings.HasPrefix(s, "恢復"), strings.HasPrefix(s, "重設"), strings.HasPrefix(s, "復原"), strings.HasPrefix(s, "重新掃描"), strings.HasPrefix(s, "更新"), strings.HasPrefix(s, "回今天"):
		return keyReset
	case strings.HasPrefix(s, "新增"), strings.HasPrefix(s, "加入"), strings.HasPrefix(s, "建立"):
		return keyAdd
	case strings.HasPrefix(s, "套用"), strings.HasPrefix(s, "儲存"), strings.HasPrefix(s, "完成"), strings.HasPrefix(s, "送出"), strings.HasPrefix(s, "標註"), strings.HasPrefix(s, "確認清理"):
		return keySave
	case strings.HasPrefix(s, "開始"), strings.HasPrefix(s, "繼續"), strings.HasPrefix(s, "播放"):
		return keyPlay
	case strings.HasPrefix(s, "暫停"), strings.HasPrefix(s, "停止"):
		return keyPause
	case strings.HasPrefix(s, "移除"):
		return keyClear
	case strings.HasPrefix(s, "搜尋"), strings.HasPrefix(s, "查找"), strings.HasPrefix(s, "查詢"), strings.HasPrefix(s, "檢測"), strings.HasPrefix(s, "重新檢測"):
		return keySearch
	}
	return keyPlain
}
func (k keyKind) scale() int {
	if k >= key75 && k <= key150 {
		return int(k-key75) + 1
	}
	return 0
}
func (k keyKind) glyphOnly(label string) bool {
	return len([]rune(strings.TrimSpace(label))) == 1 && (k == keyClose || k == keyPrev || k == keyNext || k == keyMinimize || k == keyAdd || k == keySettings || k == keyExpand)
}
func keyWidthEstimate(label string, size int) int {
	w := 0
	for _, c := range label {
		if c == ' ' {
			w += size / 3
		} else if c < 128 {
			w += (size*6 + 9) / 10
		} else {
			w += size
		}
	}
	return w
}
