//go:build windows

package main

import (
	"fmt"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func mimiDeskHelp() string {
	return uiPick("試試「完成待辦 買牛奶」、「搜尋筆記 預算」、「設定鬧鐘 07:30」或「效能摘要」。", "试试“完成待办 买牛奶”、“搜索笔记 预算”、“设置闹钟 07:30”或“性能摘要”。", "Try “complete task: Buy milk”, “search notes: budget”, “set alarm 07:30” or “system summary”.", "「完了にする：牛乳を買う」「ノートを検索：予算」「アラーム 07:30」「システム概要」を試してね。")
}

func (a *Application) mimiDeskReply(act mimiDeskIntent, now time.Time) string {
	if act.action == "" {
		return ""
	}
	cfg := a.store.Snapshot()
	switch act.action {
	case "diagnostics":
		a.sysMu.Lock()
		s := a.sys
		a.sysMu.Unlock()
		mem := uiPick("未讀取", "未读取", "unavailable", "取得不可")
		disk := mem
		if s.MemoryTotalGB > 0 {
			mem = fmt.Sprintf("%.1f/%.1f GB", s.MemoryUsedGB, s.MemoryTotalGB)
		}
		if s.DiskTotalGB > 0 {
			disk = fmt.Sprintf("%.1f GB", s.DiskFreeGB)
		}
		if s.MemoryTotalGB <= 0 || s.DiskTotalGB <= 0 {
			a.workbench.sample(now)
			const gib = 1 << 30
			if s.MemoryTotalGB <= 0 && a.workbench.ramOK {
				mem = fmt.Sprintf("%.1f/%.1f GB", float64(a.workbench.ramUsed)/gib, float64(a.workbench.ramTotal)/gib)
			}
			if s.DiskTotalGB <= 0 && a.workbench.diskOK {
				disk = fmt.Sprintf("%.1f GB", float64(a.workbench.diskFree)/gib)
			}
		}
		return fmt.Sprintf(uiPick("最新取樣：記憶體 %s；磁碟剩餘 %s。", "最新采样：内存 %s；磁盘剩余 %s。", "Last sample: RAM %s; free disk %s.", "直近の計測：メモリ %s、ディスク空き %s。"), mem, disk)
	case "noteFind":
		if act.argument == "" {
			return uiPick("試試「搜尋筆記 關鍵字」。", "试试“搜索笔记 关键词”。", "Try “search notes: keyword”.", "「ノートを検索：キーワード」を試してね。")
		}
		note := cfg.NoteText
		if a.noteEdit != 0 {
			note = windowText(a.noteEdit)
		}
		n, example := mimiNoteSearch(note, act.argument)
		if n == 0 {
			return uiPick("筆記裡找不到這個關鍵字。", "笔记里找不到这个关键词。", "That keyword wasn’t in your notes.", "そのキーワードはノートになかったよ。")
		}
		return fmt.Sprintf(uiPick("找到 %d 行。第一筆：%s", "找到 %d 行。第一条：%s", "%d matching lines. First: %s", "%d行見つけたよ。最初：%s"), n, example)
	case "done":
		if act.argument == "" {
			return uiPick("請輸入完整名稱，例如「完成待辦 買牛奶」。", "请输入完整名称，例如“完成待办 买牛奶”。", "Use the exact title: “complete task: Buy milk”.", "例：「完了にする：牛乳を買う」。")
		}
		i, duplicate := mimiFindTask(cfg.Todos, act.argument)
		if duplicate {
			return uiPick("有同名待辦，請在清單選那一項，我沒有改動。", "有同名待办，请在列表选择，我没有改动。", "More than one task has that title. Pick it in the list; nothing changed.", "同名のタスクが複数あるよ。一覧で選んでね。変更はしてないよ。")
		}
		if i < 0 {
			return uiPick("找不到完全同名的待辦，沒有改動。", "找不到完全同名的待办，没有改动。", "No exact task title matched; nothing changed.", "同じ名前のタスクがなく、変更してないよ。")
		}
		if cfg.Todos[i].Done {
			return uiPick("這件待辦已經完成了。", "这项待办已经完成了。", "That task is already complete.", "そのタスクは完了済みだよ。")
		}
		title := cfg.Todos[i].Title
		if err := a.store.Update(func(c *state.Config) { c.Todos[i].Done = true }); err != nil {
			return uiPick("沒能儲存這次變更。", "没能保存这次更改。", "Couldn’t save the change.", "保存できなかったよ。")
		}
		if h := a.handles["todo"]; h != 0 {
			invalidate(h)
		}
		return fmt.Sprintf(uiPick("已標記完成：%s", "已标记完成：%s", "Completed: %s", "完了にしたよ：%s"), title)
	case "alarmNext":
		when, ok := mimiNextAlarm(cfg.Alarms, cfg.AlarmTime, cfg.AlarmEnabled, now)
		if !ok {
			return uiPick("沒有啟用中的鬧鐘。", "没有启用中的闹钟。", "There aren’t any active alarms.", "有効なアラームはないよ。")
		}
		day := uiPick("今天", "今天", "today", "今日")
		if when.YearDay() != now.YearDay() || when.Year() != now.Year() {
			day = uiPick("明天", "明天", "tomorrow", "明日")
		}
		return fmt.Sprintf(uiPick("下一次鬧鐘：%s %s。", "下次闹钟：%s %s。", "Next alarm: %s at %s.", "次のアラーム：%s %s。"), day, when.Format("15:04"))
	case "alarmInvalid":
		return uiPick("請用 24 小時制，例如「設定鬧鐘 07:30」。", "请用 24 小时制，例如“设置闹钟 07:30”。", "Use a 24-hour time, e.g. “set alarm 07:30”.", "「アラーム 07:30」のように24時間表記で指定してね。")
	case "alarmNew":
		alarms := cfg.Alarms
		if len(alarms) == 0 && cfg.AlarmEnabled {
			if parsed, err := time.Parse("15:04", cfg.AlarmTime); err == nil {
				alarms = []state.Alarm{{Time: parsed.Format("15:04"), Enabled: true, LastDate: cfg.LastAlarmDate}}
			}
		}
		for _, alarm := range alarms {
			if alarm.Time == act.argument {
				return uiText("這個時間已有鬧鐘，可在清單中開啟或刪除。")
			}
		}
		if len(alarms) >= 12 {
			return uiText("最多可設定 12 個鬧鐘。")
		}
		alarms = append(alarms, state.Alarm{Time: act.argument, Enabled: true})
		if err := a.store.Update(func(c *state.Config) { c.Alarms = alarms; c.AlarmEnabled = false }); err != nil {
			return uiPick("沒能儲存鬧鐘。", "没能保存闹钟。", "Couldn’t save the alarm.", "アラームを保存できなかったよ。")
		}
		if h := a.handles["clock"]; h != 0 {
			invalidate(h)
		}
		return fmt.Sprintf(uiPick("已設每日 %s 鬧鐘；Vantoryn Desk 執行時提醒。", "已设每天 %s 闹钟；Vantoryn Desk 运行时提醒。", "Daily alarm set for %s; alerts while Vantoryn Desk is running.", "毎日%sに設定したよ。Vantoryn Desk の起動中に通知するね。"), act.argument)
	}
	return ""
}
