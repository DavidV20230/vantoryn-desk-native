package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
)

var errPresentMonPermission = errors.New("ETW 擷取權限不足；未變更 Windows 權限。由管理員確認授權後可手動重試。")

func presentMonCaptureSessionName() string {
	var nonce [12]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return ""
	}
	return "VantorynDesk_" + strconv.Itoa(os.Getpid()) + "_" + hex.EncodeToString(nonce[:])
}

func presentMonCaptureArgs(csv string, pid uint32, session string) []string {
	if pid == 0 || session == "" {
		return nil
	}
	args := []string{"--output_file", csv, "--no_console_stats", "--session_name", session}
	return append(args, "--process_id", strconv.FormatUint(uint64(pid), 10), "--terminate_on_proc_exit", "--no_track_input", "--v1_metrics")
}

func presentMonCaptureError(err error, diagnostics string) error {
	if err == nil {
		return nil
	}
	lower := strings.ToLower(diagnostics)
	switch {
	case errors.Is(err, syscall.Errno(5)), errors.Is(err, syscall.Errno(740)), strings.Contains(lower, "access denied"), strings.Contains(lower, "access is denied"), strings.Contains(lower, "0x80070005"), strings.Contains(lower, "拒絕存取"), strings.Contains(lower, "拒绝访问"), strings.Contains(lower, "elevation is required"):
		return errPresentMonPermission
	case strings.Contains(lower, "already running"):
		return errors.New("PresentMon 擷取工作階段已存在，請先關閉其他擷取")
	case strings.TrimSpace(diagnostics) != "":
		message := []rune(strings.TrimSpace(diagnostics))
		if len(message) > 160 {
			message = message[:160]
		}
		return fmt.Errorf("%v: %s", err, string(message))
	default:
		return err
	}
}
