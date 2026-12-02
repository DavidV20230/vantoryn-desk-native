//go:build windows

package main

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/weather"
)

type mimiWeatherQuestion struct {
	city string
	day  int
}

var mimiWeatherPatterns = []struct {
	pattern *regexp.Regexp
	day     int
}{
	{regexp.MustCompile("^(.*?)(後天|后天|明後日)(呢|天氣|天气|會下雨嗎|会下雨吗|雨|は|の天気)?$"), 2},
	{regexp.MustCompile("^(.*?)(明天|明日)(呢|天氣|天气|會下雨嗎|会下雨吗|雨|は|の天気)?$"), 1},
	{regexp.MustCompile("^(.*?)(今天|今日)(呢|天氣|天气|會下雨嗎|会下雨吗|雨|は|の天気)?$"), 0},
	{regexp.MustCompile("^(.*?)(現在天氣|现在天气|現在幾度|现在几度|現在氣溫|现在气温|現在の天気|現在の気温)$"), -1},
}

func mimiParseWeather(raw string, previous mimiWeatherQuestion, hasPrevious bool) (mimiWeatherQuestion, bool) {
	q := mimiStripOpen(raw)
	for _, prefix := range []string{"請問", "请问", "じゃあ", "では"} {
		q = strings.TrimSpace(strings.TrimPrefix(q, prefix))
	}
	for _, d := range []string{"那明天", "那後天", "那后天", "那今天"} {
		if strings.HasPrefix(q, d) {
			q = strings.TrimPrefix(q, "那")
			break
		}
	}
	if chatDoNotExecute(q) {
		return mimiWeatherQuestion{}, false
	}
	for _, prefix := range []string{"記筆記", "记笔记", "記一下", "记一下", "幫我記", "帮我记", "新增待辦", "新增待办", "加到待辦", "加到待办", "note:", "note ", "new task", "add todo", "メモ", "タスク"} {
		if strings.HasPrefix(q, prefix) {
			return mimiWeatherQuestion{}, false
		}
	}
	for _, spec := range mimiWeatherPatterns {
		m := spec.pattern.FindStringSubmatch(q)
		if len(m) == 0 {
			continue
		}
		city := strings.TrimSpace(m[1])
		tail := m[3]
		if tail == "" && (!hasPrevious || city != "") {
			return mimiWeatherQuestion{}, false
		}
		if (tail == "呢" || tail == "は") && !hasPrevious {
			return mimiWeatherQuestion{}, false
		}
		if city == "" && hasPrevious {
			city = previous.city
		}
		if len([]rune(city)) > 42 || strings.ContainsAny(city, "：:/。?？") {
			return mimiWeatherQuestion{}, false
		}
		return mimiWeatherQuestion{city, spec.day}, true
	}
	for _, e := range []struct {
		phrase string
		day    int
	}{
		{"will it rain tomorrow", 1}, {"will it rain today", 0}, {"tomorrow", 1}, {"what about tomorrow", 1}, {"how about tomorrow", 1}, {"what about the day after tomorrow", 2}, {"and today", 0}, {"current weather", -1}, {"current temperature", -1},
	} {
		if q == e.phrase {
			if (q == "tomorrow" || strings.Contains(q, "about") || q == "and today") && !hasPrevious {
				return mimiWeatherQuestion{}, false
			}
			return mimiWeatherQuestion{previous.city, e.day}, true
		}
	}
	for _, prefix := range []string{"weather in ", "forecast for ", "weather for ", "天氣 ", "天气 ", "天気 "} {
		if tail, ok := strings.CutPrefix(q, prefix); ok {
			day := -1
			for _, ending := range []struct {
				s string
				d int
			}{{" the day after tomorrow", 2}, {" tomorrow", 1}, {" today", 0}} {
				if t, yes := strings.CutSuffix(tail, ending.s); yes {
					tail, day = t, ending.d
					break
				}
			}
			if tail != "" && len([]rune(tail)) <= 42 && !strings.ContainsAny(tail, "：:/。?？") {
				return mimiWeatherQuestion{tail, day}, true
			}
		}
	}
	return mimiWeatherQuestion{}, false
}

func mimiWeatherAnswer(s weather.Snapshot, q mimiWeatherQuestion) string {
	if s.Err != nil || s.Updated.IsZero() {
		return uiPick("這次沒查到天氣。可以再試一次，或用「城市＋國家」縮小範圍。", "这次没查到天气。可以再试一次，或用“城市＋国家”缩小范围。", "I couldn’t load the weather. Try again, or give me the city and country.", "天気を取得できなかったよ。市名と国名でもう一度試してね。")
	}
	name := s.PlaceLabel
	if name == "" {
		name = s.Location
	}
	if name == "" {
		name = q.city
	}
	source := s.Source
	if source == "" {
		source = "Weather"
	}
	if q.day < 0 {
		if math.IsNaN(s.Temperature) || math.IsInf(s.Temperature, 0) {
			return mimiNoData()
		}
		return fmt.Sprintf(uiPick("%s 現在 %.0f°C。來源：%s。", "%s 现在 %.0f°C。来源：%s。", "%s is %.0f°C now. Source: %s.", "%sは現在%.0f°C。出典：%s。"), name, s.Temperature, source)
	}
	if q.day >= len(s.Daily) {
		return mimiNoData()
	}
	d := s.Daily[q.day]
	rain := uiPick("沒有降雨機率資料", "没有降雨概率数据", "rain probability unavailable", "降水確率のデータなし")
	if !math.IsNaN(d.RainProbability) && !math.IsInf(d.RainProbability, 0) && d.RainProbability >= 0 && d.RainProbability <= 100 {
		rain = fmt.Sprintf(uiPick("降雨機率 %.0f%%", "降雨概率 %.0f%%", "%.0f%% chance of rain", "降水確率%.0f%%"), d.RainProbability)
	}
	if math.IsNaN(d.Min) || math.IsNaN(d.Max) || math.IsInf(d.Min, 0) || math.IsInf(d.Max, 0) {
		return fmt.Sprintf("%s %s：%s。", name, d.Date, rain)
	}
	return fmt.Sprintf("%s %s：%.0f–%.0f°C，%s。[%s]", name, d.Date, d.Min, d.Max, rain, source)
}

func mimiFetchWeather(ctx context.Context, q mimiWeatherQuestion, cfg state.Config) weather.Snapshot {
	q.city = strings.TrimSpace(q.city)
	if q.city == "" {
		q.city = cfg.WeatherQuery
	}
	if q.city != "" && q.city == cfg.WeatherPlaceName {
		return weather.FetchPlace(ctx, weather.Place{Name: q.city, Label: cfg.WeatherPlaceLabel, Timezone: cfg.WeatherPlaceTimezone, Latitude: cfg.WeatherLatitude, Longitude: cfg.WeatherLongitude})
	}
	return weather.FetchLocale(ctx, q.city, cfg.Language)
}

func mimiNoData() string {
	return uiPick("目前沒有可用的讀數。", "目前没有可用的读数。", "No reading is available right now.", "今は使える測定値がないよ。")
}

func (a *Application) mimiStatusAnswer(raw string) (string, string) {
	q := mimiStripOpen(raw)
	if chatDoNotExecute(q) {
		return "", ""
	}
	switch q {
	case "現在幾幀", "现在几帧", "fps多少", "fps 多少", "目前fps", "目前 fps", "what is my fps", "current fps", "今のfps", "今のfpsは":
		f := a.liveFPSSnapshot()
		if !f.Active || f.Updated.IsZero() || time.Since(f.Updated) > 5*time.Second || !gamingSampleValid(f.FPS) {
			return "gaming", mimiNoData()
		}
		return "gaming", fmt.Sprintf(uiPick("目前量到 %.0f FPS。", "目前测得 %.0f FPS。", "Measured %.0f FPS.", "測定値は%.0f FPS。"), f.FPS)
	case "延遲多少", "延迟多少", "網路延遲多少", "网络延迟多少", "現在網路延遲", "现在网络延迟", "current latency", "what is my ping", "今の遅延":
		a.sysMu.Lock()
		s := a.sys
		a.sysMu.Unlock()
		v, general := a.gamingLatencyReadout(s)
		if v == "—" {
			return "gaming", mimiNoData()
		}
		if general {
			return "gaming", fmt.Sprintf(uiPick("一般網路延遲 %s，不是遊戲伺服器延遲。", "普通网络延迟 %s，不是游戏服务器延迟。", "General network latency: %s. Not the game server.", "一般回線の遅延は%s。ゲームサーバーの値ではないよ。"), v)
		}
		return "gaming", fmt.Sprintf(uiPick("目前遊戲連線延遲 %s。", "当前游戏连接延迟 %s。", "Current game connection latency: %s.", "ゲーム接続の遅延は%s。"), v)
	case "剩多少空間", "剩多少空间", "硬碟還剩多少", "硬盘还剩多少", "disk space left", "how much disk space is left", "ディスクの空き容量":
		a.sysMu.Lock()
		s := a.sys
		a.sysMu.Unlock()
		if s.DiskTotalGB <= 0 {
			return "system", mimiNoData()
		}
		return "system", fmt.Sprintf(uiPick("系統磁碟剩 %.1f GiB，共 %.0f GiB。", "系统磁盘剩 %.1f GiB，共 %.0f GiB。", "System drive: %.1f GiB free of %.0f GiB.", "システムドライブ：空き%.1f GiB／全%.0f GiB。"), s.DiskFreeGB, s.DiskTotalGB)
	case "現在用哪個麥克風", "现在用哪个麦克风", "我用哪個麥克風", "我用哪个麦克风", "which microphone am i using", "current microphone", "今のマイク":
		if a.gameAudioInputName == "" || a.gameAudioInputName == "—" {
			return "dock", mimiNoData()
		}
		return "dock", fmt.Sprintf(uiPick("目前系統的麥克風：%s。", "当前系统麦克风：%s。", "Current system microphone: %s.", "現在のシステムマイク：%s。"), a.gameAudioInputName)
	case "現在用哪個喇叭", "现在用哪个扬声器", "我用哪個輸出", "我用哪个输出", "current speaker", "current audio output", "今のスピーカー":
		if a.gameAudioOutputName == "" || a.gameAudioOutputName == "—" {
			return "dock", mimiNoData()
		}
		return "dock", fmt.Sprintf(uiPick("目前系統的音訊輸出：%s。", "当前系统音频输出：%s。", "Current system audio output: %s.", "現在のシステム音声出力：%s。"), a.gameAudioOutputName)
	}
	return "", ""
}
