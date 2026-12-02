//go:build windows

package main

import (
	"fmt"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func (a *Application) drawGaming(p *Canvas, c state.Config) {
	if a.gameOptionsOpen {
		a.drawGameOptions(p)
		return
	}
	if a.gameReportOpen {
		a.drawGamingReportPage(p)
		return
	}
	g := gamingCompactRects(p.W, p.H)
	a.sysMu.Lock()
	s := a.sys
	a.sysMu.Unlock()
	target := uiPick("選擇固定目標", "选择固定目标", "Select a fixed app", "固定するアプリを選択")
	if c.GameAutoTarget {
		target = uiPick("等待本螢幕程式", "等待此屏幕上的程序", "Waiting for an app on this display", "この画面のアプリを待機中")
	}
	if a.gameTargetPID != 0 {
		target = fmt.Sprintf("%s · PID %d", a.gameTargetTitle, a.gameTargetPID)
	}
	button(p, g.Target.X, g.Target.Y, g.Target.W, g.Target.H, target, false)
	mode := uiPick("固定目標", "固定目标", "Fixed app", "対象を固定")
	if c.GameAutoTarget {
		mode = uiPick("跟隨本螢幕", "跟随此屏幕", "Follow display", "この画面に追従")
	}
	button(p, g.Auto.X, g.Auto.Y, g.Auto.W, g.Auto.H, mode, c.GameAutoTarget)
	metrics := [][3]string{
		{"CPU", fmt.Sprintf("%.0f%%", s.CPU), "Windows 系統"},
		{"系統 GPU", "—", "最忙引擎"},
	}
	if a.gameTargetPID != 0 {
		label, cpu, ram := a.gameProcessLabels()
		metrics[0] = [3]string{label, cpu, ram}
	}
	if s.GPUUtilAvailable {
		metrics[1][1] = fmt.Sprintf("%.0f%%", s.GPUUtil)
	}
	if s.GPUMemoryAvailable {
		metrics[1][2] = fmt.Sprintf("專用顯存 %.2f GiB", s.GPUUsedGB)
	}
	for i, m := range metrics {
		r := g.Metrics[i]
		p.rounded(r.X, r.Y, r.W, r.H, 8, card)
		p.text(m[0], r.X+8, r.Y+3, max(50, (r.W-12)/2), 16, 10, muted, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		p.text(m[1], r.X+r.W/2+4, r.Y+2, r.W-r.W/2-12, 19, 14, ink, true, DT_RIGHT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		p.text(m[2], r.X+8, r.Y+23, r.W-16, 14, 9, subtle, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	fps := "—"

	if v := a.liveFPSSnapshot(); v.Active {
		fps = gamingFPSReadout(v.FPS)
	}
	ping, general := a.gamingLatencyReadout(s)
	for i, r := range []pickerRect{g.FPS, g.Ping} {
		p.rounded(r.X, r.Y, r.W, r.H, 8, cardAlt)
		label, value := uiPick("程式呈現 FPS", "程序呈现 FPS", "App present FPS", "アプリ描画 FPS"), fps
		if i == 1 {
			label, value = "網路延遲 · 刷新", ping
			if general {
				label = "一般網路延遲 · 非遊戲"
			}
			if ping == "—" {
				value = uiPick("無資料", "无数据", "No data", "データなし")
			}
		}
		p.text(label, r.X+8, r.Y+2, r.W-16, 14, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		size := 19
		if i == 1 && ping == "—" {
			size = 13
		}
		p.text(value, r.X+8, r.Y+14, r.W-16, 25, size, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}

	a.drawGamingLiveChart(p, g.Chart, time.Now(), false)

	if g.Volume.W > 0 {
		r := g.Volume
		p.rounded(r.X, r.Y, r.W, r.H, 6, cardAlt)
		label := "音量 —"
		if a.audioVolumeAvailable {
			label = fmt.Sprintf("音量 %d%%", a.audioVolumePercent)
		}
		p.text(label, r.X+7, r.Y, 72, r.H, 10, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		trackX, trackW := r.X+80, r.W-91
		p.rounded(trackX, r.Y+9, trackW, 4, 2, border)
		if a.audioVolumeAvailable && a.audioVolumeSteps > 1 {
			fill := int(float64(trackW-1) * float64(a.audioVolumeStep) / float64(a.audioVolumeSteps-1))
			p.rounded(trackX, r.Y+9, fill, 4, 2, purple)
			p.circle(trackX+fill, r.Y+11, 5, ink)
		}
	}
	if g.Output.W > 0 {
		drawGamingAudioPicker(p, g.Output, uiPick("喇叭輸出", "扬声器输出", "Speaker output", "スピーカー出力"), a.gameAudioOutputName)
		drawGamingAudioPicker(p, g.Input, uiPick("麥克風輸入", "麦克风输入", "Microphone", "マイク入力"), a.gameAudioInputName)
	}
	label, active := a.gameCaptureButton()
	if label == "FPS 設定指引" {
		label = uiPick(label, "FPS 设置指引", "FPS Setup Guide", "FPS 設定ガイド")
	} else if label == "檢查中" {
		label = uiPick(label, "检查中", "Checking…", "確認中")
	}
	button(p, g.Start.X, g.Start.Y, g.Start.W, g.Start.H, label, active)
	button(p, g.Report.X, g.Report.Y, g.Report.W, g.Report.H, "效能報告", false)
}

func drawUsageTrend(p *Canvas, values []float64, x, y, w, h int, col uintptr) {
	if len(values) < 2 || w < 20 || h < 20 {
		return
	}
	for i := 1; i < len(values); i++ {
		if values[i] < 0 || values[i-1] < 0 {
			continue
		}
		x1 := x + (i-1)*(w-1)/(len(values)-1)
		x2 := x + i*(w-1)/(len(values)-1)
		y1 := y + h - 3 - int(values[i-1]*float64(h-6)/100)
		y2 := y + h - 3 - int(values[i]*float64(h-6)/100)
		p.line(x1, y1, x2, y2, col, 2)
	}
}

// The report shares the gaming HWND, its z-order, wallpaper, size and position.
func (a *Application) drawGamingReportPage(p *Canvas) {
	if a.gameBench.open {
		a.drawGameBenchmark(p)
		return
	}
	if a.gameTelemetry.history.visible {
		a.drawHistoricalGameReport(p)
		return
	}
	w, h := p.W, p.H
	a.sysMu.Lock()
	s := a.sys
	a.sysMu.Unlock()
	v := a.performanceFPS
	if a.fpsInput != a.currentFPSInput() {
		v = fpsSnapshot{}
	}
	if rt := a.liveFPSSnapshot(); rt.Active {
		v = rt
	}
	p.rounded(17, 66, w-34, 57, 9, cardAlt)
	p.text("本次遊戲效能報告", 27, 66, w-202, 30, 16, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	link := benchLink(w)
	button(p, link.X, link.Y, link.W, link.H, "A/B", a.gameBench.running)
	button(p, w-108, 66, 90, 30, "返回面板", false)
	target := "尚未選擇目標"
	if a.gameTargetPID != 0 {
		target = fmt.Sprintf("%s · PID %d", a.gameTargetTitle, a.gameTargetPID)
	}
	p.text(target, 27, 100, w-54, 21, 11, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	drawGamingFPSTiles(p, v)
	p.rounded(17, 198, w-34, 50, 9, cardAlt)
	cpuSummary := fmt.Sprintf("系統 CPU %.0f%%", s.CPU)
	if a.gameTargetPID != 0 {
		label, cpu, ram := a.gameProcessLabels()
		cpuSummary = label + " " + cpu + "   ·   " + ram
	}
	p.text(cpuSummary, 27, 201, w-54, 16, 11, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	gpu := uiText("系統 GPU") + " —"
	if s.GPUUtilAvailable {
		gpu = fmt.Sprintf("%s %.0f%%", uiText("系統 GPU"), s.GPUUtil)
	}
	if s.GPUMemoryAvailable {
		gpu += fmt.Sprintf(" · VRAM %.2f GiB", s.GPUUsedGB)
	}
	vrr := "VRR 未驗證"
	if a.gameTelemetry.vrrPID == a.gameTargetPID && a.gameTelemetry.vrr != "" {
		vrr = a.gameTelemetry.vrr
	}
	p.text(gpu+"   ·   "+uiText(vrr), 27, 217, w-54, 15, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.text(a.gameNetworkNote(), 27, 232, w-54, 15, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	chartTop, chartBottom := 253, h-96
	a.drawGamingLiveChart(p, pickerRect{17, chartTop, w - 34, chartBottom - chartTop}, time.Now(), false)
	status := uiPick("等待程式實際呈現畫格；不是影片檔的 FPS。", "等待程序实际呈现画面；不等于视频文件的 FPS。", "Waiting for actual app presents, not video file FPS.", "アプリの描画を待機中。動画ファイルの FPS ではありません。")
	if v.Err == nil && v.Frames >= 3 {
		status = fmt.Sprintf(uiText("%d 幀 · %s · 更新 %s"), v.Frames, uiText(ternary(a.liveGameFPS(), "擷取中", "已停止")), v.Updated.Local().Format("15:04:05"))
	}
	if v.Err != nil && a.currentFPSInput().path != "" {
		status = v.Err.Error()
	}
	if v.Source == rtssFPSSource {
		status = fmt.Sprintf(uiText("%s · 即時 FPS"), v.Source)
	}
	p.rounded(17, h-92, w-34, 36, 7, cardAlt)
	p.text(status, 25, h-87, w-50, 27, 10, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	g := gamingCompactRects(w, h)
	label, active := a.gameCaptureButton()
	if label == "FPS 設定指引" {
		label = uiPick(label, "FPS 设置指引", "FPS Setup Guide", "FPS 設定ガイド")
	} else if label == "檢查中" {
		label = uiPick(label, "检查中", "Checking…", "確認中")
	}
	button(p, g.Start.X, g.Start.Y, g.Start.W, g.Start.H, label, active)
	button(p, g.Report.X, g.Report.Y, g.Report.W, g.Report.H, uiPick("量測設定", "测量设置", "Capture settings", "計測設定"), false)
}

func drawGamingFPSTiles(p *Canvas, v fpsSnapshot) {
	w := p.W
	values := [][2]string{{"平均 FPS", "—"}, {uiPick("卡頓時 FPS", "卡顿时 FPS", "Slowest 1% FPS", "カクつき時 FPS"), "—"}, {uiPick("較慢的一幀", "较慢的一帧", "P95 frame time", "遅いフレーム時間"), "—"}}
	if (v.Source == rtssFPSSource || v.Source == pmServiceSource) && v.Active {
		values[0][0] = uiPick("程式呈現 FPS", "程序呈现 FPS", "App present FPS", "アプリ描画 FPS")
		values[0][1] = fmt.Sprintf("%.1f", v.FPS)
	} else if v.Err == nil && v.Frames >= 3 {
		values[0][1] = fmt.Sprintf("%.1f", v.FPS)
	}
	if v.Err == nil && (v.Active || v.Frames >= 3) {
		if v.Low1FPS > 0 {
			values[1][1] = fmt.Sprintf("%.1f", v.Low1FPS)
		}
		if v.P95FrameMs > 0 {
			values[2][1] = fmt.Sprintf("%.1f ms", v.P95FrameMs)
		}
	}
	sub := [3]string{
		uiPick("越高越流暢", "越高越流畅", "Higher is smoother", "高いほど滑らか"),
		uiPick("1% Low，越高越穩", "1% Low，越高越稳", "1% low · higher is better", "1% Low・高いほど安定"),
		uiPick("P95，越短越順", "P95，越短越顺", "P95 · shorter is better", "P95・短いほど滑らか"),
	}
	tileW := (w - 46) / 3
	for i, item := range values {
		x := 17 + i*(tileW+6)
		p.rounded(x, 127, tileW, 69, 8, card)
		p.text(item[0], x+4, 133, tileW-8, 19, 10, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		p.text(item[1], x+4, 150, tileW-8, 29, 18, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		p.fitLabel(sub[i], pickerRect{x + 4, 179, tileW - 8, 14}, 10, 8, muted, false, DT_CENTER)
	}
}

func (a *Application) gamingLatencyReadout(s systemMetrics) (string, bool) {
	if v := a.gameNetworkValue(); v != "—" {
		return v, false
	}
	if s.NetworkMs > 0 && !s.NetworkAt.IsZero() && time.Since(s.NetworkAt) < 45*time.Second {
		return fmt.Sprintf("%d ms", s.NetworkMs), true
	}
	return "—", false
}
func (a *Application) sampleGamingNetworkChart() {
	a.sampleGamingLiveFPS(time.Now())
	a.sysMu.Lock()
	s := a.sys
	a.sysMu.Unlock()
	if s.NetworkAt.IsZero() || !s.NetworkAt.After(a.gameNetworkHistoryAt) {
		return
	}
	a.gameNetworkHistoryAt = s.NetworkAt
	a.gameNetworkHistory = append(a.gameNetworkHistory, gamingLatencySample{at: s.NetworkAt, ms: float64(s.NetworkMs)})
	if len(a.gameNetworkHistory) > 40 {
		// Copy in-place instead of walking the slice across backing arrays.
		copy(a.gameNetworkHistory, a.gameNetworkHistory[len(a.gameNetworkHistory)-40:])
		a.gameNetworkHistory = a.gameNetworkHistory[:40]
	}
}
func drawGamingAudioPicker(p *Canvas, r pickerRect, title, name string) {
	p.rounded(r.X, r.Y, r.W, r.H, 7, cardAlt)
	p.rawText(title+" ▾", r.X+8, r.Y+3, r.W-16, 15, 10, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.rounded(r.X+6, r.Y+20, r.W-12, 19, 5, dRGB(27, 51, 82))
	if name == "" {
		name = uiPick("未偵測到裝置", "未检测到设备", "No device", "デバイスなし")
	}
	p.rawText(name, r.X+12, r.Y+20, r.W-24, 19, 10, dRGB(223, 240, 255), true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
}
