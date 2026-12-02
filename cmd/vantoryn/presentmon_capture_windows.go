//go:build windows

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

type captureDiagnosticBuffer struct{ bytes.Buffer }

func (b *captureDiagnosticBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if remaining := 4096 - b.Len(); remaining > 0 {
		_, _ = b.Buffer.Write(p[:min(len(p), remaining)])
	}
	return n, nil
}

// PresentMonCapture is exclusively a controller for an external, genuine
// Intel PresentMon installation. We never generate synthetic FPS samples.
const (
	bundledPresentMonName   = "PresentMon-2.6.0-x64.exe"
	bundledPresentMonSize   = 980320
	bundledPresentMonSHA256 = "b2a706bc6ad475749e3b7e3409263aa1e6906d45bdcf993f6dbc0f660188f1af"
)

var errPresentMonUnverified = errors.New("只接受套件提供的 Intel PresentMon 2.6.0，未執行未驗證的檔案。")

func presentMonBundlePaths() []string {
	executable, err := os.Executable()
	if err != nil {
		return nil
	}
	dir := filepath.Dir(executable)
	return []string{
		filepath.Join(dir, bundledPresentMonName),
		filepath.Join(dir, "third_party", bundledPresentMonName),
		filepath.Join(dir, "Source", "third_party", bundledPresentMonName),
	}
}

func hasPresentMonBundle() bool {
	if len(embeddedFrameCollector) == bundledPresentMonSize {
		return true
	}
	for _, p := range presentMonBundlePaths() {
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() && info.Size() == bundledPresentMonSize {
			return true
		}
	}
	return false
}

// Keep the checked image open with write/delete sharing denied until the
// process/owned-session cleanup exits. Never search PATH or touch a UNC file.
func openTrustedPresentMon(path string) (*os.File, string, error) {
	path = strings.TrimSpace(path)
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || !strings.EqualFold(filepath.Ext(path), ".exe") {
		return nil, "", errPresentMonUnverified
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || strings.HasPrefix(resolved, `\\`) {
		return nil, "", errPresentMonUnverified
	}
	name, err := syscall.UTF16PtrFromString(resolved)
	if err != nil {
		return nil, "", errPresentMonUnverified
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil,
		syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, "", errPresentMonUnverified
	}
	f := os.NewFile(uintptr(h), resolved)
	if f == nil {
		_ = syscall.CloseHandle(h)
		return nil, "", errPresentMonUnverified
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() != bundledPresentMonSize {
		_ = f.Close()
		return nil, "", errPresentMonUnverified
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil || hex.EncodeToString(hash.Sum(nil)) != bundledPresentMonSHA256 {
		_ = f.Close()
		return nil, "", errPresentMonUnverified
	}
	return f, resolved, nil
}

func (a *Application) openPresentMon(manual bool) (*os.File, string, error) {
	if f, path, err := openIntegratedCollector(); err == nil {
		return f, path, nil
	}
	for _, p := range presentMonBundlePaths() {
		if f, verified, err := openTrustedPresentMon(p); err == nil {
			return f, verified, nil
		}
	}
	if manual {
		return openTrustedPresentMon(a.store.Snapshot().PresentMonCLIPath)
	}
	return nil, "", errPresentMonUnverified
}

func (a *Application) togglePresentMon() {
	a.perfMu.Lock()
	cmd := a.perfCmd
	if cmd != nil {
		a.gameCaptureManualStopPID = a.gameTargetPID
		a.perfStopping = true
		a.perfMu.Unlock()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		} // only our child process
		return
	}
	a.perfMu.Unlock()
	a.startPresentMon(true)
}

func (a *Application) startPresentMon(manual bool) {
	if a.fpsSetup == fpsChecking {
		return
	}
	if a.presentMonPermissionDenied() {
		if manual && a.fpsActivationNeeded() {
			a.offerFPSProvider(a.handles["gaming"])
		}
		return
	}
	a.perfMu.Lock()
	if a.perfCmd != nil || a.perfStarting {
		a.perfMu.Unlock()
		return
	}
	a.perfStarting = true
	a.perfMu.Unlock()
	defer func() { a.perfMu.Lock(); a.perfStarting = false; a.perfMu.Unlock() }()
	image, path, trustErr := a.openPresentMon(manual)
	if trustErr != nil {
		a.perfMu.Lock()
		a.perfErr = trustErr
		a.perfMu.Unlock()
		return
	}
	started := false
	defer func() {
		if !started {
			_ = image.Close()
		}
	}()
	if !a.gameTargetAvailable() && (!manual || !a.chooseGameTarget(a.handles["gaming"])) {
		return
	}
	if !a.gameTargetAvailable() {
		return
	}
	pid := a.gameTargetPID
	a.gameCaptureManualStopPID = 0
	a.gameAutoCaptureAttemptPID = pid
	dir := filepath.Join(filepath.Dir(a.store.Path), "captures")
	if err := os.MkdirAll(dir, 0700); err != nil {
		a.perfMu.Lock()
		a.perfErr = err
		a.perfMu.Unlock()
		if manual {
			message(a.hwnd, "PresentMon", err.Error())
		}
		return
	}
	csv := filepath.Join(dir, fmt.Sprintf("real-fps-%s.csv", time.Now().Format("20060102-150405.000000000")))
	session := presentMonCaptureSessionName()
	args := presentMonCaptureArgs(csv, pid, session)
	if len(args) == 0 {
		return
	}
	command := exec.Command(path, args...)
	var diagnostics captureDiagnosticBuffer
	command.Stdout = &diagnostics
	command.Stderr = &diagnostics
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := command.Start(); err != nil {
		err = presentMonCaptureError(err, "")
		a.perfMu.Lock()
		a.perfErr = err
		a.perfMu.Unlock()
		if manual {
			message(a.hwnd, "PresentMon 啟動失敗", err.Error())
		}
		return
	}
	started = true
	a.perfMu.Lock()
	a.perfCmd = command
	a.perfStopping = false
	a.perfErr = nil
	a.perfMu.Unlock()
	a.gameTelemetry.ownedFPS = fpsSampleInput{csv, pid}
	a.update(func(c *state.Config) { c.PerformanceCSVPath = csv })
	a.lastCheckedFPS = time.Time{}
	go func() {
		defer image.Close()
		e := command.Wait()
		e = presentMonCaptureError(e, diagnostics.String())
		a.perfMu.Lock()
		deliberate := a.perfStopping
		a.perfMu.Unlock()
		if deliberate {
			// Only clean up the randomly named session created by this child.
			ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
			cleanup := exec.CommandContext(ctx, path, "--terminate_existing_session", "--session_name", session)
			cleanup.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
			_ = cleanup.Run()
			cancel()
		}
		a.perfMu.Lock()
		if a.perfCmd == command {
			a.perfCmd = nil
		}
		a.perfStopping = false
		if !deliberate {
			if e == nil {
				e = errors.New("PresentMon 已結束")
			}
			a.perfErr = e
		} else {
			a.perfErr = nil
		}
		a.perfMu.Unlock()
		pPostMessage.Call(a.hwnd, WM_USER+27, 0, 0)
	}()
}

func (a *Application) presentMonPermissionDenied() bool {
	a.perfMu.Lock()
	defer a.perfMu.Unlock()
	return a.fpsSetup == fpsBlocked || errors.Is(a.perfErr, errPresentMonPermission)
}

func (a *Application) presentMonStatus() (running bool, info string) {
	a.perfMu.Lock()
	defer a.perfMu.Unlock()
	if a.perfCmd != nil {
		return true, "PresentMon 擷取中"
	}
	if a.perfErr != nil {
		return false, "PresentMon: " + uiText(a.perfErr.Error())
	}
	if !hasPresentMonBundle() && a.store.Snapshot().PresentMonCLIPath == "" {
		return false, "需安裝 Intel PresentMon"
	}
	return false, "PresentMon 已準備"
}

func (a *Application) stopOwnedPresentMon() {
	a.perfMu.Lock()
	cmd := a.perfCmd
	if cmd != nil {
		a.perfStopping = true
	}
	a.perfMu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (a *Application) stopGamingCapture() {
	a.gameCaptureManualStopPID = a.gameTargetPID
	a.stopOwnedPresentMon()
	if s := a.pmFPSWorker; s != nil && s.cancel != nil {
		s.cancel()
	}
	a.pmFPS, a.performanceFPS = fpsSnapshot{}, fpsSnapshot{}
	a.rtssFPS = rtssFPSState{}
}

func (a *Application) gameCaptureButton() (string, bool) {
	if a.fpsConsentResult != nil {
		return uiPick("正在啟用 FPS…", "正在启用 FPS…", "Enabling FPS…", "FPS を有効化中…"), false
	}
	if a.fpsActivationNeeded() {
		return uiPick("啟用 FPS 擷取", "启用 FPS 采集", "Enable FPS capture", "FPS 計測を有効にする"), false
	}
	running, _ := a.presentMonStatus()
	if !a.store.Snapshot().GameAutoTarget && a.gameCaptureManualStopPID != a.gameTargetPID && (running || (a.gameTargetPID != 0 && a.pmFPSWorker != nil && a.pmFPSWorker.pid == a.gameTargetPID)) {
		return uiPick("停止手動擷取", "停止手动捕获", "Stop manual capture", "手動計測を停止"), true
	}
	return uiPick("手動擷取", "手动捕获", "Manual capture", "手動計測"), false
}
func (a *Application) clickGameCaptureAction(hwnd uintptr) {
	if a.fpsConsentResult != nil {
		return
	}
	if a.fpsActivationNeeded() {
		a.offerFPSProvider(hwnd)
		return
	}
	if _, stopping := a.gameCaptureButton(); stopping {
		a.stopGamingCapture()
	} else if a.chooseGameTarget(hwnd) {
		a.startSelectedGameFPS(hwnd)
	}
	invalidate(hwnd)
}
