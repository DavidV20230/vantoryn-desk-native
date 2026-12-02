//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/maintenance"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// Preview is intentionally separated from deletion so no files are removed
// merely by opening the cleaner widget.
func (a *Application) previewTempCleanup() {
	started := time.Now()
	a.cleanMu.Lock()
	if a.cleanBusy {
		a.cleanMu.Unlock()
		return
	}
	a.cleanBusy = true
	a.cleanErr = nil
	a.cleanPlan = maintenance.Plan{}
	a.cleanMu.Unlock()
	if hwnd := a.handles["cleaner"]; hwnd != 0 {
		invalidate(hwnd)
		pUpdateWindow.Call(hwnd)
	}
	go func() {
		days := a.store.Snapshot().TempCleanDays
		plan, e := maintenance.Scan(os.TempDir(), days, time.Now())
		if remaining := 420*time.Millisecond - time.Since(started); remaining > 0 {
			time.Sleep(remaining)
		}
		a.cleanMu.Lock()
		a.cleanPlan = plan
		a.cleanErr = e
		a.cleanBusy = false
		a.cleanMu.Unlock()
		pPostMessage.Call(a.hwnd, WM_USER+30, 0, 0)
	}()
}

func (a *Application) confirmTempCleanup(hwnd uintptr) {
	a.cleanMu.Lock()
	plan, err, busy := a.cleanPlan, a.cleanErr, a.cleanBusy
	a.cleanMu.Unlock()
	if busy {
		message(hwnd, "自動清理", "正在掃描暫存資料夾，完成後會顯示結果。")
		return
	}
	if err != nil {
		message(hwnd, "清理", err.Error())
		return
	}
	if plan.ScannedAt.IsZero() || time.Since(plan.ScannedAt) > 5*time.Minute {
		a.previewTempCleanup()
		message(hwnd, "清理", "清理清單已過期，請重新掃描")
		return
	}
	if len(plan.Files) == 0 {
		message(hwnd, "自動清理", "掃描完成，沒有符合保留天數的 .tmp / .temp 檔案。沒有刪除任何檔案。")
		return
	}
	title := "確認清理"
	prompt := fmt.Sprintf("只刪除使用者暫存資料夾中超過 %d 天的 .tmp / .temp 檔案。\n\n預計 %d 個，%s。\n不刪除資料夾、設定檔或其他副檔名。要繼續嗎？", a.store.Snapshot().TempCleanDays, len(plan.Files), cleanupSizeLabel(plan.Bytes))
	yes, _, _ := pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(str(prompt))), uintptr(unsafe.Pointer(str(title))), MB_YESNO|MB_ICONWARNING|MB_DEFBUTTON2)
	if yes != IDYES {
		return
	}
	a.cleanMu.Lock()
	if a.cleanBusy {
		a.cleanMu.Unlock()
		return
	}
	a.cleanBusy = true
	a.cleanMu.Unlock()
	invalidate(hwnd)
	pUpdateWindow.Call(hwnd)
	go a.runTempCleanup(plan)
}

func (a *Application) previewCleanerCandidates(hwnd uintptr) {
	a.cleanMu.Lock()
	plan, busy, err := a.cleanPlan, a.cleanBusy, a.cleanErr
	a.cleanMu.Unlock()
	if busy {
		message(hwnd, "清理掃描", "掃描或清理正在進行，請稍候。")
		return
	}
	if err != nil {
		message(hwnd, "清理掃描", err.Error())
		return
	}
	if len(plan.Files) == 0 {
		message(hwnd, "清理掃描", "目前沒有符合保留天數的 .tmp / .temp 檔案。")
		return
	}
	var lines []string
	for _, file := range plan.Files[:min(len(plan.Files), 12)] {
		lines = append(lines, fmt.Sprintf("%s  ·  %.1f KB", filepath.Base(file.Path), float64(file.Bytes)/1024))
	}
	if len(plan.Files) > len(lines) {
		lines = append(lines, fmt.Sprintf("…以及 %d 個檔案", len(plan.Files)-len(lines)))
	}
	message(hwnd, "掃描到的暫存檔", strings.Join(lines, "\n"))
}

func cleanupSizeLabel(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	if bytes < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(bytes)/(1024*1024))
}

func (a *Application) runTempCleanup(plan maintenance.Plan) {
	started := time.Now()
	now := time.Now()
	n, bytes, e := maintenance.Delete(os.TempDir(), plan, now, a.store.Snapshot().TempCleanDays)
	if remaining := 420*time.Millisecond - time.Since(started); remaining > 0 {
		time.Sleep(remaining)
	}
	a.cleanMu.Lock()
	a.cleanBusy = false
	a.cleanLastCount = n
	a.cleanLastBytes = bytes
	a.cleanErr = e
	a.cleanPlan = maintenance.Plan{}
	a.cleanMu.Unlock()
	if e == nil {
		_ = a.store.Update(func(c *state.Config) {
			c.TempCleanLast = now.Format(time.RFC3339)
			c.TempCleanLastCount = n
			c.TempCleanLastBytes = bytes
		})
	}
	pPostMessage.Call(a.hwnd, WM_USER+30, 0, 0)
}

func (a *Application) toggleAutoTempCleanup(hwnd uintptr) {
	current := a.store.Snapshot().AutoTempCleanupOptIn
	if !current {
		prompt := "啟用後，程式每天最多清理一次使用者 TEMP 中超過保留天數的 .tmp / .temp 檔案。\n不刪除資料夾與其他副檔名。要啟用嗎？"
		yes, _, _ := pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(str(prompt))), uintptr(unsafe.Pointer(str("自動清理"))), MB_YESNO|MB_ICONWARNING|MB_DEFBUTTON2)
		if yes != IDYES {
			return
		}
	}
	a.update(func(c *state.Config) { c.AutoTempCleanupOptIn = !current })
}

func (a *Application) autoTempCleanupIfDue() {
	c := a.store.Snapshot()
	if !c.AutoTempCleanupOptIn {
		return
	}
	if a.autoCleanCheck.After(time.Now().Add(-time.Hour)) {
		return
	}
	a.autoCleanCheck = time.Now()
	if date, e := time.Parse(time.RFC3339, c.TempCleanLast); e == nil && time.Since(date) < 24*time.Hour {
		return
	}
	a.cleanMu.Lock()
	if a.cleanBusy {
		a.cleanMu.Unlock()
		return
	}
	a.cleanBusy = true
	a.cleanMu.Unlock()
	go func() {
		plan, err := maintenance.Scan(os.TempDir(), c.TempCleanDays, time.Now())
		if err != nil {
			a.cleanMu.Lock()
			a.cleanErr = err
			a.cleanBusy = false
			a.cleanMu.Unlock()
			pPostMessage.Call(a.hwnd, WM_USER+30, 0, 0)
			return
		}
		a.runTempCleanup(plan)
	}()
}
