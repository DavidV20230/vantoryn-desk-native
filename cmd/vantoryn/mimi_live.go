package main

import (
	"math"
	"strings"
	"time"
)

const (
	mimiIdle = iota
	mimiListening
	mimiThinking
	mimiSpeaking
	mimiHappy
	mimiUnsure
)

type mimiMotion struct{ lift, lean, blink, mouth, spark, mood int }

// A small, bounded rig: all phases are time-based instead of tied to repaint counts.
func mimiLivePose(now, since time.Time, mood, look int, enabled bool) mimiMotion {
	if !enabled {
		return mimiMotion{}
	}
	t := float64(now.UnixMilli()%9600) / 1000
	age := now.Sub(since).Seconds()
	m := mimiMotion{lift: int(math.Round(1.3 * math.Sin(t*math.Pi/2.4))), lean: look, mood: mood}
	blink := t - 4.25
	if t > 7 {
		blink = t - 8.6
	}
	if blink >= 0 && blink <= .22 {
		m.blink = int(math.Round(4 * math.Sin(blink*math.Pi/.22)))
	}
	if age < 0 {
		return m
	}
	switch mood {
	case mimiIdle:
		if t >= 6.1 && t < 7.65 {
			nod := math.Sin(math.Pi * (t - 6.1) / 1.55)
			m.lift -= int(math.Round(4 * nod))
			m.lean += int(math.Round(2 * nod))
			m.blink = max(m.blink, int(math.Round(2*nod)))
		}
	case mimiListening:
		m.lift += 1
	case mimiThinking:
		m.lean += int(math.Round(2 * math.Sin(age*10)))
	case mimiSpeaking:
		if age < 3.6 {
			m.mouth = 1 + int(age*11)%3
		}
	case mimiHappy:
		if age < .9 {
			m.lift += int(math.Round(5 * math.Sin(math.Pi*age/.9)))
			m.spark = 1
			m.mouth = 1 + int(age*12)%3
		}
	case mimiUnsure:
		if age < .6 {
			m.lean += int(math.Round(2 * math.Sin(age*13)))
		}
	}
	return m
}

func mimiConversational(raw string, focusLeft int) (string, string) {
	s := strings.TrimSpace(raw)

	if strings.HasPrefix(s, "咪咪") {
		s = strings.TrimLeft(strings.TrimPrefix(s, "咪咪"), " ，、：:")
	}
	s = strings.TrimLeft(strings.TrimPrefix(s, "可以幫我"), " ")
	s = strings.TrimLeft(strings.TrimPrefix(s, "請幫我"), " ")
	switch strings.TrimRight(s, "。？！!?～~ ") {
	case "你好", "嗨", "哈囉", "早安", "晚安", "喵":
		return s, "greet"
	case "感謝", "謝謝", "謝啦":
		return s, "thanks"
	case "你會什麼", "你能做什麼", "可以做什麼":
		return "功能", ""
	case "待辦還有什麼", "我還有什麼待辦", "待辦清單", "待辦有哪些":
		return s, "list"
	case "專注還剩多久", "還剩多久", "剩多久":
		return s, "remaining"
	case "暫停", "先暫停", "暫停一下":
		return "暫停專注", ""
	case "繼續", "接著計時":
		return "繼續專注", ""
	}
	if focusLeft > 0 && s == "繼續吧" {
		return "繼續專注", ""
	}
	for _, r := range [][2]string{{"幫我記一下", "記筆記"}, {"記一下", "記筆記"}, {"待辦加上", "新增待辦"}} {
		if strings.HasPrefix(s, r[0]) {
			return r[1] + " " + strings.TrimSpace(strings.TrimPrefix(s, r[0])), ""
		}
	}
	if strings.HasPrefix(s, "把") && strings.HasSuffix(s, "加到待辦") {
		return "新增待辦 " + strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "把"), "加到待辦")), ""
	}
	s = strings.Replace(s, "專注個", "專注 ", 1)
	if strings.HasPrefix(s, "專注") || strings.HasPrefix(s, "計時") || strings.HasPrefix(s, "開始專注") {
		s = strings.TrimRight(strings.TrimRight(s, "。？！!?～~ "), "嗎吧 ")
	}
	return s, ""
}
