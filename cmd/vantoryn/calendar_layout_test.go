package main

import "testing"

func TestCalendarHitMatchesGrid(t *testing.T) {
	for _, size := range [][2]int{{350, 340}, {380, 365}, {600, 510}} {
		col, row := calendarCellSize(size[0], size[1])
		if got := calendarDayAt(17+col/2, 150+row/2, size[0], size[1], 2026, 11); got != 1 {
			t.Fatalf("%v first cell: %d", size, got)
		}
		if got := calendarDayAt(17+col/2, 150+2*row+row/2, size[0], size[1], 2026, 11); got != 15 {
			t.Fatalf("%v third row: %d", size, got)
		}
	}
}
