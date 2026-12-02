package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"time"
)

type focusGuideStep struct {
	id          string
	title, body guideText
}

func focusText(tw, cn, en, jp string) guideText { return guideText{tw, cn, en, jp} }

var focusGuidePages = []focusGuideStep{
	{"@intro", guidePages[0].title, focusText("我是咪咪。每次只亮一個功能；看完說明，按右下角往下一個。這趟不會更改你的設定。", "我是咪咪。每次只亮一个功能；看完说明，点右下角去下一个。这次不会更改设置。", "I’m Mimi. I’ll light up one feature at a time. Read along and choose Next; the tour won’t change your settings.", "ミミだよ。機能を一つずつ照らすね。説明を読んだら「次へ」。設定は変えないよ。")},
	{"dock", guideText{}, focusText("這是桌面快捷入口，可回到工具選擇、展開工具，或結束小工具。", "这是桌面快捷入口，可返回工具选择、展开工具或退出。", "Return to the picker, expand your widgets, or exit from one desktop shortcut.", "ツール選択に戻る、ツールを展開する、終了する操作をまとめた入口だよ。")},
	{"clock", guideText{}, focusText("在桌面看時間和日期；打開詳細面板可設定提醒。", "在桌面看时间和日期；打开详情可设置提醒。", "See the time and date at a glance. Open the details to set a reminder.", "時刻と日付を表示するよ。詳細画面からリマインダーを設定できるよ。")},
	{"crypto", guideText{}, focusText("搜尋幣種，查看美元現貨報價與走勢。資料更新時間會顯示在工具內。", "搜索币种，查看美元现货报价和走势。工具会显示更新时间。", "Search coins and check USD spot prices and charts. The widget shows when data was fetched.", "コインを検索して米ドル建ての現物価格とチャートを確認。データの取得時刻も表示するよ。")},
	{"weather", guideText{}, focusText("搜尋城市或輸入座標，看當前天氣、逐時變化與未來幾天的預報。", "搜索城市或输入坐标，查看当前天气、逐小时变化和未来几天的预报。", "Look up a city or enter coordinates for current conditions, hourly changes, and the forecast.", "都市名や座標から現在の天気、時間ごとの変化、数日先の予報を確認できるよ。")},
	{"news", guideText{}, focusText("瀏覽新聞標題、依關鍵字搜尋，點開可前往原始來源。", "浏览新闻标题、按关键词搜索，点击可以打开原始来源。", "Browse headlines, search by keyword, and open stories at their original source.", "見出しを眺めたり、キーワードで検索したり、配信元の記事を開いたりできるよ。")},
	{"system", guideText{}, focusText("查看電腦的 CPU、記憶體和磁碟狀態，找出哪一項資源正在吃緊。", "查看电脑的 CPU、内存和磁盘状态，找出哪项资源正在吃紧。", "Check CPU, memory, and disk activity to see which resources are under load.", "CPU、メモリ、ディスクの状況を見て、負荷のかかっている項目を確認できるよ。")},
	{"gaming", guideText{}, focusText("看遊戲效能。FPS 需要成功偵測並擷取遊戲；網路延遲可直接查看。", "查看游戏性能。FPS 需要成功检测和采集游戏；网络延迟可以直接查看。", "Check game performance. FPS appears when capture succeeds; network latency can be viewed separately.", "ゲームの動作を確認。FPS は計測に成功したときに表示し、ネット遅延は別に確認できるよ。")},
	{"cleaner", guideText{}, focusText("檢查可清理的暫存檔。先看結果，再決定是否清理。", "检查可清理的临时文件。先看结果，再决定是否清理。", "Scan for temporary files first, review the results, then decide whether to clean them.", "一時ファイルを調べるよ。結果を見てから、削除するか決められるよ。")},
	{"workbench", guideText{}, focusText("檢查電腦資源與 Vantoryn 本身的負載，查看可用的效能選項。", "检查电脑资源和 Vantoryn 本身的负载，查看可用的性能选项。", "Inspect resource use and Vantoryn’s own load, then review available performance options.", "PC と Vantoryn 自体の負荷を確認し、使えるパフォーマンス設定を見られるよ。")},
	{"todo", guideText{}, focusText("新增今天要做的事、設定優先順序，做完就打勾。", "添加今天要做的事、设置优先级，完成后打勾。", "Add today’s tasks, set priorities, and check items off when they’re done.", "今日のタスクを追加し、優先度を決めて、終わったらチェックを入れよう。")},
	{"note", guideText{}, focusText("把臨時想到的事記下來。文字會自動儲存，下次打開可以接著寫。", "把临时想到的事记下来。文字会自动保存，下次打开可以接着写。", "Jot down ideas. Notes save automatically so you can pick up where you left off.", "思いついたことをメモしよう。自動保存されるので、次に開いたら続きから書けるよ。")},
	{"focus", guideText{}, focusText("設定專注和休息時間，讓計時器提醒你什麼時候停下休息。", "设置专注和休息时间，让计时器提醒你什么时候休息。", "Set focus and break intervals, then let the timer tell you when to take a break.", "集中と休憩の時間を決めよう。タイマーが休憩するタイミングを知らせるよ。")},
	{"calendar", guideText{}, focusText("在桌面翻查日期與月份。地區適用的假日會依支援資料顯示。", "在桌面查看日期和月份。各地区的节日按支持的数据展示。", "Browse dates and months. Regional holidays appear where supported.", "日付や月を確認できるよ。対応する地域では祝日も表示するよ。")},
	{"dnd", guideText{}, focusText("需要安靜時，可用這裡操作 Windows 通知；先看清楚何時結束。", "需要安静时，可在这里管理 Windows 通知；先确认何时结束。", "Manage Windows notifications when you need quiet. Check when the quiet period will end.", "静かに作業したいときに Windows の通知を管理できるよ。終了時刻も確認してね。")},
	{"stocks", guideText{}, focusText("找股票或市場指數、看走勢，也可把常追的標的加入清單。", "搜索股票或市场指数，查看走势，也可以加入自选列表。", "Find stocks and market indexes, check charts, and keep favorites in a watchlist.", "株式や指数を探してチャートを確認。よく見る銘柄はウォッチリストに追加できるよ。")},
	{state.YouTubeWidgetID, guideText{}, focusText("在桌面搜尋影片，或貼上 YouTube 連結。想看自己的訂閱時，用「我的 YouTube」開啟瀏覽器。", "在桌面搜索视频，或粘贴 YouTube 链接。要查看自己的订阅，请用“我的 YouTube”打开浏览器。", "Search or paste a YouTube link. Use My YouTube to open your subscriptions in the browser.", "動画を検索するか YouTube のリンクを貼り付けよう。登録チャンネルは「マイ YouTube」からブラウザーで開けるよ。")},
	{"web_add", guideText{}, focusText("把常用網站加成獨立小工具。輸入網站網址後再選它的圖示。", "把常用网站添加为独立小工具。填写网址后再选择图标。", "Add a frequently used site as its own widget. Enter its address and pick an icon.", "よく使うサイトを独立したツールにできるよ。URL とアイコンを選ぼう。")},
	{"@practice", focusText("開啟小工具", "打开小工具", "Open your widgets", "ツールを開こう"), focusText("在原本的清單勾選一個或多個工具，再按右下角「開啟已選」。", "在原本的列表勾选一个或多个工具，再点“开启已选”。", "Pick widgets from the list, then click Launch.", "通常のリストで一つ以上選び、起動ボタンを押してね。")},
}

func (g *mimiGuide) totalPages() int {
	if g.spot != nil {
		return len(focusGuidePages)
	}
	return guideSteps
}
func (g *mimiGuide) focusID() string { return focusGuidePages[g.step].id }
func (g *mimiGuide) guidePage() guideCopy {
	if g.spot == nil {
		return guidePages[g.step]
	}
	q := focusGuidePages[g.step]
	title := q.title
	if title[0] == "" {
		c := state.Defaults()
		if g.a != nil && g.a.store != nil {
			c = g.a.store.Snapshot()
		}
		name := uiCompactWidget(c, q.id)
		title = guideText{name, name, name, name}
	}
	tip := focusText("只有框內是這一步介紹的功能。", "只有框内是这一步介绍的功能。", "The outline marks the feature in this step.", "枠内がこのステップの機能だよ。")
	switch q.id {
	case "@intro":
		tip = guidePages[0].tip
	}
	return guideCopy{title, q.body, tip}
}
func (g *mimiGuide) focusLabel(id int) string {
	switch id {
	case guideSkip:
		return uiPick("跳過導覽", "跳过导览", "Skip tour", "スキップ")
	case guideBack:
		if g.step > 0 {
			return uiPick("上一步", "上一步", "Back", "戻る")
		}
	case guideNext:
		if g.step == 0 {
			return uiPick("開始導覽", "开始导览", "Start tour", "案内を始める")
		}
		if g.step == g.totalPages()-1 {
			return "" // use the original picker controls
		}
		return uiPick("下一個功能", "下一个功能", "Next feature", "次の機能")
	}
	return ""
}
func (g *mimiGuide) focusAction(id int) {
	switch id {
	case guideSkip:
		g.close(false)
		return
	case guideBack:
		if g.step == 0 {
			return
		}
		g.step--
	case guideNext:
		if g.step == g.totalPages()-1 {
			return
		}
		g.step++
	default:
		return
	}
	if id == guideNext || id == guideBack {
		g.started = time.Now()
	}
	// Publish the prompt and native controls independently of DWM/shade and
	// mascot rendering. The page never waits for an animation to finish.
	g.layoutSpotlight(time.Now(), false)
	g.refresh()
	pUpdateWindow.Call(g.h)
	g.queueSpotlight()
	if g.focusID() == "@practice" {
		pSetFocus.Call(g.a.hwnd)
	} else if g.label(id) == "" {
		pSetFocus.Call(g.b[guideNext])
	}
}
func tourUnion(a, b pickerRect) pickerRect {
	if a.W == 0 {
		return b
	}
	if b.W == 0 {
		return a
	}
	x, y := min(a.X, b.X), min(a.Y, b.Y)
	return pickerRect{x, y, max(a.X+a.W, b.X+b.W) - x, max(a.Y+a.H, b.Y+b.H) - y}
}
func (g *mimiGuide) activeFocusTarget(k pickerGeometry, w int, c state.Config) pickerRect {
	a := g.a
	s := func(n int) int { return pickerS(k, n) }
	var group pickerRect
	switch g.focusID() {
	case "@intro":
		return k.guideButtonRect()
	case "@launch":
		return k.launchRect()

	case "@theme":
		return pickerRect{w - s(198), s(17), s(128), s(34)}
	case "@language":
		return k.languageButtonRect()
	case "@grid":
		return k.gridToggleRect()
	case "@opacity":
		r := k.opacityCaptionRect()
		return tourUnion(r, pickerRect{k.OpacityX - 5, k.OpacityY - 4, k.OpacityW + 10, 14})
	case "@mimi":
		return mimiCardTogglePill(k.mimiCardRect())
	case "@all":
		return pickerRect{k.CenterX, k.FooterY, s(162), s(35)}
	case "@quit":
		return k.shutdownRect()
	case "@size", "@modes", "@startup", "@accent", "@reset":
		bounds := pickerRect{k.LeftX, k.LeftContentTop, k.LeftW, k.LeftContentBottom - k.LeftContentTop}
		switch g.focusID() {
		case "@size":
			group = tourUnion(k.presetRect(0, 0), k.presetRect(3, 0))
		case "@modes":
			for i := range pickerModes {
				group = tourUnion(group, k.modeRect(i, 0))
			}
		case "@accent":
			for i := range pickerColors {
				group = tourUnion(group, k.studioSwatchRect(i, 0))
			}
		case "@reset":
			group = k.resetRect(0)
		default:
			group = k.startupRect(0)
		}
		off := a.pickerLeftScroll
		if group.Y-off < bounds.Y {
			off = group.Y - bounds.Y - 4
		}
		if group.Y+group.H-off > bounds.Y+bounds.H {
			off = group.Y + group.H - (bounds.Y + bounds.H) + 4
		}
		a.pickerLeftScroll = k.clampLeftScroll(off)
		group.Y -= a.pickerLeftScroll
		return intersectComicRect(group, bounds)
	}
	clip := pickerRect{k.CenterX, k.GridTop, k.CenterW, k.GridBottom - k.GridTop}
	for i, id := range state.PickerOrder(c) {
		if id != g.focusID() && !(g.focusID() == "@min" && id == "dock") {
			continue
		}
		x, y, cw, ch := k.at(i, 0)
		off := a.pickerScroll
		if y-off < clip.Y {
			off = y - clip.Y - 4
		}
		if y+ch-off > clip.Y+clip.H {
			off = y + ch - clip.Y - clip.H + 4
		}
		a.pickerScroll = k.scroll(off, 0)
		return intersectComicRect(pickerRect{x, y - a.pickerScroll, cw, ch}, clip)
	}
	return clip
}

var guideEnableWindow = user32.NewProc("EnableWindow")
