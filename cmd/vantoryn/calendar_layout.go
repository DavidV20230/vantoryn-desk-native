package main

import "time"

func daysInMonth(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
}

func calendarCellSize(width, height int) (col, row int) {
	return max(1, (width-34)/7), max(23, (height-214)/6)
}

func calendarDayAt(x, y, width, height, year, month int) int {
	col, row := calendarCellSize(width, height)
	if x < 17 || y < 150 || x >= 17+7*col || y >= 150+6*row {
		return 0
	}
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	day := (y-150)/row*7 + (x-17)/col - int(first.Weekday()) + 1
	if day < 1 || day > daysInMonth(first) {
		return 0
	}
	return day
}
