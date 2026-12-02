//go:build windows

package main

import (
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"strings"
	"unsafe"
)

func (a *Application) calendarEventKey() string {
	if a.calendarSelectedDay < 1 {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", a.calendarYear, a.calendarMonth, a.calendarSelectedDay)
}
func (a *Application) calendarEventName() string {
	return a.store.Snapshot().CalendarEvents[a.calendarEventKey()]
}
func (a *Application) syncCalendarEventEditor() {
	if a.calendarEventEdit != 0 {
		pSetWindowText.Call(a.calendarEventEdit, uintptr(unsafe.Pointer(str(a.calendarEventName()))))
	}
}
func (a *Application) saveCalendarEvent(remove bool) {
	key := a.calendarEventKey()
	if key == "" {
		message(a.handles["calendar"], "日期標註", "請先選擇日期。")
		return
	}
	name := strings.TrimSpace(windowText(a.calendarEventEdit))
	if !remove && name == "" {
		message(a.handles["calendar"], "日期標註", "請輸入標註名稱。")
		return
	}
	if len([]rune(name)) > 28 {
		message(a.handles["calendar"], "日期標註", "最多輸入 28 個字。")
		return
	}
	a.update(func(c *state.Config) {
		if c.CalendarEvents == nil {
			c.CalendarEvents = map[string]string{}
		}
		if remove {
			delete(c.CalendarEvents, key)
		} else {
			c.CalendarEvents[key] = name
		}
	})
	if remove {
		a.syncCalendarEventEditor()
	}
}
