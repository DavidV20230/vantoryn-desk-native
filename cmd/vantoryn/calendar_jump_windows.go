//go:build windows

package main

import "time"

func (a *Application) calendarGoToday(t time.Time) {
	a.calendarYear, a.calendarMonth, a.calendarSelectedDay = t.Year(), int(t.Month()), t.Day()
	a.syncCalendarEventEditor()
}
func (a *Application) calendarMoveMonth(delta int) {
	d := time.Date(a.calendarYear, time.Month(a.calendarMonth)+time.Month(delta), 1, 0, 0, 0, 0, time.Local)
	a.calendarYear, a.calendarMonth = d.Year(), int(d.Month())
	a.calendarSelectedDay = 0
	a.syncCalendarEventEditor()
}
