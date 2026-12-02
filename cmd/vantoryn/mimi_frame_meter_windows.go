//go:build windows

package main

import (
	"fmt"
	"time"
)

type mimiFrameMeter struct {
	first, last    time.Time
	samples, swaps int
	maxGap         time.Duration
}

func (m *mimiFrameMeter) record(now time.Time, cel int, changed bool) {
	if cel < 0 || (!m.last.IsZero() && !now.After(m.last)) {
		return
	}
	if m.first.IsZero() {
		m.first = now
	} else if gap := now.Sub(m.last); gap > m.maxGap {
		m.maxGap = gap
	}
	m.last = now
	m.samples++
	if changed {
		m.swaps++
	}
}
func (m *mimiFrameMeter) rate() float64 {
	if m.samples < 2 || !m.last.After(m.first) {
		return 0
	}
	return float64(m.samples-1) / m.last.Sub(m.first).Seconds()
}
func (m *mimiFrameMeter) label() string {
	if m.samples < 2 {
		return ""
	}
	return fmt.Sprintf(uiPick("上一動作：更新 %.1f FPS・換圖 %d 次・最大間隔 %.0f ms", "上一动作：更新 %.1f FPS・换图 %d 次・最大间隔 %.0f ms", "Last action: %.1f FPS updates | %d pose changes | %.0f ms longest gap", "直前：更新 %.1f FPS・描画切替 %d 回・最長 %.0f ms"), m.rate(), m.swaps, float64(m.maxGap)/float64(time.Millisecond))
}
