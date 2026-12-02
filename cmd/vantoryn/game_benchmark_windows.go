//go:build windows && amd64

package main

import (
	"fmt"
	"time"
	"unsafe"
)

type gameBenchmark struct {
	open, running, focusLean, auto      bool
	readyAt                             time.Time
	slot                                int
	till                                time.Time
	worker, baselineWorker              *pmServiceWorker
	pid, baselinePID                    uint32
	cutoff, chain, baselineChain, epoch uint64
	series                              benchSeries
	scores                              [2]benchScore
	modes                               [2]bool
	title, baselineTitle, status        string
}

func benchLink(w int) pickerRect { return pickerRect{w - 169, 66, 55, 30} }
func benchBack(w int) pickerRect { return pickerRect{w - 108, 66, 90, 30} }
func benchActions(w, h int) [2]pickerRect {
	half := (w - 42) / 2
	return [2]pickerRect{{17, h - 49, half, 34}, {25 + half, h - 49, half, 34}}
}
func benchSingleAction(w, h int) pickerRect { return pickerRect{17, h - 49, w - 34, 34} }
func (a *Application) beginAutomaticBenchmark(now time.Time) {
	b := &a.gameBench
	if a.gameTargetPID != 0 && a.pmFPSWorker == nil && pmRunServiceExists() {
		a.pmLastTry = time.Time{}
		a.stepPMService()
	}
	b.auto = true
	a.startGameBenchmark(0, now)
	if !b.running {
		b.auto = false
		return
	}
	b.readyAt = time.Time{}
	b.scores = [2]benchScore{}
	b.modes = [2]bool{}
	b.baselineTitle = ""
	a.syncGameFocus(a.gameFocusArmed)
}
func (a *Application) advanceAutomaticBenchmark(now time.Time) {
	b := &a.gameBench
	if !b.auto || b.running {
		return
	}
	if b.status == "A" {
		a.startGameBenchmark(1, now)
		if b.running {
			b.readyAt = now.Add(900 * time.Millisecond)
		}
	}
	if !b.running {
		b.auto = false
		b.readyAt = time.Time{}
	}
	a.syncGameFocus(a.gameFocusArmed)
}
func (a *Application) cancelAutomaticBenchmark() {
	b := &a.gameBench
	if !b.running {
		return
	}
	b.finish("cancel")
	b.auto = false
	b.readyAt = time.Time{}
	a.syncGameFocus(a.gameFocusArmed)
}

func (a *Application) clickGameBenchmark(hwnd uintptr, w, h, x, y int) bool {
	b := &a.gameBench
	if !b.open {
		if a.gameTelemetry.history.visible || !benchLink(w).contains(x, y) {
			return false
		}
		b.open = true
		invalidate(hwnd)
		return true
	}
	if benchBack(w).contains(x, y) {
		b.open = false // sampling continues while the panel is not in the foreground
		invalidate(hwnd)
		return true
	}
	if benchSingleAction(w, h).contains(x, y) {
		if b.running {
			a.cancelAutomaticBenchmark()
		} else {
			a.beginAutomaticBenchmark(time.Now())
			if b.running && a.gameTargetHWND != 0 && benchWindowOwner(a.gameTargetHWND) != 0 && a.gameTargetAvailable() {
				pSetForegroundWindow.Call(a.gameTargetHWND)
			}
		}
		invalidate(hwnd)
	}
	return true
}

func (a *Application) startGameBenchmark(slot int, now time.Time) {
	b := &a.gameBench
	pid, s := a.gameTargetPID, a.pmFPSWorker
	switch {
	case slot != 0 && b.scores[0].frames == 0:
		b.status = "baseline"
	case pid == 0:
		b.status = "target"
	case s == nil || s.pid != pid || !b.auto && !a.livePMServiceFPS().Active:
		b.status = "service"
	case slot != 0 && (pid != b.baselinePID || s != b.baselineWorker):
		b.status = "mismatch"
	default:
		b.running, b.slot, b.pid, b.worker = true, slot, pid, s
		b.title = a.gameTargetTitle
		b.till = now.Add(55 * time.Second)
		b.cutoff, b.chain, b.epoch = 0, 0, 0
		b.series = benchSeries{}
		b.status = "armed"
		s.benchmarkSampling.Store(true)
	}
}

func (b *gameBenchmark) finish(status string) {
	if b.worker != nil {
		b.worker.benchmarkSampling.Store(false)
	}
	b.running, b.worker, b.status = false, nil, status
	b.series = benchSeries{} // results retain summaries, not raw frames
}

func (a *Application) stepGameBenchmark(now time.Time) {
	b := &a.gameBench
	if !b.running {
		return
	}
	switch {
	case a.handles["gaming"] == 0 || b.pid == 0 || a.gameTargetPID != b.pid || b.worker != a.pmFPSWorker:
		b.finish("mismatch")
	case !now.Before(b.till):
		b.finish("timeout")
	default:
		if b.cutoff != 0 && !a.benchmarkTargetForeground(b.pid) {
			if b.auto {
				b.restartStage("paused")
			} else {
				b.finish("foreground")
			}
		}
	}
	if !b.running {
		a.advanceAutomaticBenchmark(now)
	}
	if !b.running && b.open && a.handles["gaming"] != 0 {
		invalidate(a.handles["gaming"])
	}
}

func (a *Application) benchmarkTargetForeground(pid uint32) bool {
	hwnd, _, _ := getForegroundWindow.Call()
	return pid != 0 && hwnd != 0 && (hwnd == a.gameTargetHWND || benchWindowOwner(hwnd) == pid)
}

// Keep the other finished phase, but never splice disconnected batches into
// a result. A new contiguous 20-second measurement starts at a fresh cutoff.
func (b *gameBenchmark) restartStage(status string) {
	b.cutoff, b.chain, b.epoch = 0, 0, 0
	b.series = benchSeries{}
	b.status = status
}
func benchWindowOwner(hwnd uintptr) uint32 {
	var owner uint32
	if hwnd != 0 {
		getWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&owner)))
	}
	return owner
}

func (a *Application) observeGameBenchmark(s *pmServiceWorker, v pmServiceResult, now time.Time) {
	b := &a.gameBench
	if !b.running || b.worker != s || b.pid != s.pid || a.gameTargetPID != b.pid || v.epoch != s.epoch || !now.Before(b.till) {
		return
	}
	if now.Before(b.readyAt) {
		return
	}
	status, second := b.status, b.series.elapsedMS()/1000
	if b.auto && a.benchmarkTargetForeground(b.pid) {
		a.syncGameFocus(a.gameFocusArmed)
	}
	b.ingest(v, a.benchmarkTargetForeground(b.pid), a.gameFocusActive)
	a.advanceAutomaticBenchmark(now)
	if b.open && a.handles["gaming"] != 0 && (status != b.status || second != b.series.elapsedMS()/1000) {
		invalidate(a.handles["gaming"])
	}
}

func (b *gameBenchmark) ingest(v pmServiceResult, foreground, lean bool) {
	if !foreground {
		if b.auto {
			b.restartStage("paused")
		} else if b.cutoff != 0 {
			b.finish("foreground")
		}
		return
	}
	if v.benchNow == 0 || v.benchFreq == 0 || v.benchChain == 0 || len(v.benchQPC) == 0 {
		return
	}
	if b.cutoff == 0 {
		if b.auto && lean != (b.slot == 1) {
			return // never report A and B when the intended mode wasn't applied
		}
		if !b.auto && b.slot == 1 && b.baselineChain != v.benchChain {
			b.finish("mismatch")
			return
		}
		b.cutoff, b.chain, b.epoch = v.benchNow, v.benchChain, v.epoch
		b.focusLean = lean
		b.status = "recording"
		return // real focus boundary; never count pre-click or pre-focus frames
	}
	if b.chain != v.benchChain || b.epoch != v.epoch {
		if b.auto {
			b.restartStage("reacquire")
			return
		}
		b.finish("mismatch")
		return
	}
	if b.focusLean != lean {
		if b.auto {
			b.restartStage("reacquire")
			return
		}
		b.finish("mode")
		return
	}
	done, continuous := b.series.record(v.benchQPC, b.cutoff, v.benchFreq)
	if !continuous {
		if b.auto {
			b.restartStage("reacquire")
			return
		}
		b.finish("gap")
		return
	}
	if !done {
		return
	}
	score := b.series.score()
	if score.frames == 0 {
		b.finish("insufficient")
		return
	}
	b.scores[b.slot] = score
	b.modes[b.slot] = b.focusLean
	if b.slot == 0 {
		b.baselineWorker, b.baselinePID, b.baselineChain, b.baselineTitle = b.worker, b.pid, b.chain, b.title
		b.scores[1] = benchScore{}
		b.finish("A")
	} else {
		b.finish("B")
	}
}

func benchLabel(tr, sc, en, ja string) string { return uiPick(tr, sc, en, ja) }

func (a *Application) drawGameBenchmark(p *Canvas) {
	w, h := p.W, p.H
	b := &a.gameBench
	p.rounded(17, 66, w-34, 57, 9, cardAlt)
	p.rawText(benchLabel("一鍵 A/B 比較", "一键 A/B 比较", "One-click A/B", "ワンクリック A/B"), 27, 67, w-145, 28, 16, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	back := benchBack(w)
	button(p, back.X, back.Y, back.W, back.H, "返回面板", false)
	title := b.baselineTitle
	if b.running {
		title = b.title
	}
	if title == "" {
		title = a.gameTargetTitle
	}
	if title == "" {
		title = uiText("尚未選擇目標")
	}
	p.rawText(title, 27, 98, w-54, 22, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.rawText(benchLabel("自動比較 Vantoryn 一般與低干擾模式，各 20 秒。", "自动比较 Vantoryn 一般与低干扰模式，各 20 秒。", "Vantoryn standard vs low impact, 20 sec each.", "Vantoryn の標準と低負荷を各20秒測定。"), 22, 128, w-44, 22, 11, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.rawText(benchLabel("留在同一場景，不會更改遊戲設定。", "留在同一场景，不会更改游戏设置。", "Stay in the same scene; no game settings change.", "同じ場面に留まってください。ゲーム設定は変更しません。"), 22, 148, w-44, 20, 11, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	inner := w - 34
	labels := [3]string{benchLabel("平均 FPS", "平均 FPS", "Avg FPS", "平均 FPS"), benchLabel("卡頓時 FPS", "卡顿时 FPS", "Slowest 1% FPS", "カクつき時 FPS"), benchLabel("較慢的一幀", "较慢的一帧", "P95 frame time", "遅いフレーム時間")}
	headers := [3]string{"A", "B", benchLabel("變化", "变化", "Change", "変化")}
	col := (inner * 61 / 100) / 3
	labelW := inner - 3*col
	for i, lab := range headers {
		p.rawText(lab, 17+labelW+i*col, 174, col, 20, 11, muted, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	A, B := b.scores[0], b.scores[1]
	v := [2][3]float64{{A.avg, A.low1, A.p95}, {B.avg, B.low1, B.p95}}
	for j, lab := range labels {
		y := 196 + j*32
		p.rounded(17, y, inner, 28, 6, card)
		p.rawText(lab, 24, y, labelW-12, 28, 11, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		for k := 0; k < 3; k++ {
			value := "—"
			if k < 2 && b.scores[k].frames > 0 {
				if j == 2 {
					value = fmt.Sprintf("%.1f ms", v[k][j])
				} else {
					value = fmt.Sprintf("%.1f", v[k][j])
				}
			}
			if k == 2 && A.frames > 0 && B.frames > 0 && v[0][j] > 0 && v[1][j] > 0 {
				value = fmt.Sprintf("%+.1f%%", (v[1][j]/v[0][j]-1)*100)
			}
			p.rawText(value, 17+labelW+k*col, y, col, 28, 12, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		}
	}
	p.rawText(benchLabel("卡頓時看 1% Low（越高越好）；P95 耗時越短越穩。", "卡顿时看 1% Low（越高越好）；P95 耗时越短越稳。", "1% low: higher is better. P95 frame time: lower is better.", "1% Low は高く、P95 時間は短い方が良好。"), 22, 293, w-44, 19, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	if A.frames > 0 {
		p.rawText(fmt.Sprintf("A: %s  /  B: %s", benchSampleCount(A.frames, b.modes[0]), benchSampleCount(B.frames, b.modes[1])), 22, 311, w-44, 19, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	} else {
		p.rawText(benchLabel("P95：95% 的畫格都在這個毫秒數內完成。", "P95：95% 的画格都在这个毫秒数内完成。", "P95: 95% of frames finish within this time.", "P95：95% のフレームがこの時間内に完了。"), 22, 311, w-44, 19, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	p.rounded(17, h-87, w-34, 30, 6, cardAlt)
	p.rawText(b.statusText(), 24, h-87, w-48, 30, 11, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	if r := benchSingleAction(w, h); r.W > 0 {
		label := benchLabel("開始 A/B 比較", "开始 A/B 比较", "Start A/B comparison", "A/B 比較を開始")
		if b.running {
			label = benchLabel("取消測試", "取消测试", "Cancel run", "測定を中止")
		}
		button(p, r.X, r.Y, r.W, r.H, label, b.running)
	}
}

func benchSampleCount(n int, lean bool) string {
	if n == 0 {
		return "—"
	}
	mode := benchLabel("一般", "一般", "standard", "標準")
	if lean {
		mode = benchLabel("低干擾", "低干扰", "focus", "低負荷")
	}
	return fmt.Sprintf("%d · %s", n, mode)
}

func (b *gameBenchmark) statusText() string {
	switch b.status {
	case "target":
		return benchLabel("先選定遊戲並確認可擷取。", "先选定游戏并确认可采集。", "Select a game and confirm capture first.", "ゲームを選択し、キャプチャを確認。")
	case "service":
		return benchLabel("需有 PresentMon Service 即時幀資料。", "需要 PresentMon Service 实时帧数据。", "Requires live PresentMon Service frame data.", "PresentMon Service のライブデータが必要。")
	case "baseline":
		return benchLabel("請先完成 A 測試。", "请先完成 A 测试。", "Complete run A first.", "先にAを測定してください。")
	case "armed":
		if b.auto && b.slot == 1 {
			return benchLabel("A 完成，正在自動切換到 B…", "A 完成，正在自动切换到 B…", "A done. Switching to B…", "A 完了。B に切替中…")
		}
		return benchLabel("已就緒，請切回選定的遊戲。", "已就绪，请切回选定的游戏。", "Ready. Return to the selected game.", "準備完了。選択したゲームを前面に。")
	case "paused":
		return benchLabel("已暫停；回到原畫面會自動重測這一段。", "已暂停；回到原画面会自动重测这一段。", "Paused. Return to resume this phase.", "一時停止。元の画面でこの段階を再測定。")
	case "reacquire":
		return benchLabel("畫面訊號切換中，正在重測這一段…", "画面信号切换中，正在重测这一段…", "Reacquiring frames for this phase…", "フレーム取得中。この段階を再測定…")
	case "recording":
		return fmt.Sprintf(benchLabel("%c 量測中：%.0f / 20 秒", "%c 采集中：%.0f / 20 秒", "%c recording: %.0f / 20 sec", "%c 計測中：%.0f / 20秒"), 'A'+b.slot, float64(b.series.elapsedMS())/1000)
	case "foreground":
		return benchLabel("已切離遊戲，這次不計。", "已离开游戏，本次不计。", "Game lost focus. This run was discarded.", "ゲームが非アクティブになり無効。")
	case "mismatch":
		return benchLabel("遊戲或擷取來源已變，請重新開始。", "游戏或采集源已变，请重新开始。", "Game or capture source changed. Start again.", "ゲームか計測元が変わりました。やり直してください。")
	case "mode":
		return benchLabel("測試中節能模式改變，這次不計。", "测试中节能模式改变，本次不计。", "Focus mode changed mid-run. Try again.", "測定中に低負荷モードが変わり無効。")
	case "gap", "timeout", "insufficient":
		return benchLabel("未取得足夠連續樣本，請重測。", "未取得足够连续样本，请重测。", "Not enough continuous samples. Try again.", "連続データが不足。再測定してください。")
	case "A":
		return benchLabel("A 已完成，可改設定後量 B。", "A 已完成，可改设置后测 B。", "A complete. Change settings, then run B.", "A完了。設定を変更後にBを測定。")
	case "B":
		a, c := b.scores[0], b.scores[1]
		if a.frames > 0 && c.frames > 0 {
			return fmt.Sprintf(benchLabel("完成：低干擾模式的卡頓時 FPS %+.1f", "完成：低干扰模式的卡顿时 FPS %+.1f", "Complete: low-impact slowest 1%% FPS %+.1f", "完了：低負荷時の 1%% Low %+.1f"), c.low1-a.low1)
		}
		return benchLabel("比較完成，結果只代表這兩次測試。", "比较完成，结果仅代表这两次测试。", "Complete. Results describe these two runs only.", "完了。この2回だけの比較結果です。")
	case "cancel":
		return benchLabel("已取消，這次不產生比較結果。", "已取消，本次不生成比较结果。", "Canceled. No comparison for this run.", "中止しました。比較結果はありません。")
	default:
		return benchLabel("量測需要即時幀資料，不會估算。", "测量需要实时帧数据，不会估算。", "Uses live frame data, never estimates.", "ライブデータを使用し、推定はしません。")
	}
}
