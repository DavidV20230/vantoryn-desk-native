//go:build windows

package main

import (
	"fmt"
	"time"
)

func gameOptionRow(w, i int) pickerRect { return pickerRect{17, 125 + i*34, w - 34, 29} }

func (a *Application) gameOptionLabels() [7]string {
	capture, _ := a.gameCaptureButton()
	if capture == "FPS 設定指引" {
		capture = uiPick("重新偵測並擷取 FPS", "重新检测并捕获 FPS", "Retry FPS capture", "FPS 計測を再試行")
	}
	h := a.gameTelemetry.history
	history := uiPick("顯示歷史報告", "显示历史报告", "Show history", "履歴を表示")
	if h.visible {
		history = uiPick("回到即時報告", "回到实时报告", "Switch to live report", "ライブ表示に戻る")
	}
	return [7]string{
		uiText(capture),
		uiPick("手動選擇遊戲", "手动选择游戏", "Select a running game", "実行中のゲームを選ぶ"),
		uiPick("重新檢查 FPS 擷取權限", "重新检查 FPS 捕获权限", "Recheck FPS capture access", "FPS 計測権限を確認"),
		uiPick("啟用內附 FPS 元件", "启用内置 FPS 组件", "Enable bundled FPS", "同梱の FPS を有効にする"),
		uiPick("匯入 PresentMon 歷史紀錄", "导入历史 PresentMon 记录", "Import PresentMon history", "PresentMon の履歴を読み込む"),
		history,
		uiPick("清除已匯入的歷史紀錄", "清除已导入的历史记录", "Clear imported history", "読み込んだ履歴を消去"),
	}
}

func (a *Application) gameOptionEnabled(i int) bool {
	h := a.gameTelemetry.history
	switch i {
	case 2:
		b, _ := a.presentMonStatus()
		return !b && a.fpsSetup != fpsChecking
	case 4:
		return h.pending == nil
	case 5, 6:
		return h.result.file != "" && h.pending == nil
	}
	return true
}

func (a *Application) drawGameOptions(p *Canvas) {
	w := p.W
	back := benchBack(w)
	button(p, back.X, back.Y, back.W, back.H, "返回面板", false)
	p.rawText(uiPick("FPS 量測設定", "FPS 测量设置", "FPS capture settings", "FPS 計測設定"), 17, 65, w-140, 30, 16, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	note := a.fpsSetupNotice()
	if note == "" {
		if s := a.liveFPSSnapshot(); s.Active {
			note = fmt.Sprintf("%.0f FPS · %s", s.FPS, s.Source)
		} else {
			note = uiPick("不用登出。只擷取選定的遊戲。", "不用注销。只捕获所选游戏。", "No sign-out. Tracks only the selected game.", "サインアウト不要。選択中のゲームのみ計測。")
		}
	}
	p.rawText(note, 17, 102, w-34, 17, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	for i, label := range a.gameOptionLabels() {
		r := gameOptionRow(w, i)
		if !a.gameOptionEnabled(i) {
			p.rounded(r.X, r.Y, r.W, r.H, 7, card)
			p.rawText(label, r.X+10, r.Y, r.W-20, r.H, 11, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		} else {
			button(p, r.X, r.Y, r.W, r.H, label, false)
		}
	}
}

func (a *Application) clickGameOptions(hwnd uintptr, w, x, y int) {
	if benchBack(w).contains(x, y) {
		a.gameOptionsOpen = false
		invalidate(hwnd)
		return
	}
	for i := range a.gameOptionLabels() {
		if !gameOptionRow(w, i).contains(x, y) || !a.gameOptionEnabled(i) {
			continue
		}
		h := &a.gameTelemetry.history
		switch i {
		case 0:
			label, _ := a.gameCaptureButton()
			if label != "FPS 設定指引" {
				a.clickGameCaptureAction(hwnd)
				break
			}
			a.gameTargetSince = time.Now()
			a.lastGameBackgroundScan = time.Time{}
			a.gameAutoCaptureAttemptPID, a.gameCaptureManualStopPID = 0, 0
			a.pmLastTry = time.Time{}
			a.beginFPSSetup(true)
			a.autoDetectGameTarget()
			a.stepPMService()
		case 1:
			if a.chooseGameTarget(hwnd) {
				a.startSelectedGameFPS(hwnd)
			}
		case 2:
			a.beginFPSSetup(true)
		case 3:
			a.offerFPSProvider(hwnd)
		case 4:
			a.chooseHistoricalGameFPS(hwnd)
			a.gameOptionsOpen = false
			a.gameReportOpen = true
		case 5:
			h.visible = !h.visible
			a.gameOptionsOpen = false
			a.gameReportOpen = true
		case 6:
			h.result, h.visible = historicalFPSResult{}, false
		}
		invalidate(hwnd)
		return
	}
}
