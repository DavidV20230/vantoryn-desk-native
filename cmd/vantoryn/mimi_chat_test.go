package main

import (
	"reflect"
	"testing"
)

func TestChatRoutes(t *testing.T) {
	for _, c := range []struct {
		q   string
		out []string
	}{
		{"明天會下雨嗎？", []string{"weather"}},
		{"想看今天比特幣", []string{"crypto"}},
		{"看一下這個月的月曆", []string{"calendar"}},
		{"遊戲掉幀幫我看", []string{"gaming"}},
		{"股票跟天氣", []string{"stocks", "weather"}},
		{"幫我連到陌生網站", nil},
		{"update the trainer", nil},
		{"Will it rain tomorrow?", []string{"weather"}},
		{"カレンダーを開いて", []string{"calendar"}},
		{"帮我打开新闻", []string{"news"}},
		{"咪咪，我音量太小了欸", []string{"dock"}},
		{"起床要提醒我啦", []string{"clock"}},
		{"可以設個鬧鐘嗎", []string{"clock"}},
		{"咪咪，乙太幣現在怎麼樣", []string{"crypto"}},
		{"今天有什麼大事嗎", []string{"news"}},
		{"我的電腦好慢想看一下", []string{"system"}},
		{"打遊戲好卡，看看掉幀", []string{"gaming"}},
		{"幫我開快速換算", nil},
		{"硬碟快滿了怎麼辦", []string{"cleaner"}},
		{"能幫我開工作清單嗎", []string{"todo"}},
		{"我想寫點東西", []string{"note"}},
		{"我想專注一會", []string{"focus"}},
		{"幫我看一下明天的行程", []string{"calendar"}},
		{"好多通知一直跳", []string{"dnd"}},
		{"查 2330", []string{"stocks"}},
		{"看看台股大盤", []string{"market"}},
		{"看看台股跟大盤", []string{"stocks", "market"}},
		{"株価指数を見せて", []string{"market"}},
		{"能不能新增一個網頁工具", []string{"web_add"}},
		{"幫我新增網站", []string{"web_add"}},
		{"Open audio output and news.", []string{"dock", "news"}},
		{"看看 CPU 跟 ＦＰＳ", []string{"system", "gaming"}},
		{"我想找手把", nil},
	} {
		if got := chatMatches(c.q); !reflect.DeepEqual(got, c.out) {
			t.Fatalf("%s => %v", c.q, got)
		}
	}
	for _, s := range []string{"不要開天氣", "先別幫我記", "不需要倒數", "don't open weather", "天気を開かないで", "别打开"} {
		if !chatDoNotExecute(s) {
			t.Fatalf("not blocked: %q", s)
		}
	}
	if chatDoNotExecute("open Do Not Disturb") || chatDoNotExecute("不要通知打擾") {
		t.Fatal("tool name misread as a negative request")
	}
	changed := chatRouteText("先不要開月曆，改看新聞")
	if got := chatMatches(changed); !reflect.DeepEqual(got, []string{"news"}) || chatDoNotExecute(changed) {
		t.Fatalf("clear correction was not respected: %v %q", got, changed)
	}
	if q := chatRouteText("先別開月曆，改看也不用開新聞"); !chatDoNotExecute(q) {
		t.Fatal("a negative clarification shouldn't launch anything")
	}
	for _, c := range [][2]string{{"focus for 25 minutes", "專注 25 分鐘"}, {"15分集中", "專注 15 分鐘"}, {"NOTE: Draw 2 flowers", "記筆記 Draw 2 flowers"}, {"新增待办　打扫", "新增待辦 打扫"}} {
		if got := chatLocaleCommand(c[0]); got != c[1] {
			t.Fatalf("%q => %q, want %q", c[0], got, c[1])
		}
	}
	for _, check := range [][2]string{
		{"set a timer for 25 minutes", "專注 25 分鐘"},
		{"帮我设置倒数15分钟", "專注 15 分鐘"},
		{"幫我設定倒數 ７ 分鐘", "專注 7 分鐘"},
		{"10分のタイマーをセットして", "專注 10 分鐘"},
		{"12分鐘計時", "專注 12 分鐘"},
	} {
		if got := chatLocaleCommand(check[0]); got != check[1] {
			t.Fatalf("%q => %q, want %q", check[0], got, check[1])
		}
	}
	if chatTimerFollowup("１０ min") != "專注 10 分鐘" || chatTimerFollowup("1 or 2") != "" {
		t.Fatal("timer follow-up needs a standalone duration")
	}
	if chatSocial("現在幾點") != "clockNow" || chatSocial("今日は何曜日") != "dateNow" {
		t.Fatal("date and time aren't recognized as read-only questions")
	}
	if chatOrdinal("第二個") != 1 || chatOrdinal("the first one") != 0 || !chatRepeat("もう一度開いて") {
		t.Fatal("follow-up phrases")
	}
}
