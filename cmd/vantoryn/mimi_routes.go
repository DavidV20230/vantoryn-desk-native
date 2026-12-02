package main

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Natural-language aliases are limited to local widget routes. Merely naming
// a tool never changes its settings, runs cleanup, or reads the clipboard.
var chatTools = []struct {
	id    string
	words string
}{
	{"dock", "控制中心|控制台|控制臺|音量面板|音量控制|音量調高|音量调高|音量調低|音量调低|音訊輸出|音频输出|音量太大|音量太小|聲音太大|声音太大|聲音太小|声音太小|輸出裝置|输出设备|喇叭設定|扬声器设置|麥克風|麦克风|收音裝置|收音设备|microphone|mic settings|microphone settings|マイク|換耳機|换耳机|切耳機|切耳机|桌面快捷設定|control center|quick settings|sound settings|volume mixer|sound output|audio output|audio controls|turn down the volume|音量調整|出力デバイス|オーディオ設定|コントロールセンター"},
	{"clock", "鬧鐘|闹钟|叫我起床|起床提醒|起床要提醒|起床提醒我|定個提醒|定个提醒|設提醒|设提醒|時鐘與提醒|时钟与提醒|時鐘|时钟|幾點|几点|alarm|reminder|wake me|clock|アラーム|時計|リマインダー|起こして"},
	{"crypto", "比特幣|比特币|乙太幣|以太幣|以太币|以太坊|加密貨幣|加密货币|加密幣|加密币|虛擬貨幣|虚拟货币|數位貨幣|数字货币|幣價|币价|幣圈|币圈|btc|eth|solana|dogecoin|bitcoin|ethereum|crypto|cryptocurrency|暗号資産|仮想通貨|ビットコイン|イーサリアム|コイン価格"},
	{"weather", "天氣|天気|天气|下雨|氣溫|气温|降雨|雨傘|雨伞|帶傘|带伞|會冷嗎|会冷吗|外面冷|外面熱|外面热|幾度|几度|weather|forecast|rain|umbrella|temperature outside|雨かな|雨が降|傘いる"},
	{"news", "新聞|新闻|頭條|头条|時事|时事|快訊|快讯|有什麼大事|有什么大事|發生什麼大事|发生什么大事|最近有什麼消息|最近有什么消息|news|headlines|current events|top stories|ニュース|ヘッドライン|時事ニュース|話題になって"},
	{"workbench", "效能工作台|性能工作台|低配模式|低階模式|動畫降級|轻量模式|輕量模式|performance workbench|low motion mode|performance settings|パフォーマンス作業台|軽量モード"},
	{"system", "顯卡|显卡|顯示卡|显示卡|處理器|处理器|cpu|vram|記憶體|内存|系統監控|系统监控|資源監視|资源监视|電腦效能|电脑性能|電腦卡|电脑卡|我的電腦好慢|我的电脑好慢|網路速度|网速|網速|網路卡|网络卡|延遲多少|延迟多少|硬體監控|硬件监控|system monitor|system stats|resource monitor|gpu|ram|memory usage|network speed|ping|computer is slow|メモリ|システム監視|PCの動作が重い|ネット速度"},
	{"gaming", "fps|掉幀|掉帧|掉格|遊戲效能|游戏性能|遊戲卡|游戏卡|遊戲怎麼這麼卡|游戏怎么这么卡|遊戲跑不順|游戏跑不顺|遊戲很頓|游戏很卡|遊戲延遲|游戏延迟|打遊戲好卡|打游戏好卡|打遊戲很卡|打游戏很卡|幀率|帧率|framerate|frame rate|game lag|game is lagging|game performance|gaming performance|ゲーム性能|フレームレート|ゲームが重い|ゲームがカク"},
	{"cleaner", "自動清理|自动清理|磁碟清理|磁盘清理|清理工具|暫存檔|临时文件|磁碟空間|磁盘空间|硬碟空間|硬盘空间|垃圾檔|垃圾文件|空間不足|空间不足|硬碟快滿|硬盘快满|c槽快滿|c盘快满|disk space|free space|cleanup|disk cleanup|temporary files|disk is full|drive is full|ディスク容量|ディスククリーンアップ|一時ファイル|容量が足り"},
	{"todo", "待辦|待办|待完成|任務清單|任务清单|工作清單|工作清单|代辦事項|代办事项|清單還有|清单还有|to do list|todo|to-do|tasks|checklist|task list|タスク|やること|チェックリスト"},
	{"note", "筆記|笔记|便條|便条|便利貼|便利贴|備忘|备忘|記事本|记事本|隨手記|随手记|記個東西|记个东西|記東西|记东西|想寫點東西|想写点东西|想記一下|想记一下|note|notes|notepad|scratchpad|sticky note|jot something down|メモ|ノート|付箋"},
	{"focus", "專注|专注|計時|计时|倒數|倒数|番茄鐘|番茄钟|想認真工作|想认真工作|我要開始工作|我要开始工作|陪我讀書|陪我读书|focus|timer|pomodoro|start a study session|help me study|集中|タイマー|ポモドーロ"},
	{"calendar", "月曆|月历|日曆|日历|行事曆|行事历|星期幾|星期几|看行程|看一下行程|有約嗎|有约吗|我的行程|今天的行程|明天的行程|排程|日程安排|我的日程|calendar|schedule|appointments|カレンダー|予定表|今日の予定|明日の予定"},
	{"dnd", "勿擾|勿扰|通知設定|通知设置|通知太多|通知一直跳|少一點通知|少一点通知|不被打擾|不被打扰|不要通知打擾|不要通知打扰|暫停通知|暂停通知|do not disturb|notifications|quiet mode|silence alerts|too many notifications|通知を止め|通知設定|通知が多すぎ|おやすみモード"},
	{"stocks", "股市|股票|台股|美股|個股|个股|股票走勢|股票走势|股價|股价|股票行情|自選股|自选股|台積電|台积电|鴻海|鸿海|英偉達|英伟达|輝達|辉达|stock|stocks|stock market|share price|stock price|watchlist|ticker|nvidia|tsmc|株価|株式|個別株|銘柄"},
	{"market", "市場與指數|市场与指数|市場指數|市场指数|市場總覽|市场总览|整體市場|整体市场|市場概況|市场概况|加權指數|加权指数|台股大盤|台股大盘|美股大盤|美股大盘|市場大盤|市场大盘|指數|指数|大盤|大盘|納斯達克|纳斯达克|那斯達克|道瓊|道琼|標普|标普|market overview|market indexes|market indices|index performance|markets and indices|indices|indexes|nasdaq|dow jones|s&p 500|市場指数|日経平均|株価指数|マーケット概況"},
	{"report", "遊戲效能報告|游戏性能报告|遊戲報告|游戏报告|跑分報告|跑分报告|幀率報告|帧率报告|fps report|game performance report|gaming report|benchmark report|ゲーム性能レポート|ベンチマーク結果"},
	{"YouTube", "youtube"},
	{"web_add", "新增網站|新增网站|加入自訂網站|添加自定义网站|新增網址小工具|添加网址小工具|新增一個網頁工具|新增一个网页工具|add a website|add website|add a web widget|website widget setup|ウェブサイトを追加|サイトを追加"},
}

func asciiToken(ch byte) bool { return ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' || ch == '_' }
func chatWordIndexFrom(s, word string, pos int) int {
	isASCII := word[0] < 0x80 && word[len(word)-1] < 0x80
	for pos < len(s) {
		i := strings.Index(s[pos:], word)
		if i < 0 {
			return -1
		}
		i += pos
		j := i + len(word)
		if !isASCII || (i == 0 || !asciiToken(s[i-1])) && (j == len(s) || !asciiToken(s[j])) {
			return i
		}
		pos = i + 1
	}
	return -1
}

func chatNormalizeRoute(raw string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r >= 0xFF01 && r <= 0xFF5E {
			return r - 0xFEE0
		}
		if r == '’' || r == '‘' {
			return '\''
		}
		if unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, raw)), " "))
}

var mimiTickerQuery = regexp.MustCompile(`(?:^(?:看|查|開|开|搜尋|搜索|show|look up|check|ticker)\s*[a-z]*[0-9]{4,6}[a-z]?(?:\s+please)?[.!?。？]?$|\b(?:ticker|symbol)\s+[a-z]{1,6}\b)`)

type chatAlias struct{ id, word string }

var mimiAliases = func() []chatAlias {
	var out []chatAlias
	for _, entry := range chatTools {
		for _, w := range strings.Split(entry.words, "|") {
			out = append(out, chatAlias{entry.id, chatNormalizeRoute(w)})
		}
	}
	return out
}()

func chatMatches(raw string) []string {
	s := chatNormalizeRoute(raw)
	type match struct {
		id         string
		start, end int
	}
	var found []match
	for _, alias := range mimiAliases {
		for p := chatWordIndexFrom(s, alias.word, 0); p >= 0; p = chatWordIndexFrom(s, alias.word, p+len(alias.word)) {
			found = append(found, match{alias.id, p, p + len(alias.word)})
		}
	}
	if mimiTickerQuery.MatchString(s) {
		found = append(found, match{"stocks", 0, len(s)})
	}
	// Longest overlapping phrase wins; e.g. 台股大盤 → indices, but
	// 台股跟大盤 leaves two real options. Distinct tools keep mention order.
	sort.SliceStable(found, func(i, j int) bool { return (found[i].end - found[i].start) > (found[j].end - found[j].start) })
	var selected []match
	for _, candidate := range found {
		overlaps := false
		for _, other := range selected {
			if candidate.start < other.end && other.start < candidate.end {
				overlaps = true
				break
			}
		}
		if !overlaps {
			selected = append(selected, candidate)
		}
	}
	sort.SliceStable(selected, func(i, j int) bool { return selected[i].start < selected[j].start })
	var ids []string
	for _, m := range selected {
		seen := false
		for _, id := range ids {
			if id == m.id {
				seen = true
				break
			}
		}
		if !seen {
			ids = append(ids, m.id)
		}
	}
	return ids
}

// A clear correction after a negative instruction can request a different
// read-only tool, but must itself be positive and have a matched widget.
func chatRouteText(raw string) string {
	s := chatNormalizeRoute(raw)
	for _, cue := range []string{"改成開", "改成开", "改看", "改開", "改开", "換成看", "换成看", "instead open ", "instead show ", "but open ", "but show ", "代わりに", "ではなく"} {
		if i := strings.LastIndex(s, cue); i > 0 && chatDoNotExecute(s[:i]) {
			next := strings.TrimSpace(s[i+len(cue):])
			if next != "" && !chatDoNotExecute(next) && len(chatMatches(next)) == 1 {
				return next
			}
		}
	}
	return raw
}
