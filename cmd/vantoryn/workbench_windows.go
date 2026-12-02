//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// This panel uses local Windows counters only. In particular it does not
// invoke the game sampler, network probes, WMI or PowerShell. Storage changes
// are separately opt-in and share the existing confirmed cleaner workflow.
const workbenchEcoCadence = 101 // milliseconds per frame; native frame identity is preserved.
const workbenchSampleInterval = 2 * time.Second

type workbenchProbe struct {
	at                                     time.Time
	idle, kernel, user                     uint64
	cpu                                    float64
	cpuOK, ramOK, diskOK                   bool
	ramUsed, ramTotal, diskFree, diskTotal uint64
	status                                 string
	controlsAt, wakeDeadline               time.Time
	startup                                workbenchStartupStatus
	animOn, animKnown                      bool
	wakeHandle                             uintptr
	system                                 workbenchPlatform
}

func workbenchCPU(oldIdle, oldKernel, oldUser, idle, kernel, user uint64) (float64, bool) {
	if oldKernel == 0 || idle < oldIdle || kernel < oldKernel || user < oldUser {
		return 0, false
	}
	total := (kernel - oldKernel) + (user - oldUser)
	inactive := idle - oldIdle
	if total == 0 || inactive > total {
		return 0, false
	}
	return 100 * float64(total-inactive) / float64(total), true
}

func (b *workbenchProbe) sample(now time.Time) bool {
	if !b.at.IsZero() && now.Sub(b.at) < workbenchSampleInterval {
		return false
	}
	b.at = now
	b.cpuOK, b.ramOK, b.diskOK = false, false, false
	var idle, kernel, user FILETIME
	if ok, _, _ := pGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); ok != 0 {
		i, k, u := toUint64(idle), toUint64(kernel), toUint64(user)
		b.cpu, b.cpuOK = workbenchCPU(b.idle, b.kernel, b.user, i, k, u)
		b.idle, b.kernel, b.user = i, k, u
	} else {
		b.idle, b.kernel, b.user = 0, 0, 0
	}
	mem := MEMORYSTATUSEX{Length: uint32(unsafe.Sizeof(MEMORYSTATUSEX{}))}
	if ok, _, _ := pGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&mem))); ok != 0 && mem.TotalPhys > 0 && mem.AvailPhys <= mem.TotalPhys {
		b.ramUsed, b.ramTotal = mem.TotalPhys-mem.AvailPhys, mem.TotalPhys
		b.ramOK = true
	}
	if drive := filepath.VolumeName(os.Getenv("SystemRoot")); len(drive) == 2 && drive[1] == ':' {
		var avail, total, free uint64
		if ok, _, _ := pGetDiskFreeSpaceEx.Call(uintptr(unsafe.Pointer(str(drive+"\\"))), uintptr(unsafe.Pointer(&avail)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&free))); ok != 0 && total > 0 && free <= total {
			b.diskFree, b.diskTotal, b.diskOK = free, total, true
		}
	}
	return true
}

const (
	workbenchGutter  = 16
	workbenchTrackW  = 72
	workbenchTrackH  = 24
	workbenchRowsTop = 177
	workbenchRowH    = 31
)

func workbenchModeRow(w, col int) pickerRect {
	cw := (w - 2*workbenchGutter - 8) / 2
	return pickerRect{workbenchGutter + col*(cw+8), 119, cw, 33}
}

func workbenchActionRow(w, i int) pickerRect {
	return pickerRect{workbenchGutter, workbenchRowsTop + i*workbenchRowH, w - 2*workbenchGutter, workbenchRowH - 2}
}

// Keep labels and click boxes derived from the same geometry. The consumer gets
// only the pill hit area, not the surrounding explanatory text or its row.
func workbenchRightControl(row pickerRect, width int) pickerRect {
	return pickerRect{row.X + row.W - width - 5, row.Y + (row.H-workbenchTrackH)/2, width, workbenchTrackH}
}

func workbenchFocusControl(w int) pickerRect {
	return workbenchRightControl(workbenchModeRow(w, 1), workbenchTrackW)
}

func workbenchControls(w int) (pickerRect, [4]pickerRect) {
	var out [4]pickerRect
	for i := range out {
		ww := workbenchTrackW
		if i == 1 {
			ww = 104 // Storage is a one-time, separately confirmed command.
		}
		out[i] = workbenchRightControl(workbenchActionRow(w, i), ww)
	}
	return workbenchRightControl(workbenchModeRow(w, 0), workbenchTrackW), out
}

func workbenchDescription() string {
	return uiPick("系統檢視 · Vantoryn 省資源", "系统概况 · Vantoryn 省资源", "System overview · Vantoryn Eco", "システム概要 · Vantoryn 省リソース")
}

type workbenchCard struct {
	label, hint string
	active      bool
}

func workbenchOnOff(on bool) string {
	if on {
		return uiPick("開", "开", "On", "オン")
	}
	return uiPick("關", "关", "Off", "オフ")
}

func (a *Application) workbenchStorageCard(c state.Config, now time.Time) workbenchCard {
	a.cleanMu.Lock()
	busy, err := a.cleanBusy, a.cleanErr
	count, bytes, scanned := len(a.cleanPlan.Files), a.cleanPlan.Bytes, a.cleanPlan.ScannedAt
	a.cleanMu.Unlock()
	card := workbenchCard{
		label: uiPick("掃描暫存檔", "扫描临时文件", "Scan temps", "一時ファイル確認"),
		hint:  uiPick("只掃描舊的使用者暫存檔", "只扫描旧的用户临时文件", "Old user temp files only", "古いユーザー一時ファイルのみ"),
	}
	switch {
	case busy:
		card.label = uiPick("處理中", "处理中", "Working…", "処理中")
		card.hint = uiPick("請等候結果", "请等待结果", "Please wait", "結果を確認中")
	case err != nil:
		card.hint = uiPick("上次未完成，點擊重試", "上次未完成，点击重试", "Last attempt failed · retry", "前回未完了・再試行")
	case !scanned.IsZero() && now.Sub(scanned) <= 5*time.Minute && count > 0:
		card.label = uiPick("確認清理", "确认清理", "Review & clean", "確認して削除")
		card.hint = fmt.Sprintf(uiPick("%d 個 · %s", "%d 个 · %s", "%d files · %s", "%d 件 · %s"), count, cleanupSizeLabel(bytes))
		card.active = true
	case !scanned.IsZero() && now.Sub(scanned) <= 5*time.Minute:
		card.hint = uiPick("掃描完成，沒有符合項目", "扫描完成，没有符合项", "Scan finished · no matches", "対象の一時ファイルなし")
	case c.TempCleanLast != "":
		card.hint = fmt.Sprintf(uiPick("上次刪除 %d 個 · %s", "上次删除 %d 个 · %s", "Last: %d files · %s", "前回 %d 件 · %s"), c.TempCleanLastCount, cleanupSizeLabel(c.TempCleanLastBytes))
	}
	return card
}

func drawWorkbenchRow(p *Canvas, r pickerRect) {
	p.rounded(r.X, r.Y, r.W, r.H, 6, mixComic(comicBase, card, 128))
}

func drawWorkbenchSwitch(p *Canvas, r pickerRect, on, available bool) {
	v := p.comicInput(r)
	edge, face, mark := comicTrim, mixComic(comicBase, comicBlue, 92), muted
	if available {
		mark = comicPaper
		if on {
			edge = comicMint
			face = mixComic(comicBase, comicMint, 124)
			mark = comicPaper
		}
		if v.hot {
			edge = comicPaper
			face = mixComic(face, comicBlueHi, 48)
		}
		if v.down {
			face = mixComic(face, comicInk, 36)
		}
	}
	p.rounded(r.X, r.Y, r.W, r.H, r.H/2, edge)
	p.rounded(r.X+1, r.Y+1, r.W-2, r.H-2, r.H/2-1, face)
	if !available {
		p.rawText("—", r.X, r.Y, r.W, r.H, 11, mark, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		return
	}
	radius, cy := 8, r.Y+r.H/2
	knob, left := r.X+12, r.X+22
	if on {
		knob, left = r.X+r.W-12, r.X+4
	}
	p.circle(knob, cy, radius, mark)
	p.rawText(workbenchOnOff(on), left, r.Y, r.W-26, r.H, 11, mark, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
}

func (a *Application) drawWorkbench(p *Canvas, c state.Config) {
	w := p.W
	now := time.Now()
	a.refreshWorkbenchControls(now)
	b := &a.workbench
	p.rawText(uiPick("即時概況", "实时概况", "Live overview", "現在の状態"), 16, 57, w-32, 17, 13, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	cpu, ram, disk := "—", "—", "—"
	if b.cpuOK {
		cpu = fmt.Sprintf("%.0f%%", b.cpu)
	}
	if b.ramOK {
		ram = fmt.Sprintf("%.1f / %.1f GB", float64(b.ramUsed)/(1<<30), float64(b.ramTotal)/(1<<30))
	}
	if b.diskOK {
		disk = fmt.Sprintf("%.1f GB", float64(b.diskFree)/(1<<30))
	}
	values := [3]string{cpu, ram, disk}
	labels := [3]string{"CPU", uiPick("記憶體", "内存", "Memory", "メモリ"), uiPick("系統碟可用", "系统盘可用", "System disk free", "システム空き容量")}
	for i, label := range labels {
		col := (w - 48) / 3
		x := 16 + i*(col+8)
		p.rounded(x, 76, col, 38, 6, card)
		p.fitLabel(label, pickerRect{x + 7, 77, col - 14, 17}, 10, 8, muted, false, DT_LEFT)
		p.fitLabel(values[i], pickerRect{x + 7, 94, col - 14, 18}, 13, 8, ink, true, DT_LEFT)
	}
	mode, actions := workbenchControls(w)
	focus := workbenchFocusControl(w)
	for i, item := range [...]struct {
		label string
		on    bool
		track pickerRect
	}{
		{uiPick("省資源", "省资源", "Eco mode", "省リソース"), c.DeskEco, mode},
		{uiPick("遊戲專注", "游戏专注", "Game Focus", "ゲーム集中"), c.DeskGameFocus, focus},
	} {
		r := workbenchModeRow(w, i)
		drawWorkbenchRow(p, r)
		p.fitLabel(item.label, pickerRect{r.X + 7, r.Y, item.track.X - r.X - 11, r.H}, 12, 8, ink, true, DT_LEFT)
		drawWorkbenchSwitch(p, item.track, item.on, true)
	}

	modeHint := uiPick("省資源只減少裝飾更新；遊戲專注保留 FPS 與提醒。", "省资源只减少装饰刷新；游戏专注保留 FPS 和提醒。", "Eco slows decoration only; Game Focus keeps FPS and alerts.", "省リソースは装飾のみ。ゲーム集中でも FPS と通知は継続。")
	if a.gameFocusActive {
		modeHint = uiPick("遊戲專注已暫停背景更新；FPS 和提醒照常。", "游戏专注已暂停后台刷新；FPS 和提醒照常。", "Background updates paused; FPS and alerts stay live.", "背景更新を停止中。FPS と通知は継続。")
	}
	p.fitLabel(modeHint, pickerRect{16, 156, w - 32, 17}, 10, 8, muted, false, DT_LEFT)

	startup := workbenchCard{
		label:  uiPick("登入時啟動", "登录时启动", "Run at login", "ログイン時に起動"),
		hint:   uiPick("只啟動 Vantoryn Desk", "只启动 Vantoryn Desk", "Only affects Vantoryn Desk", "Vantoryn Desk のみ"),
		active: b.startup == workbenchStartupOn,
	}
	startupAvailable := b.startup == workbenchStartupOn || b.startup == workbenchStartupOff
	switch b.startup {
	case workbenchStartupOther:
		startup.hint = uiPick("由另一套 Vantoryn 管理", "由另一套 Vantoryn 管理", "Managed by another copy", "別の Vantoryn が管理中")
	case workbenchStartupUnavailable:
		startup.hint = uiPick("目前無法讀取", "当前无法读取", "Unavailable", "取得できません")
	}
	animation := workbenchCard{
		label:  uiPick("Windows 視覺動畫", "Windows 视觉动画", "Windows animation", "Windows アニメーション"),
		hint:   uiPick("只變更目前使用者的動畫設定", "只更改当前用户的动画设置", "Current Windows user only", "現在の Windows ユーザーのみ"),
		active: b.animOn,
	}
	if !b.animKnown {
		animation.hint = uiPick("目前無法讀取", "当前无法读取", "Unavailable", "取得できません")
	}
	power := workbenchCard{
		label:  uiPick("暫緩閒置睡眠", "暂停空闲睡眠", "Pause idle sleep", "自動スリープを一時停止"),
		hint:   uiPick("30 分鐘，不阻止螢幕關閉", "30 分钟，不阻止屏幕关闭", "30 min · screen can turn off", "30分・画面消灯は維持"),
		active: b.wakeHandle != 0,
	}
	if power.active {
		power.hint = fmt.Sprintf(uiPick("剩約 %d 分鐘 · 關閉工作台會結束", "剩约 %d 分钟 · 关闭工作台会结束", "%d min left · ends on close", "残り約 %d 分・閉じると終了"), max(0, int((b.wakeDeadline.Sub(now)+time.Minute-1)/time.Minute)))
	}
	storage := a.workbenchStorageCard(c, now)
	for i, feature := range [...]workbenchCard{
		startup,
		{label: uiPick("儲存空間", "存储空间", "Storage", "ストレージ"), hint: storage.hint},
		animation,
		power,
	} {
		r := workbenchActionRow(w, i)
		drawWorkbenchRow(p, r)
		tx, tw := r.X+8, actions[i].X-r.X-14
		p.fitLabel(feature.label, pickerRect{tx, r.Y + 1, tw, 15}, 12, 8, ink, true, DT_LEFT)
		p.fitLabel(feature.hint, pickerRect{tx, r.Y + 15, tw, 13}, 10, 8, muted, false, DT_LEFT)
		if i == 1 {
			target := actions[i]
			comicButton(p, target.X, target.Y, target.W, target.H, storage.label, storage.active, 11)
			continue
		}
		drawWorkbenchSwitch(p, actions[i], feature.active, i == 3 || i == 2 && b.animKnown || i == 0 && startupAvailable)
	}

	status := uiPick("切換會在工作台內生效，不另開設定頁。", "切换会在工作台内生效，不会另开设置页。", "Apply changes here without opening another window.", "別の設定画面を開かず、この画面で切り替えます。")
	switch b.status {
	case "save":
		status = uiPick("無法儲存模式。請再試一次。", "无法保存模式。请重试。", "Could not save the mode. Please retry.", "モードを保存できませんでした。再試行してください。")
	case "startup-set", "animation-set":
		status = uiPick("已確認 Windows 設定更新。", "已确认 Windows 设置更新。", "Windows setting updated and verified.", "Windows 設定の変更を確認しました。")
	case "startup-unavailable":
		status = uiPick("無法變更登入啟動，沒有覆蓋其他版本。", "无法更改登录启动，没有覆盖其他版本。", "Startup unavailable; other copies not overwritten.", "起動設定を変更できません。他の版は上書きしていません。")
	case "animation-unavailable":
		status = uiPick("無法變更或確認 Windows 動畫設定。", "无法更改或确认 Windows 动画设置。", "Could not verify a Windows animation change.", "アニメーション設定の変更を確認できませんでした。")
	case "wake-active":
		status = uiPick("暫緩已啟用；手動睡眠和電池政策優先。", "暂停已启用；手动睡眠和电池策略优先。", "Pause requested; manual sleep and battery policies still apply.", "一時停止を要求しました。手動操作や電源ポリシーは優先されます。")
	case "wake-ended":
		status = uiPick("已結束暫緩睡眠，未變更原電源計畫。", "已结束暂停睡眠，未更改原电源计划。", "Sleep pause ended. Your Windows plan is unchanged.", "一時停止を終了しました。電源プランは変更していません。")
	case "wake-unavailable":
		status = uiPick("Windows 無法處理暫緩睡眠請求。", "Windows 无法处理暂停睡眠请求。", "Windows could not process this sleep request.", "Windows がスリープ要求を処理できませんでした。")
	case "storage":
		status = uiPick("掃描不刪檔；清理前會先詢問。", "扫描不删除文件；清理前会先询问。", "Scanning deletes nothing. Cleanup asks first.", "確認だけでは削除されません。削除前に確認します。")
	}
	p.fitLabel(status, pickerRect{16, 306, w - 32, 17}, 10, 8, muted, false, DT_LEFT)
}

func (a *Application) clickWorkbench(hwnd uintptr, w, x, y int, c state.Config) {
	mode, actions := workbenchControls(w)
	if workbenchFocusControl(w).contains(x, y) {
		a.workbench.status = ""
		next := !c.DeskGameFocus
		if err := a.store.Update(func(cfg *state.Config) { cfg.DeskGameFocus = next }); err != nil {
			a.store.Mutate(func(cfg *state.Config) { cfg.DeskGameFocus = c.DeskGameFocus })
			a.workbench.status = "save"
			next = c.DeskGameFocus
		}
		a.syncGameFocus(next)
		invalidate(hwnd)
		return
	}
	if mode.contains(x, y) {
		a.workbench.status = ""
		if err := a.store.Update(func(cfg *state.Config) { cfg.DeskEco = !c.DeskEco }); err != nil {
			a.store.Mutate(func(cfg *state.Config) { cfg.DeskEco = c.DeskEco })
			a.workbench.status = "save"
		}
		invalidate(a.hwnd)
		for view := range a.windows {
			invalidate(view)
		}
		invalidate(hwnd)
		return
	}
	for i, r := range actions {
		if !r.contains(x, y) {
			continue
		}
		b := &a.workbench
		switch i {
		case 0:
			b.status = "startup-unavailable"
			if a.toggleWorkbenchStartup() {
				b.status = "startup-set"
				invalidate(a.hwnd)
			}
		case 1:
			b.status = "storage"
			if a.workbenchStorageCard(c, time.Now()).active {
				a.confirmTempCleanup(hwnd)
			} else {
				a.previewTempCleanup()
			}
		case 2:
			b.status = "animation-unavailable"
			if a.toggleWorkbenchAnimation() {
				b.status = "animation-set"
				invalidate(a.hwnd)
				for view := range a.windows {
					invalidate(view)
				}
			}
		case 3:
			b.status = "wake-unavailable"
			if a.toggleWorkbenchPower(time.Now()) {
				b.status = "wake-ended"
				if b.wakeHandle != 0 {
					b.status = "wake-active"
				}
			}
		}
		b.controlsAt = time.Time{} // draw reads actual Windows state again
		invalidate(hwnd)
		return
	}
}
