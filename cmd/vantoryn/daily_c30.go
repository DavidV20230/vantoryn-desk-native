package main

import (
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"time"
)

func todoTabRect(w, i int) pickerRect {
	const gap = 4
	inner := w - 30 + gap
	x := 15 + inner*i/4
	return pickerRect{x, 118, 15 + inner*(i+1)/4 - gap - x, 31}
}
func todoOrderedIndices(items []state.Todo, filter int) []int {
	out := make([]int, 0, len(items))
	if filter != 2 {
		for i, v := range items {
			if !v.Done && v.Priority {
				out = append(out, i)
			}
		}
		if filter != 3 {
			for i, v := range items {
				if !v.Done && !v.Priority {
					out = append(out, i)
				}
			}
		}
	}
	if filter == 0 || filter == 2 {
		for i, v := range items {
			if v.Done {
				out = append(out, i)
			}
		}
	}
	return out
}
func nextTodoIndex(items []state.Todo) int {
	first := -1
	for i, v := range items {
		if !v.Done {
			if v.Priority {
				return i
			}
			if first < 0 {
				first = i
			}
		}
	}
	return first
}
func dailyFocusLabel(c state.Config, now time.Time) string {
	n, m := c.FocusDayRounds, c.FocusDayMinutes
	if c.FocusDay != now.Format("2006-01-02") {
		n, m = 0, 0
	}
	return fmt.Sprintf("今日 %d 輪 · %d 分", n, m)
}
func recordFocusFinish(c *state.Config, now time.Time, seconds int) {
	day := now.Format("2006-01-02")
	if c.FocusDay != day {
		c.FocusDay = day
		c.FocusDayRounds = 0
		c.FocusDayMinutes = 0
	}
	c.FocusCompleted++
	c.FocusDayRounds++
	c.FocusDayMinutes += max(0, seconds/60)
}
func compactCalendarTodayRect(w int) pickerRect { return pickerRect{w - 78, 59, 64, 23} }
func detailCalendarTodayRect(w int) pickerRect  { return pickerRect{(w - 62) / 2, 91, 62, 19} }
