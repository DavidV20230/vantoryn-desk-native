package main

import "strings"

var mimiWidgetGuide = map[string]mimiChatLine{
	"dock":      {"從控制中心切換喇叭、耳機或麥克風，也能調整音量。", "在控制中心切换扬声器、耳机或麦克风，也能调节音量。", "Switch your speaker or microphone and adjust volume in Control Center.", "コントロールセンターで入出力先と音量を変更できます。"},
	"clock":     {"在時鐘與提醒內新增鬧鐘、選時間與提示音。", "在时钟与提醒内新增闹钟、选择时间和提示音。", "Add an alarm, then choose its time and sound.", "時計とリマインダーで時刻と通知音を選べます。"},
	"crypto":    {"選擇幣種和時間區間，查看最新取得的報價與走勢。", "选择币种和时间区间，查看最新获取的报价和走势。", "Choose a coin and time range to view its latest available quote and chart.", "銘柄と期間を選ぶと、取得した価格とチャートを確認できます。"},
	"weather":   {"先選城市，再看當地預報。", "先选城市，再查看当地预报。", "Choose a city to see its forecast.", "都市を選ぶと天気予報を確認できます。"},
	"news":      {"從新聞快訊查看標題，點選標題前往來源。", "从新闻快讯查看标题，点击标题前往来源。", "Browse headlines and open the original story.", "見出しを選ぶと配信元の記事を開けます。"},
	"system":    {"在系統監控看 CPU、GPU、記憶體與網路用量。", "在系统监控查看 CPU、GPU、内存和网络用量。", "Check CPU, GPU, memory and network use in System Monitor.", "システム監視で CPU、GPU、メモリ、通信量を確認できます。"},
	"gaming":    {"開啟遊戲效能專家後選擇偵測目標；沒有有效資料時不會顯示假幀數。", "打开游戏性能专家后选择检测目标；没有有效数据时不会显示虚假帧率。", "Choose a capture target in Gaming Performance. No FPS is estimated when capture is unavailable.", "ゲーム性能で計測対象を選べます。取得できない場合は推測値を表示しません。"},
	"report":    {"遊戲效能報告把平均 FPS、1% Low 和 P95 幀時間放在一起，方便比較穩定度。", "游戏性能报告汇总平均 FPS、1% Low 和 P95 帧时间，便于比较稳定性。", "The report groups average FPS, 1% low and P95 frame time to compare stability.", "レポートで平均 FPS、1% Low、P95 フレーム時間を比較できます。"},
	"cleaner":   {"先在自動清理檢視掃描結果，再自行決定要清理哪些項目。", "先在自动清理中查看扫描结果，再自行决定清理哪些项目。", "Review the scan results before choosing what to clean.", "自動クリーンアップでは、結果を確認してから削除項目を選べます。"},
	"workbench": {"效能工作台用來查看和調整節省資源的選項，不會因為問我就更改設定。", "性能工作台用于查看和调整节省资源的选项，询问时不会更改设置。", "Use the Performance Workbench to review resource-saving options. Asking won’t change them.", "パフォーマンス作業台で省リソース設定を確認できます。質問だけでは変更されません。"},
	"todo":      {"待辦支援打勾和標星。也可以直接跟我說「新增待辦 買牛奶」。", "待办支持打勾和标星。也可以直接说「新增待办 买牛奶」。", "Check off or star tasks. You can also ask me to add a task.", "タスクは完了・優先の印を付けられます。追加も頼めます。"},
	"note":      {"隨手筆記可以直接編輯；說「記下」加內容，我會附在後面，不覆蓋原文。", "随手笔记可以直接编辑；说「记下」加内容，我会追加，不覆盖原文。", "Edit the note directly or ask me to append text without replacing what’s there.", "メモは直接編集でき、内容を上書きせずに追記もできます。"},
	"focus":     {"可直接說「專注 25 分鐘」；已有倒數時會保留原進度。", "可直接说「专注 25 分钟」；已有倒计时时会保留原进度。", "Try “focus for 25 minutes.” An active timer won’t be overwritten.", "「25分集中」と頼めます。進行中のタイマーは上書きしません。"},
	"calendar":  {"在月曆點日期查看當天行程，也可以問我今天有什麼安排。", "在日历点击日期查看当天安排，也可以问我今天的日程。", "Select a date in Calendar, or ask me what’s on today.", "カレンダーの日付を選ぶか、今日の予定を聞いてください。"},
	"dnd":       {"在勿擾模式管理通知；單純詢問不會切換勿擾。", "在勿扰模式管理通知；只是询问不会切换勿扰。", "Manage notifications in Do Not Disturb. Asking won’t toggle it.", "おやすみモードで通知を管理できます。質問だけでは切り替わりません。"},
	"stocks":    {"股票走勢可從自選清單切換個股；報價可能延遲。", "股票走势可从自选列表切换个股；报价可能延迟。", "Choose a stock from your watchlist. Quotes may be delayed.", "ウォッチリストから銘柄を選べます。価格には遅延がある場合があります。"},
	"market":    {"市場與指數可從股票面板的另一個分頁查看。", "市场与指数可从股票面板的另一个标签页查看。", "Open the Markets & Indices tab in the stocks panel.", "株式パネルの市場・指数タブで確認できます。"},
	"youtube":   {"YouTube 會在小工具內開啟，使用自己的 YouTube 帳號。", "YouTube 会在小工具内打开，使用你自己的 YouTube 账号。", "YouTube opens in a widget and uses your own YouTube account.", "YouTube はウィジェット内で開き、自分のアカウントを使います。"},
	"web_add":   {"在新增網站貼上網址，就能把支援的網頁放進自己的小工具。", "在新增网站粘贴网址，就能把受支持的网页放进自己的小工具。", "Paste a URL under Add Website to put a supported site in a widget.", "サイト追加で URL を入力すると、対応サイトをウィジェットにできます。"},
}

// A how-to request never opens a widget or changes a setting. The UI may offer
// an explicit choice to open the documented widget after answering.
func mimiAsksWidgetHelp(raw string) bool {
	s := chatNormalizeRoute(raw)
	for _, cue := range []string{"怎麼用", "怎麼使用", "怎麼操作", "怎麼設定", "怎麼看", "如何", "怎么用", "怎么使用", "怎么操作", "怎么设置", "怎么看", "用途", "做什麼", "做什么", "what does", "what is", "what can", "how do", "how to", "how can", "使い方", "何ができ", "どう使", "とは"} {
		if strings.Contains(s, cue) {
			return true
		}
	}
	return false
}
func mimiWidgetHelp(raw string) (string, mimiChatLine, bool) {
	if !mimiAsksWidgetHelp(raw) {
		return "", mimiChatLine{}, false
	}
	ids := chatMatches(raw)
	if len(ids) != 1 {
		return "", mimiChatLine{}, false
	}
	id := ids[0]
	if id == "YouTube" {
		id = "youtube"
	}
	line, ok := mimiWidgetGuide[id]
	return ids[0], line, ok
}

func mimiToolSuggestionQuestion(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	for _, prefix := range []string{"找工具：", "找工具:", "推薦工具：", "推荐工具：", "recommend a widget:", "おすすめのツール："} {
		if strings.HasPrefix(strings.ToLower(raw), prefix) {
			return mimiBoundText(strings.TrimSpace(raw[len(prefix):]), 120), true
		}
	}
	return "", false
}

// The model can only suggest one built-in ID. Its raw output is neither shown
// nor sent to the action parser. The existing widget button requires a click.
func mimiModelWidgetID(raw string) string {
	id := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := mimiWidgetGuide[id]; !ok {
		return ""
	}
	if id == "youtube" {
		return "YouTube"
	}
	return id
}
