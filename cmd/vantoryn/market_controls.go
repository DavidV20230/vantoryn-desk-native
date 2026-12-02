package main

import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"

type marketControls struct {
	ranges  []pickerRect
	refresh pickerRect
	cycle   bool
}

func marketFooter(crypto bool, w, h int) marketControls {
	start, y, inset := 259, h-75, 28
	if crypto {
		start, y, inset = 18, h-80, 18
	}
	rw := 75
	if w-start-inset >= 440 {
		rw = 89
	}
	rx := w - inset - rw
	c := marketControls{refresh: pickerRect{rx, y, rw, 32}}
	count := len(market.RangeOrder)
	room := rx - 8 - start
	width := min(56, (room-4*(count-1))/count)
	if width < 35 {
		c.cycle = true
		c.ranges = []pickerRect{{start, y, max(1, room), 32}}
	} else {
		for i := 0; i < count; i++ {
			c.ranges = append(c.ranges, pickerRect{start + i*(width+4), y, width, 32})
		}
	}
	return c
}

func (c marketControls) selectRange(x, y int, current string) (string, bool) {
	for i, r := range c.ranges {
		if r.contains(x, y) {
			if c.cycle {
				return nextRange(current, market.RangeOrder), true
			}
			return market.RangeOrder[i], true
		}
	}
	return current, false
}

func stockTabAt(w, x, y int) string {
	t := stockTools(w)
	if t.stocks.contains(x, y) {
		return "stocks"
	}
	if t.indices.contains(x, y) {
		return "indices"
	}
	return ""
}
