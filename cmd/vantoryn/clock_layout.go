package main

import "time"

func nextAlarmLabel(now time.Time, value string) string {
	clock, err := time.Parse("15:04", value)
	if err != nil {
		return "時間格式錯誤"
	}
	next := time.Date(now.Year(), now.Month(), now.Day(), clock.Hour(), clock.Minute(), 0, 0, now.Location())
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	if next.Day() != now.Day() {
		return "明天 " + next.Format("15:04")
	}
	return "今天 " + next.Format("15:04")
}

func clockPageSize(height int) int { return max(1, min(3, (height-96-187)/34)) }

func clockControlBounds(width int) (editX, saveX, saveW, toggleX, toggleW int) {
	editX = 24
	saveX = 116
	saveW = max(58, (width-148)/2)
	toggleX = saveX + saveW + 6
	toggleW = max(58, width-toggleX-24)
	return
}
