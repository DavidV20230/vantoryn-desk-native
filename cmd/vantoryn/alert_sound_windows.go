//go:build windows

package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var winmm = syscall.NewLazyDLL("winmm.dll")
var pPlaySound = winmm.NewProc("PlaySoundW")
var pMCISendString = winmm.NewProc("mciSendStringW")

func pickAlertSound(owner uintptr) string {
	filter := utf16.Encode([]rune("音效 (*.wav;*.mp3)\x00*.wav;*.mp3\x00\x00"))
	buf := make([]uint16, 2048)
	dlg := OPENFILENAMEW{Size: uint32(unsafe.Sizeof(OPENFILENAMEW{})), Owner: owner, Filter: &filter[0], FilterIndex: 1, File: &buf[0], MaxFile: uint32(len(buf)), Flags: 0x00001000 | 0x00000800 | 0x00080000, Title: str("選擇提醒音樂（WAV 或 MP3）")}
	ok, _, _ := pGetOpenFileName.Call(uintptr(unsafe.Pointer(&dlg)))
	if ok == 0 {
		return ""
	}
	return strings.TrimSpace(syscall.UTF16ToString(buf))
}

func importAlertSound(source string) (string, error) {
	ext := strings.ToLower(filepath.Ext(source))
	if ext != ".wav" && ext != ".mp3" {
		return "", fmt.Errorf("只支援 WAV 或 MP3")
	}
	f, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil || stat.IsDir() || stat.Size() < 1 || stat.Size() > 32<<20 {
		return "", fmt.Errorf("檔案需為 32 MB 以下的 WAV 或 MP3")
	}
	configPath, err := state.ConfigPath()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(filepath.Dir(configPath), "sounds")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "alert-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(tmp, hash), f)
	closeErr := tmp.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	destination := filepath.Join(dir, fmt.Sprintf("%x%s", hash.Sum(nil)[:12], ext))
	if _, err := os.Stat(destination); err == nil {
		return destination, nil
	}
	if err := os.Rename(tmp.Name(), destination); err != nil {
		return "", err
	}
	return destination, nil
}

func mci(command string, notify uintptr) uint32 {
	r, _, _ := pMCISendString.Call(uintptr(unsafe.Pointer(str(command))), 0, 0, notify)
	return uint32(r)
}

func stopAlertSound() {
	pPlaySound.Call(0, 0, 0)
	_ = mci("close vantoryn_alert", 0)
}

func (a *Application) tryCustomAlertSound(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	if strings.EqualFold(filepath.Ext(path), ".wav") {
		if ok, _, _ := pPlaySound.Call(uintptr(unsafe.Pointer(str(path))), 0, 0x00020000|0x0001|0x0002); ok != 0 {
			return true
		}
	} else if strings.EqualFold(filepath.Ext(path), ".mp3") {
		if mci("open \""+path+"\" type mpegvideo alias vantoryn_alert", 0) == 0 {
			if mci("play vantoryn_alert notify", a.hwnd) == 0 {
				return true
			}
			_ = mci("close vantoryn_alert", 0)
		}
	}
	return false
}

func (a *Application) chooseAlertSound(kind string, owner uintptr) {
	path := pickAlertSound(owner)
	if path == "" {
		return
	}
	imported, err := importAlertSound(path)
	if err != nil {
		message(owner, "提醒音樂", err.Error())
		return
	}
	a.update(func(c *state.Config) {
		if kind == "clock" {
			c.AlarmSoundPath = imported
		} else {
			c.FocusSoundPath = imported
		}
	})
	reminder := focusReminderKind(a.focusBreak)
	if kind == "clock" {
		reminder = timedAlarm
	}
	a.playTimedReminder(reminder, a.store.Snapshot())
}
