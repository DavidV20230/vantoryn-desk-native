//go:build windows

package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"strings"
	"time"
)

func (a *Application) addAlarm() {
	value := strings.TrimSpace(windowText(a.clockAlarmEdit))
	if _, err := time.Parse("15:04", value); err != nil {
		message(a.handles["clock"], "鬧鐘", "時間格式：HH:MM")
		return
	}
	if len(a.store.Snapshot().Alarms) >= 12 {
		message(a.handles["clock"], "鬧鐘", "最多可設定 12 個鬧鐘。")
		return
	}
	for _, alarm := range a.store.Snapshot().Alarms {
		if alarm.Time == value {
			message(a.handles["clock"], "鬧鐘", "這個時間已有鬧鐘，可在清單中開啟或刪除。")
			return
		}
	}
	a.update(func(c *state.Config) {
		c.AlarmEnabled = false
		c.Alarms = append(c.Alarms, state.Alarm{Time: value, Enabled: true})
	})
	_, height := getClient(a.handles["clock"])
	a.clockAlarmPage = (len(a.store.Snapshot().Alarms) - 1) / clockPageSize(height)
}
func (a *Application) changeAlarm(index int, remove bool) {
	a.update(func(c *state.Config) {
		if index < 0 || index >= len(c.Alarms) {
			return
		}
		c.AlarmEnabled = false
		if remove {
			c.Alarms = append(c.Alarms[:index], c.Alarms[index+1:]...)
		} else {
			c.Alarms[index].Enabled = !c.Alarms[index].Enabled
		}
	})
	_, height := getClient(a.handles["clock"])
	a.clockAlarmPage = min(a.clockAlarmPage, max(0, (len(a.store.Snapshot().Alarms)-1)/clockPageSize(height)))
}
