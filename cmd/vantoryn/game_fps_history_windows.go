//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/performance"
)

type historicalFPSResult struct {
	data   performance.Snapshot
	target performance.CaptureTarget
	file   string
}

type gameFPSHistoryImport struct {
	pending chan historicalFPSResult
	result  historicalFPSResult
	visible bool
}

func openAuthorizedGameCSV(owner uintptr) string {
	filter := utf16.Encode([]rune("PresentMon CSV (*.csv)\x00*.csv\x00\x00"))
	buffer := make([]uint16, 8192)
	title := uiText("選擇已獲授權的 PresentMon CSV")
	o := OPENFILENAMEW{Size: uint32(unsafe.Sizeof(OPENFILENAMEW{})), Owner: owner, Filter: &filter[0], FilterIndex: 1,
		File: &buffer[0], MaxFile: uint32(len(buffer)), Flags: 0x00001000 | 0x00000800 | 0x00080000, Title: str(title)}
	ok, _, _ := pGetOpenFileName.Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(filter)
	runtime.KeepAlive(buffer)
	if ok == 0 {
		return ""
	}
	raw := strings.TrimSpace(syscall.UTF16ToString(buffer))
	if !localCapturePath(raw) {
		message(owner, "FPS 資料", "請選擇電腦上的 PresentMon CSV 檔案。")
		return ""
	}
	resolved, err := filepath.EvalSymlinks(raw)
	if err != nil || !localCapturePath(resolved) {
		message(owner, "FPS 資料", "請選擇電腦上的 PresentMon CSV 檔案。")
		return ""
	}
	return resolved
}

func localCapturePath(path string) bool {
	return filepath.IsAbs(path) && !strings.HasPrefix(path, `\\`) && strings.EqualFold(filepath.Ext(path), ".csv")
}

func (a *Application) showFPSReportOptions(hwnd uintptr) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	const (
		importCSV    = 4601
		returnLive   = 4602
		viewHistory  = 4603
		clearHistory = 4604
		fpsHelp      = 4605
		fpsDocs      = 4606
		tcpTest      = 4607
		recheckFPS   = 4608
	)
	add := func(id uintptr, label string, enabled bool) {
		flag := uintptr(MF_STRING)
		if !enabled {
			flag |= 1
		}
		pAppendMenu.Call(menu, flag, id, uintptr(unsafe.Pointer(str(uiText(label)))))
	}
	h := &a.gameTelemetry.history
	add(importCSV, "匯入歷史 PresentMon CSV…", h.pending == nil)
	add(returnLive, "顯示即時報告", h.visible)
	add(viewHistory, "顯示已匯入的歷史報告", !h.visible && h.result.file != "")
	add(clearHistory, "清除歷史報告", h.result.file != "" && h.pending == nil)
	add(fpsHelp, "FPS 權限與量測方法", true)
	running, _ := a.presentMonStatus()
	add(recheckFPS, uiPick("重新檢查 FPS 權限", "重新检查 FPS 权限", "Recheck FPS access", "FPS 権限を再確認"), !running && a.fpsSetup != fpsChecking)
	add(tcpTest, "手動測試 TCP 握手…", a.gameConnectionState() == "TCP 可測試")
	add(fpsDocs, "開啟 Intel PresentMon 官方說明", true)
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	sel, _, _ := pTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	switch sel {
	case importCSV:
		a.chooseHistoricalGameFPS(hwnd)
	case returnLive:
		h.visible = false
	case viewHistory:
		h.visible = true
	case clearHistory:
		h.result, h.visible = historicalFPSResult{}, false
	case fpsHelp:
		showFPSCaptureHelp(hwnd)
	case recheckFPS:
		a.beginFPSSetup(true)
	case tcpTest:
		a.chooseGameTCPTest(hwnd)
	case fpsDocs:
		goToURL("https://github.com/GameTechDev/PresentMon/blob/v2.6.0/README-ConsoleApplication.md")
	}
	invalidate(hwnd)
}

func showFPSCaptureHelp(hwnd uintptr) {
	if app == nil {
		return
	}
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	pAppendMenu.Call(menu, MF_STRING|1, 0, uintptr(unsafe.Pointer(str(uiPick("不用登出 Windows", "不用注销 Windows", "No Windows sign-out", "サインアウト不要")))))
	pAppendMenu.Call(menu, MF_STRING, 1, uintptr(unsafe.Pointer(str(uiPick("重新偵測／擷取 FPS", "重新检测／捕获 FPS", "Retry game detection / FPS", "ゲーム検出・FPS を再試行")))))
	pAppendMenu.Call(menu, MF_STRING, 2, uintptr(unsafe.Pointer(str(uiPick("手動選擇遊戲", "手动选择游戏", "Choose a game", "ゲームを選択")))))
	pAppendMenu.Call(menu, MF_STRING, 3, uintptr(unsafe.Pointer(str(uiPick("說明", "说明", "About FPS", "FPS について")))))
	pAppendMenu.Call(menu, MF_STRING, 4, uintptr(unsafe.Pointer(str(uiPick("啟用內附 FPS 元件", "启用内置 FPS 组件", "Enable bundled FPS", "同梱の FPS を有効にする")))))
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	choice, _, _ := pTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_RETURNCMD, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	pDestroyMenu.Call(menu)
	switch choice {
	case 1:
		app.gameTargetSince = time.Now()
		app.lastGameBackgroundScan = time.Time{}
		app.gameAutoCaptureAttemptPID, app.gameCaptureManualStopPID = 0, 0
		app.pmLastTry = time.Time{}
		app.beginFPSSetup(true)
		app.autoDetectGameTarget()
		app.stepPMService()
		invalidate(hwnd)
	case 2:
		if app.chooseGameTarget(hwnd) {
			app.startSelectedGameFPS(hwnd)
		}
	case 4:
		app.offerFPSProvider(hwnd)
	case 3:
		message(hwnd, "FPS", uiPick(
			"FPS 顯示所選程式每秒呈現的畫格數。未取得實測資料時會顯示無資料。可以重試或手動選擇程式，不必登出 Windows。",
			"FPS 显示所选程序每秒呈现的帧数。未获得实测数据时会显示无数据。可以重试或手动选择程序，无需注销 Windows。",
			"FPS shows how many frames the selected app presents each second. If no samples are available, retry or select an app manually. No Windows sign-out is needed.",
			"FPS は、選択したアプリが 1 秒に描画したフレーム数です。データがない場合は再試行するか、アプリを手動で選んでください。Windows からサインアウトする必要はありません。",
		))
	}
}

func showCompactTCPHelp(hwnd uintptr) {
	message(hwnd, uiPick("網路延遲", "网络延迟", "Network latency", "通信遅延"), uiPick(
		"有資料時會顯示目前 TCP 連線的往返時間，或針對已確認的連線顯示握手時間（毫秒）。標示為一般網路延遲時，數值不來自所選程式。以上都不等於遊戲內的 Ping。",
		"有数据时会显示当前 TCP 连接的往返时间，或已确认连接的握手时间（毫秒）。标为普通网络延迟的数值不来自所选程序。这些数值都不等于游戏内的 Ping。",
		"When available, this shows the current TCP round-trip time or a confirmed connection’s handshake time, in milliseconds. “General latency” measures a separate connection, not the selected app. Neither is in-game ping.",
		"データがある場合は TCP 接続の往復時間、または確認済みの接続のハンドシェイク時間をミリ秒で表示します。「一般回線遅延」は選択中のアプリとは別の接続の計測です。いずれもゲーム内 Ping ではありません。",
	))
}

func pickRecordedGamePID(hwnd uintptr, targets []performance.CaptureTarget) (performance.CaptureTarget, bool) {
	if len(targets) == 0 {
		return performance.CaptureTarget{}, false
	}
	if len(targets) == 1 {
		return targets[0], true
	}
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return performance.CaptureTarget{}, false
	}
	defer pDestroyMenu.Call(menu)
	pAppendMenu.Call(menu, MF_STRING|1, 0, uintptr(unsafe.Pointer(str(uiText("選擇錄製時的遊戲程序")))))
	for i, row := range targets {
		title := []rune(strings.ReplaceAll(row.Application, "&", "&&"))
		if len(title) > 55 {
			title = append(title[:54], '…')
		}
		label := fmt.Sprintf("PID %d · %s", row.PID, string(title))
		pAppendMenu.Call(menu, MF_STRING, uintptr(i+4650), uintptr(unsafe.Pointer(str(label))))
	}
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	sel, _, _ := pTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	if sel < 4650 || sel >= uintptr(len(targets)+4650) {
		return performance.CaptureTarget{}, false
	}
	return targets[sel-4650], true
}

func loadHistoricalGameFPS(path string, target performance.CaptureTarget) historicalFPSResult {
	if target.PID == 0 {
		return historicalFPSResult{data: fpsSnapshot{Err: fmt.Errorf("no recorded PID selected")}, file: filepath.Base(path)}
	}
	d := performance.ReadRecentCSVForPID(path, target.PID)
	d.Active = false
	return historicalFPSResult{data: d, target: target, file: filepath.Base(path)}
}

func (a *Application) chooseHistoricalGameFPS(hwnd uintptr) {
	h := &a.gameTelemetry.history
	if h.pending != nil {
		return
	}
	path := openAuthorizedGameCSV(hwnd)
	if path == "" {
		return
	}
	targets, err := performance.CaptureTargets(path)
	if err != nil {
		message(hwnd, "FPS 資料", "沒有能識別遊戲程序的近期幀。請用 PresentMon 匯出包含 ProcessID 和幀時間的 CSV。")
		return
	}
	target, selected := pickRecordedGamePID(hwnd, targets)
	if !selected {
		return
	}
	result := make(chan historicalFPSResult, 1)
	h.pending = result
	h.visible = true
	go func() { result <- loadHistoricalGameFPS(path, target) }()
	invalidate(hwnd)
}

func (a *Application) acceptHistoricalGameFPS() {
	h := &a.gameTelemetry.history
	if h.pending == nil {
		return
	}
	select {
	case r := <-h.pending:
		h.pending = nil
		h.result = r
		invalidate(a.handles["gaming"])
	default:
	}
}

func (a *Application) drawHistoricalGameReport(p *Canvas) {
	w, h := p.W, p.H
	r := a.gameTelemetry.history
	title, status, detail := "—", "不會覆蓋即時 FPS 或遊戲目標。", ""
	v := fpsSnapshot{}
	switch {
	case r.pending != nil:
		title = "正在讀取歷史 CSV…"
	case r.result.file != "":
		title = fmt.Sprintf("PID %d · %s", r.result.target.PID, r.result.target.Application)
		detail = r.result.file
		v = r.result.data
		if v.Err != nil {
			status = "這個遊戲在 CSV 中沒有足夠的有效幀。"
		} else {
			status = fmt.Sprintf("最近 %d 幀 · 非即時量測", v.Frames)
		}
	}
	p.rounded(17, 66, w-34, 57, 9, cardAlt)
	p.text("歷史 FPS 報告", 27, 66, w-142, 30, 16, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	button(p, w-108, 66, 90, 30, "返回面板", false)
	p.text(title, 27, 100, w-54, 21, 11, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	drawGamingFPSTiles(p, v)
	p.rounded(17, 203, w-34, 73, 9, cardAlt)
	p.text("資料來源：已授權的 PresentMon CSV", 27, 211, w-54, 22, 11, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.rawText(detail, 27, 235, w-54, 22, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.rounded(17, h-92, w-34, 36, 7, cardAlt)
	p.text(status, 25, h-87, w-50, 27, 10, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	g := gamingCompactRects(w, h)
	button(p, g.Start.X, g.Start.Y, g.Start.W, g.Start.H, "返回即時報告", false)
	button(p, g.Report.X, g.Report.Y, g.Report.W, g.Report.H, uiPick("量測設定", "测量设置", "Capture settings", "計測設定"), false)
}
