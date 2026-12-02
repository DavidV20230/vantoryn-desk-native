//go:build windows && amd64

package main

import (
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const fpsProgressClass = "VantorynFPSActivationC202"

var fpsProgressCallback uintptr
var fpsProgressCurrent *fpsProgressPanel

type fpsProgressPanel struct {
	a        *Application
	h        uintptr
	phase    atomic.Int32
	last     int32
	step     int
	returned fpsInstallResult
	until    time.Time
}

func (a *Application) showFPSProgress(owner uintptr) func(int32) {
	p := &fpsProgressPanel{a: a}
	p.phase.Store(1)
	if fpsProgressCallback == 0 {
		cb := syscall.NewCallback(fpsProgressProc)
		if err := winClass(fpsProgressClass, cb); err != nil {
			return func(int32) {}
		}
		fpsProgressCallback = cb
	}
	if fpsProgressCurrent != nil {
		pDestroyWindow.Call(fpsProgressCurrent.h)
	}
	r := workArea(owner)
	w, h := min(492, int(r.Right-r.Left)-20), min(204, int(r.Bottom-r.Top)-20)
	if w < 320 || h < 170 {
		return func(int32) {}
	}
	x, y := (int(r.Left+r.Right)-w)/2, (int(r.Top+r.Bottom)-h)/2
	title := uiPick("FPS 擷取 · 啟用進度", "FPS 采集 · 启用进度", "FPS capture · Activation", "FPS 計測・有効化")
	p.h = makeWindow(fpsProgressClass, title, x, y, w, h, WS_EX_TOOLWINDOW, WS_POPUP, owner)
	if p.h == 0 {
		return func(int32) {}
	}
	fpsProgressCurrent = p
	setRounded(p.h, w, h)
	pShowWindow.Call(p.h, 4) // No focus theft during the Windows authorization dialog.
	pUpdateWindow.Call(p.h)
	pSetTimer.Call(p.h, 1, 55, 0)
	return p.phase.Store
}

func (a *Application) finishFPSProgress(result fpsInstallResult) {
	p := fpsProgressCurrent
	if p == nil || p.a != a {
		return
	}
	p.returned = result
	p.until = time.Now().Add(2300 * time.Millisecond)
	invalidate(p.h)
}

func fpsProgressProc(h, msg, w, l uintptr) uintptr {
	p := fpsProgressCurrent
	if p == nil || p.h != h {
		return callDefault(h, uint32(msg), w, l)
	}
	switch msg {
	case WM_PAINT:
		var ps PAINTSTRUCT
		dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			ww, hh := getClient(h)
			var buf studioBuffer
			if buf.open(dc, ww, hh) {
				p.paint(&Canvas{HDC: buf.dc, W: ww, H: hh})
				pBitBlt.Call(dc, 0, 0, uintptr(ww), uintptr(hh), buf.dc, 0, 0, SRCCOPY)
				buf.clear()
			} else {
				p.paint(&Canvas{HDC: dc, W: ww, H: hh})
			}
		}
		pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_TIMER:
		p.a.pollFPSConsent()
		if !p.until.IsZero() && time.Now().After(p.until) {
			pDestroyWindow.Call(h)
			return 0
		}
		phase := p.phase.Load()
		if p.until.IsZero() && comicMotionAllowed() {
			p.step = (p.step + 1) % 18
			invalidate(h)
		}
		if phase != p.last {
			p.last = phase
			invalidate(h)
		}
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_CLOSE:
		if !p.until.IsZero() {
			pDestroyWindow.Call(h)
		}
		return 0
	case WM_DESTROY:
		pKillTimer.Call(h, 1)
		fpsProgressCurrent = nil
		return 0
	}
	return callDefault(h, uint32(msg), w, l)
}

func (p *fpsProgressPanel) paint(c *Canvas) {
	w, h := c.W, c.H
	back, well, line := dRGB(24, 23, 43), dRGB(41, 38, 68), dRGB(110, 98, 161)
	white, muted, lit := dRGB(248, 244, 255), dRGB(205, 197, 234), dRGB(173, 151, 255)
	c.fill(0, 0, w, h, line)
	c.rounded(1, 1, w-2, h-2, 13, back)
	c.rounded(19, 16, 44, 38, 9, well)
	for i, v := range []int{8, 14, 20, 13} {
		c.fill(27+i*7, 44-v, 4, v, lit)
	}
	c.fitLabel(uiPick("VANTORYN DESK · 遊戲效能", "VANTORYN DESK · 游戏性能", "VANTORYN DESK · GAME PERFORMANCE", "VANTORYN DESK · ゲーム性能"), pickerRect{75, 17, w - 94, 17}, 13, 9, lit, true, DT_LEFT)
	head, body := fpsProgressCopy(p.phase.Load(), p.returned)
	c.fitLabel(head, pickerRect{75, 34, w - 94, 25}, 19, 12, white, true, DT_LEFT)
	paintGuideParagraph(c, body, pickerRect{23, 69, w - 46, 45}, 14, 10, muted)
	const n = 18
	x, y := 23, h-63
	span := w - 46
	phase := int(p.phase.Load())
	for i := 0; i < n; i++ {
		fill := well
		if i < (phase-1)*6 || p.returned == fpsInstallReady {
			fill = dRGB(112, 91, 192)
		}
		if p.returned == fpsInstallNotStarted && i/6 == phase-1 {
			if i%6 == p.step%6 {
				fill = lit
			} else {
				fill = dRGB(69, 55, 117)
			}
		}
		c.rounded(x+i*span/n, y, max(2, (i+1)*span/n-i*span/n-3), 10, 2, fill)
	}
	c.fitLabel(uiPick("使用安裝包內附元件 · 不另行下載", "使用安装包内置组件 · 不另外下载", "Using the bundled component · no extra download", "同梱コンポーネントを使用 · 追加ダウンロードなし"), pickerRect{23, h - 43, w - 46, 24}, 12, 9, muted, false, DT_LEFT)
}

func fpsProgressCopy(phase int32, result fpsInstallResult) (string, string) {
	switch result {
	case fpsInstallReady:
		return uiPick("FPS 擷取已啟用", "FPS 采集已启用", "FPS capture is enabled", "FPS 計測を有効にしました"), uiPick("正在接回遊戲效能專家，偵測到畫面後會顯示實測 FPS。", "正在返回游戏性能，检测到画面后显示实际 FPS。", "Game Performance will show measured FPS when it detects rendered frames.", "描画を検出すると、ゲーム性能に実測 FPS が表示されます。")
	case fpsInstallCancelled:
		return uiPick("未啟用 FPS 擷取", "未启用 FPS 采集", "FPS capture not enabled", "FPS 計測は無効です"), uiPick("已取消授權，其他小工具可以照常使用。", "已取消授权，其他工具可照常使用。", "Approval was cancelled. Your other widgets are unchanged.", "承認をキャンセルしました。他のツールはそのまま使えます。")
	case fpsInstallRestart:
		return uiPick("需要重新啟動 Windows", "需要重启 Windows", "A Windows restart is required", "Windows の再起動が必要です"), uiPick("請在方便時重開電腦，再試 FPS 擷取。", "请在方便时重启电脑，再试 FPS 采集。", "Restart when convenient, then try FPS capture again.", "都合のよいときに再起動してからお試しください。")
	case fpsInstallFailed:
		return uiPick("FPS 元件暫未啟用", "FPS 组件暂未启用", "FPS activation didn’t finish", "FPS を有効にできませんでした"), uiPick("你可以關閉這個畫面，在遊戲效能專家再次啟用。", "可以在游戏性能工具再次启用。", "You can retry from Game Performance.", "ゲーム性能ツールから再試行できます。")
	}
	switch phase {
	case 2:
		return uiPick("交由 Windows 啟用元件", "由 Windows 启用组件", "Windows is enabling the component", "Windows がコンポーネントを有効化"), uiPick("如果 Windows 跳出管理員確認，請在該提示選擇是否允許。", "若 Windows 弹出管理员确认，请选择是否允许。", "If Windows asks for administrator approval, choose whether to allow it there.", "管理者の確認が表示された場合は、その画面で許可を選択してください。")
	case 3:
		return uiPick("正在確認擷取服務", "正在确认采集服务", "Checking the capture service", "計測サービスを確認中"), uiPick("等待 FPS 服務啟動，完成後會自動恢復偵測。", "等待 FPS 服务启动，完成后自动恢复检测。", "Detection resumes once the capture service is ready.", "サービスの準備ができると計測を再開します。")
	default:
		return uiPick("正在準備 FPS 元件", "正在准备 FPS 组件", "Preparing FPS capture", "FPS 計測を準備中"), uiPick("正在檢查與整理安裝包裡的 Intel PresentMon。", "正在检查安装包里的 Intel PresentMon。", "Verifying the Intel PresentMon files included in this installer.", "同梱の Intel PresentMon ファイルを確認しています。")
	}
}
