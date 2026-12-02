//go:build windows

package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func mimiSmallTalk(raw string) (mimiChatLine, bool) {
	switch chatNormalizeRoute(raw) {
	case "你是誰", "你是谁", "你叫什麼名字", "who are you", "what's your name", "あなたは誰", "名前は":
		return mimiChatLine{"我是咪咪，可以幫你開工具、記東西，也可以陪你聊兩句。", "我是咪咪，可以帮你开工具、记东西，也可以陪你聊两句。", "I’m Mimi. I can open your tools, jot things down, or just say hi.", "ミミだよ。ツールを開いたり、メモを取ったりできるよ。"}, true
	case "我回來了", "我回来了", "我到家了", "i'm back", "i'm home", "ただいま":
		return mimiChatLine{"回來啦。要接著做剛才的事，還是先休息？", "回来啦。要接着做刚才的事，还是先休息？", "Welcome back. Pick up where you left off, or take a breather?", "おかえり。さっきの続きをする？それともひと休み？"}, true
	case "晚安", "我要睡了", "我要去睡了", "good night", "goodnight", "おやすみ", "おやすみなさい":
		return mimiChatLine{"晚安，今天就到這裡吧。", "晚安，今天就到这里吧。", "Good night. Let’s call it a day.", "おやすみ。今日はここまでにしよう。"}, true
	case "我好累", "好累", "今天好累", "我有點累", "我有点累", "i'm tired", "i am tired", "疲れた", "ちょっと疲れた":
		return mimiChatLine{"先歇一會吧。想休息五分鐘就說「計時 5 分鐘」。", "先歇一会吧。想休息五分钟就说“计时 5 分钟”。", "Take a breather. If you want a nudge in five minutes, say “timer for 5 minutes.”", "少し休もう。「5分のタイマーをセットして」で時間を決められるよ。"}, true
	case "我好無聊", "我好无聊", "好無聊", "好无聊", "i'm bored", "i am bored", "暇だな", "ひま":
		return mimiChatLine{"要休息一下嗎？說「泡茶」我就給你泡一杯。", "要休息一下吗？说“泡茶”我就给你泡一杯。", "Time for a break? Say “make tea” and I’ll put the kettle on.", "ひと休みする？「お茶をいれて」って言ってみて。"}, true
	case "你好嗎", "你好吗", "今天好嗎", "今天好吗", "how are you", "how are you doing", "元気", "元気ですか":
		return mimiChatLine{"我在這裡陪你。你今天過得怎麼樣？", "我在这里陪你。你今天过得怎么样？", "I’m here with you. How’s your day going?", "ここにいるよ。今日はどんな一日？"}, true
	}
	return mimiChatLine{}, false
}

func mimiChoiceCancel(raw string) bool {
	switch chatNormalizeRoute(raw) {
	case "取消", "不用了", "先不用", "都不要", "都不用", "cancel", "never mind", "nevermind", "none of those", "no thanks", "キャンセル", "やっぱりいい", "いらない":
		return true
	}
	return false
}

func mimiWalkPreference(raw string) (off, ok bool) {
	switch chatNormalizeRoute(raw) {
	case "停止自動散步", "停止自动散步", "關閉自動散步", "关闭自动散步", "別自動散步", "别自动散步", "stop auto walking", "disable auto walking", "turn off auto walk", "自動散歩をオフ":
		return true, true
	case "開啟自動散步", "开启自动散步", "恢復自動散步", "恢复自动散步", "可以自動散步了", "可以自动散步了", "enable auto walking", "turn on auto walk", "自動散歩をオン":
		return false, true
	}
	return false, false
}

func (a *Application) mimiTryWalk() string {
	p := &a.mimiPet
	if p.beginWalk(time.Now(), true) {
		return uiPick("我去走一小圈。", "我去走一小圈。", "I’ll take a little walk.", "少し歩いてくるね。")
	}
	switch {
	case p.locked:
		return uiPick("位置鎖住了，先用右鍵解除鎖定，我才能走。", "位置锁住了，先用右键解除锁定，我才能走。", "My position is locked. Unlock it in my right-click menu so I can walk.", "位置が固定されているよ。右クリックメニューで解除してね。")
	case p.reduce:
		return uiPick("目前是減少動畫模式，先不散步。", "目前是减少动画模式，先不散步。", "I’ll stay put while reduced motion is on.", "動きを減らす設定なので、今は散歩しないよ。")
	case p.spriteGirl:
		return uiPick("散步是四腳黑貓的動作。右鍵變回黑貓後再試。", "散步是四脚黑猫的动作。右键变回黑猫后再试。", "Walking is a black cat action. Switch back from the right-click menu and try again.", "お散歩は黒猫のしぐさだよ。右クリックで黒猫に戻してから試してね。")
	default:
		return uiPick("現在還走不了，等一下再試。", "现在还走不了，等一下再试。", "I can’t start walking right now. Try again in a moment.", "今は歩き出せないよ。少し待ってから試してね。")
	}
}

func (a *Application) mimiSetChatWalk(off bool) string {
	p := &a.mimiPet
	if p.walkOff != off {
		p.runDialogueAction(a, 25, petDlg.anchor)
	}
	if p.walkOff != off {
		return uiPick("這次沒能儲存散步設定。", "这次没能保存散步设置。", "I couldn’t save that walking setting.", "散歩の設定を保存できなかったよ。")
	}
	if off {
		return uiPick("自動散步已關閉。", "自动散步已关闭。", "Auto-walk is off.", "自動散歩はオフだよ。")
	}
	return uiPick("自動散步已開啟。", "自动散步已开启。", "Auto-walk is on.", "自動散歩はオンだよ。")
}

// A capability question offers the tool instead of opening it just because
// the tool name appears in the sentence.
func (a *Application) mimiExplainCapability(raw string) (string, bool) {
	q := chatNormalizeRoute(raw)
	var name string
	for _, prefix := range []string{"你會開", "你会开", "do you know how to open "} {
		if n, ok := strings.CutPrefix(q, prefix); ok {
			name = strings.TrimSpace(n)
			break
		}
	}
	if n, ok := strings.CutSuffix(q, "を開ける"); ok {
		name = n
	}
	if name == "" || chatSocial(q) == "help" {
		return "", false
	}
	name = strings.TrimSpace(strings.TrimRight(name, "嗎吗"))
	var ids []string
	for _, alias := range mimiAliases {
		if alias.word == name {
			ids = mimiMergeTools(ids, []string{alias.id})
		}
	}
	c := a.store.Snapshot()
	for _, id := range state.PickerOrder(c) {
		if name == chatNormalizeRoute(state.WidgetTitle(c, id)) {
			ids = mimiMergeTools(ids, []string{id})
		}
	}
	ids = mimiMergeTools(ids, mimiSavedSiteMatches(name, c))
	if len(ids) == 0 {
		return uiPick("這個不在我的清單裡。我能開這裡的小工具和你已新增的網站。", "这个不在我的列表里。我能开这里的小工具和你已添加的网站。", "That isn’t on my list. I can open built-in tools and sites you’ve saved here.", "一覧にないよ。内蔵ツールか登録済みのサイトなら開けるよ。"), true
	}
	petDlg.choices = ids[:min(3, len(ids))]
	if len(ids) > 1 {
		return uiPick("有幾個符合。你指的是哪個？", "有几个符合。你指的是哪个？", "A few match. Which did you mean?", "候補がいくつかあるよ。どれのこと？"), true
	}
	return fmt.Sprintf(uiPick("會，要現在開「%s」嗎？", "会，要现在开“%s”吗？", "Yes. Open %s now?", "%sを開けるよ。今開く？"), a.mimiToolTitle(ids[0])), true
}

func mimiChatManageIntent(line string) (uintptr, bool) {
	switch line {
	case "安靜模式", "安静模式", "quiet mode", "静かモード", "静かモードにして":
		return 111, true
	case "日常模式", "daily mode", "日常モード", "日常モードにして":
		return 110, true
	case "活潑模式", "活泼模式", "playful mode", "元気モード", "元気モードにして":
		return 112, true
	case "鎖定位置", "锁定位置", "lock position", "位置を固定":
		return 118, true
	case "解除鎖定位置", "解除锁定位置", "解除位置鎖定", "解除位置锁定", "unlock position", "位置の固定を解除":
		return 119, true
	}
	return 0, false
}

func (a *Application) mimiChatManage(id uintptr) string {
	p := &a.mimiPet
	if id <= 112 {
		if p.presence.profile != int(id-110) {
			a.mimiPetMenuAction(id, POINT{})
		}
		if p.presence.profile == int(id-110) {
			switch id {
			case 111:
				return uiPick("已切換安靜模式，不會主動開口或散步。", "已切换安静模式，不会主动开口或散步。", "Quiet mode is on. No unsolicited chat or wandering.", "静かモードにしたよ。自分から話しかけたり散歩したりしないよ。")
			case 110:
				return uiPick("已切換日常模式。", "已切换日常模式。", "Daily mode is on.", "日常モードにしたよ。")
			case 112:
				return uiPick("已切換活潑模式，散步會更頻繁。", "已切换活泼模式，散步会更频繁。", "Playful mode is on. I’ll move a little more often.", "元気モードにしたよ。待機中にもう少し動くね。")
			}
		}
	} else {
		want := id == 118
		if p.locked != want {
			p.runDialogueAction(a, 18, POINT{})
		}
		if p.locked == want {
			if want {
				return uiPick("位置已鎖定。", "位置已锁定。", "Position locked.", "位置を固定したよ。")
			}
			return uiPick("位置已解鎖，可以拖動我了。", "位置已解锁，可以拖动我了。", "Position unlocked. You can drag me again.", "固定を解除したよ。もうドラッグできるよ。")
		}
	}
	return uiPick("這次沒能儲存設定，沒有變更。", "这次没能保存设置，没有更改。", "I couldn’t save the setting; it hasn’t changed.", "設定を保存できなかったよ。変更はしていないよ。")
}
