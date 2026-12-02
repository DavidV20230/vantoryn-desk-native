package main

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

type mimiDeskIntent struct{ action, argument string }

var mimiAlarmNew = regexp.MustCompile(`^(?:設定鬧鐘|設鬧鐘|新增鬧鐘|设置闹钟|设闹钟|新增闹钟|set (?:a |an )?(?:daily )?alarm(?: for)?|アラーム(?:を設定)?)[ :：]*([0-9]{1,2}:[0-9]{2})$`)
var mimiAlarmNewJA = regexp.MustCompile(`^([0-9]{1,2}:[0-9]{2})(?:に|の)アラーム(?:を設定して|を設定|をセットして)?$`)

func mimiDeskCommand(raw string) mimiDeskIntent {
	s := strings.TrimSpace(raw)
	n := chatNormalizeRoute(s)
	for _, pref := range []string{"幫我", "帮我", "請", "请", "please "} {
		if strings.HasPrefix(strings.ToLower(s), pref) {
			n = strings.TrimSpace(n[len(pref):])
			s = strings.TrimSpace(s[len(pref):])
		}
	}
	switch n {
	case "效能摘要", "性能摘要", "電腦健康", "電腦還有多少資源", "系統用量", "資源摘要", "system summary", "performance summary", "how much ram is used", "pc health", "システム概要", "pcの状態":
		return mimiDeskIntent{action: "diagnostics"}
	case "下個鬧鐘", "下個闹钟", "下一次鬧鐘", "下次鬧鐘", "下一次闹钟", "鬧鐘還有什麼", "next alarm", "次のアラーム":
		return mimiDeskIntent{action: "alarmNext"}
	}
	for _, re := range []*regexp.Regexp{mimiAlarmNew, mimiAlarmNewJA} {
		if v := re.FindStringSubmatch(n); v != nil {
			if parsed, err := time.Parse("15:04", v[1]); err == nil {
				return mimiDeskIntent{"alarmNew", parsed.Format("15:04")}
			}
			return mimiDeskIntent{action: "alarmInvalid"}
		}
	}
	for _, r := range []struct{ prefix, action string }{
		{"完成待辦", "done"}, {"完成待办", "done"}, {"mark done:", "done"}, {"complete task:", "done"}, {"完了にする:", "done"}, {"完了にする：", "done"},
		{"搜尋筆記", "noteFind"}, {"搜索笔记", "noteFind"}, {"找筆記", "noteFind"}, {"search notes:", "noteFind"}, {"ノートを検索:", "noteFind"}, {"ノートを検索：", "noteFind"},
	} {
		// Lowercasing ASCII commands preserves the original payload and its Unicode.
		if strings.HasPrefix(strings.ToLower(s), r.prefix) {
			v := strings.Trim(strings.TrimSpace(strings.TrimLeft(s[len(r.prefix):], " :：")), "\"“”「」")
			if utf8.RuneCountInString(v) > 160 {
				v = ""
			}
			return mimiDeskIntent{r.action, v}
		}
	}
	return mimiDeskIntent{}
}

func mimiNoteSearch(note, term string) (int, string) {
	term = strings.ToLower(strings.TrimSpace(term))
	if term == "" {
		return 0, ""
	}
	matches, sample := 0, ""
	for _, line := range strings.Split(note, "\n") {
		line = strings.TrimSpace(line)
		at := strings.Index(strings.ToLower(line), term)
		if at < 0 {
			continue
		}
		matches++
		if sample == "" {
			// Keep the preview short without cutting UTF-8 bytes or exposing other lines.
			r := []rune(line)
			first := max(0, utf8.RuneCountInString(strings.ToLower(line)[:at])-14)
			last := min(len(r), first+42)
			sample = string(r[first:last])
			if first > 0 {
				sample = "…" + sample
			}
			if last < len(r) {
				sample += "…"
			}
		}
	}
	return matches, sample
}

func mimiFindTask(tasks []state.Todo, title string) (int, bool) {
	i := -1
	for j, task := range tasks {
		if strings.EqualFold(strings.TrimSpace(task.Title), title) {
			if i >= 0 {
				return -1, true
			}
			i = j
		}
	}
	return i, false
}

func mimiNextAlarm(alarms []state.Alarm, legacyTime string, legacyOn bool, now time.Time) (time.Time, bool) {
	var next time.Time
	now = now.Truncate(time.Minute)
	// The legacy alarm is checked only when the ordinary alarm list is empty.
	if len(alarms) == 0 && legacyOn {
		alarms = []state.Alarm{{Time: legacyTime, Enabled: true}}
	}
	for _, alarm := range alarms {
		if !alarm.Enabled {
			continue
		}
		when, err := time.Parse("15:04", alarm.Time)
		if err != nil {
			continue
		}
		date := now
		t := time.Date(date.Year(), date.Month(), date.Day(), when.Hour(), when.Minute(), 0, 0, now.Location())
		if !t.After(now) || alarm.LastDate == now.Format("2006-01-02") {
			date = now.AddDate(0, 0, 1)
			t = time.Date(date.Year(), date.Month(), date.Day(), when.Hour(), when.Minute(), 0, 0, now.Location())
		}
		if next.IsZero() || t.Before(next) {
			next = t
		}
	}
	return next, !next.IsZero()
}
