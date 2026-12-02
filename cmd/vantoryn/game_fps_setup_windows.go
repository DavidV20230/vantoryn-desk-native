//go:build windows

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

type fpsSetupState uint8

const (
	fpsNotChecked fpsSetupState = iota
	fpsChecking
	fpsPermitted
	fpsBlocked
	fpsCheckUnavailable
)

func fpsSetupArgs(pid uint32, session string) []string {
	if pid == 0 || session == "" {
		return nil
	}
	return []string{"--process_id", strconv.FormatUint(uint64(pid), 10), "--session_name", session,
		"--no_csv", "--no_console_stats", "--no_track_input", "--timed", "1", "--terminate_after_timed"}
}

// The check uses the same verified PresentMon and Windows token as capture,
// targets only this app, and produces no FPS file. Never requests elevation.
func runFPSSetup(parent context.Context) fpsSetupState {
	session := presentMonCaptureSessionName()
	args := fpsSetupArgs(uint32(os.Getpid()), session)
	if args == nil {
		return fpsCheckUnavailable
	}
	paths := append([]string{""}, presentMonBundlePaths()...)
	for _, candidate := range paths {
		var image *os.File
		var path string
		var err error
		if candidate == "" {
			image, path, err = openIntegratedCollector()
		} else {
			image, path, err = openTrustedPresentMon(candidate)
		}
		if err != nil {
			continue
		}
		defer image.Close()
		ctx, cancel := context.WithTimeout(parent, 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, path, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		var logs captureDiagnosticBuffer
		cmd.Stdout, cmd.Stderr = &logs, &logs
		result := cmd.Run()
		if ctx.Err() != nil {
			// Reap only the check's own random session after a cancelled or hung child.
			if cmd.Process != nil {
				cleanCtx, stop := context.WithTimeout(context.Background(), 2*time.Second)
				defer stop()
				clean := exec.CommandContext(cleanCtx, path, "--terminate_existing_session", "--session_name", session)
				clean.SysProcAttr = cmd.SysProcAttr
				_ = clean.Run()
			}
			return fpsCheckUnavailable
		}
		err = presentMonCaptureError(result, logs.String())
		if errors.Is(err, errPresentMonPermission) {
			return fpsBlocked
		}
		if err == nil {
			return fpsPermitted
		}
		return fpsCheckUnavailable
	}
	return fpsCheckUnavailable
}

func (a *Application) beginFPSSetup(force bool) {
	if a.fpsServiceReady || a.fpsConsentResult != nil {
		return
	}
	if a.fpsSetup == fpsNotChecked && pmRunServiceExists() {
		a.fpsServiceReady = true
		return
	}
	if a.fpsSetupResult != nil || (!force && a.fpsSetup != fpsNotChecked) {
		return
	}
	if running, _ := a.presentMonStatus(); running {
		return
	}
	a.fpsSetup = fpsChecking
	result := make(chan fpsSetupState, 1)
	ctx, cancel := context.WithCancel(context.Background())
	a.fpsSetupResult, a.fpsSetupCancel = result, cancel
	go func() { result <- runFPSSetup(ctx) }()
	a.redrawWidgets("gaming")
}

func (a *Application) pollFPSSetup() {
	if a.fpsSetupResult == nil {
		return
	}
	select {
	case result := <-a.fpsSetupResult:
		a.fpsSetupCancel()
		a.fpsSetupResult, a.fpsSetupCancel = nil, nil
		a.fpsSetup = result
		if result == fpsPermitted {
			a.perfMu.Lock()
			if errors.Is(a.perfErr, errPresentMonPermission) {
				a.perfErr = nil
			}
			a.perfMu.Unlock()
			a.gameAutoCaptureAttemptPID = 0
		}
		a.redrawWidgets("gaming")
	default:
	}
}

func (a *Application) closeFPSSetup() {
	if a.fpsSetupCancel != nil {
		a.fpsSetupCancel()
		a.fpsSetupResult, a.fpsSetupCancel = nil, nil
		a.fpsSetup = fpsNotChecked
	}
}

func (a *Application) fpsSetupNotice() string {
	if a.fpsConsentResult != nil {
		return uiPick("正在啟用內附 FPS 元件…", "正在启用内置 FPS 组件…", "Enabling the built-in FPS component…", "同梱の FPS コンポーネントを有効化中…")
	}
	switch a.fpsInstallStatus {
	case fpsInstallRestart:
		return uiPick("Windows 要求重新啟動後才能啟用 FPS。", "Windows 要求重启后才能启用 FPS。", "Windows requires a restart to enable FPS.", "FPS を有効にするには Windows の再起動が必要です。")
	case fpsInstallFailed:
		return uiPick("FPS 元件未啟用，可在此重試。", "FPS 组件未启用，可在此重试。", "FPS setup did not finish. You can retry here.", "FPS を有効にできませんでした。ここから再試行できます。")
	}
	if a.fpsServiceReady {
		return ""
	}
	if a.livePMServiceFPS().Active {
		return ""
	}
	switch {
	case a.fpsSetup == fpsChecking:
		return uiPick("正在檢查 FPS 權限，不用先開遊戲…", "正在检查 FPS 权限，无需先打开游戏…", "Checking FPS access. No game needed…", "FPS の権限を確認中。ゲーム起動は不要…")
	case a.presentMonPermissionDenied():
		return uiPick("Windows 未提供 FPS 擷取", "Windows 未提供 FPS 捕获", "Windows did not allow FPS capture", "Windows が FPS 計測を許可していません")
	case a.fpsSetup == fpsCheckUnavailable && a.gameTargetPID == 0:
		return uiPick("FPS 權限尚未確認 · 可先開遊戲", "FPS 权限尚未确认 · 可先打开游戏", "FPS access unconfirmed · Launch a game", "FPS 権限未確認 · ゲームを起動できます")
	}
	return ""
}
