//go:build windows

package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

// INotificationSettings is the user's Windows notification broker. Setting 0 is
// the global app notification switch. It notifies Windows consumers immediately.
var notificationClass = webGUID{0xd18705be, 0xfc2f, 0x44c8, [8]byte{0xae, 0xff, 0x1c, 0xd4, 0x9a, 0xea, 0x8f, 0xc1}}
var notificationInterface = webGUID{0x443b1739, 0x3779, 0x4aba, [8]byte{0x95, 0x3b, 0x9e, 0x4f, 0xf8, 0x4d, 0xd4, 0xb6}}

func notificationBroker() (uintptr, error) {
	var obj uintptr
	hr, _, _ := audioCoCreate.Call(uintptr(unsafe.Pointer(&notificationClass)), 0, 4, uintptr(unsafe.Pointer(&notificationInterface)), uintptr(unsafe.Pointer(&obj)))
	if webFailed(hr) || obj == 0 {
		return 0, fmt.Errorf("此 Windows 版本未提供通知開關（%s）", hresultString(hr))
	}
	return obj, nil
}
func notificationValue(obj uintptr, slot int) (bool, error) {
	var value int64
	if hr := comWebCall(obj, slot, 0, uintptr(unsafe.Pointer(&value))); webFailed(hr) {
		return false, fmt.Errorf("無法讀取通知設定（%s）", hresultString(hr))
	}
	return value != 0, nil
}
func setNotifications(obj uintptr, enabled bool) error {
	locked, err := notificationValue(obj, 6)
	if err != nil {
		return err
	}
	if locked {
		return errors.New("Windows 系統管理員已鎖定通知設定")
	}
	var n uintptr
	if enabled {
		n = 1
	}
	if hr := comWebCall(obj, 5, 0, n, 0); webFailed(hr) {
		return fmt.Errorf("Windows 未套用通知設定（%s）", hresultString(hr))
	}
	got, err := notificationValue(obj, 4)
	if err != nil {
		return err
	}
	if got != enabled {
		return errors.New("Windows 回報的通知狀態與要求不符")
	}
	return nil
}

type quietLease struct {
	Token             string
	PreviouslyEnabled bool
	Until             time.Time
}
type quietResult struct {
	Lease   quietLease
	Enabled bool
	Err     error
}

func quietDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "VantorynDesk", "Notifications"), nil
}
func readQuiet(dir string) (quietLease, error) {
	var s quietLease
	data, err := os.ReadFile(filepath.Join(dir, "session.json"))
	if os.IsNotExist(err) {
		return s, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &s)
	}
	if err == nil && len(s.Token) != 32 {
		err = errors.New("勿擾還原紀錄損毀")
	}
	return s, err
}
func writeQuiet(dir string, s quietLease) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "session.json")
	f, err := os.CreateTemp(dir, "session-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func quietTask(name string, args ...string) error {
	command := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "schtasks.exe"), args...)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s失敗（%w）", name, err)
	}
	return nil
}
func taskName(s quietLease) string { return "VantorynDesk-Notifications-" + s.Token }
func xmlText(value string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(value))
	return b.String()
}
func installQuietTimer(dir string, s quietLease) error {
	// Keep the one-shot restore action valid if the portable EXE is moved.
	helper := filepath.Join(dir, "restore-notifications-c20.exe")
	if _, err := os.Stat(helper); os.IsNotExist(err) {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		src, err := os.Open(exe)
		if err != nil {
			return err
		}
		defer src.Close()
		dst, err := os.CreateTemp(dir, "helper-*.tmp")
		if err != nil {
			return err
		}
		defer os.Remove(dst.Name())
		_, err = io.Copy(dst, src)
		closeErr := dst.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		if err = os.Rename(dst.Name(), helper); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	u, err := user.Current()
	if err != nil {
		return err
	}
	sid := xmlText(u.Uid)
	task := `<?xml version="1.0" encoding="UTF-16"?><Task version="1.3" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task"><Triggers><TimeTrigger><StartBoundary>` + s.Until.UTC().Format(time.RFC3339) + `</StartBoundary><Enabled>true</Enabled></TimeTrigger><LogonTrigger><Enabled>true</Enabled><UserId>` + sid + `</UserId></LogonTrigger></Triggers><Principals><Principal id="User"><UserId>` + sid + `</UserId><LogonType>InteractiveToken</LogonType><RunLevel>LeastPrivilege</RunLevel></Principal></Principals><Settings><MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy><DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries><StopIfGoingOnBatteries>false</StopIfGoingOnBatteries><StartWhenAvailable>true</StartWhenAvailable><ExecutionTimeLimit>PT2M</ExecutionTimeLimit><RestartOnFailure><Interval>PT1M</Interval><Count>3</Count></RestartOnFailure></Settings><Actions Context="User"><Exec><Command>` + xmlText(helper) + `</Command><Arguments>--restore-notifications ` + s.Token + `</Arguments></Exec></Actions></Task>`
	buf := []byte{0xff, 0xfe}
	for _, r := range utf16.Encode([]rune(task)) {
		buf = append(buf, byte(r), byte(r>>8))
	}
	f, err := os.CreateTemp(dir, "timer-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(buf)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return quietTask("建立 Windows 定時還原", "/Create", "/TN", taskName(s), "/XML", f.Name())
}

func quietAction(dir, action, token string, until time.Time) (result quietResult) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cleanup, err := initializeWebCOM()
	if err != nil {
		result.Err = err
		return
	}
	defer cleanup()
	// UI and a scheduled restore can reach the journal at the same time.
	lock, _, e := createInstanceMutex.Call(0, 0, uintptr(unsafe.Pointer(str("Local\\VantorynDesk-Quiet-"+instanceSuffix(dir)))))
	if lock == 0 {
		result.Err = e
		return
	}
	defer closeHandle.Call(lock)
	wait, _, _ := kernel32.NewProc("WaitForSingleObject").Call(lock, 10000)
	if wait != 0 && wait != 0x80 {
		result.Err = errors.New("通知設定忙碌，請稍後再試")
		return
	}
	defer kernel32.NewProc("ReleaseMutex").Call(lock)
	s, err := readQuiet(dir)
	result.Lease = s
	if err != nil {
		result.Err = err
		return
	}
	if action == "timer" && (s.Token != token || s.Until.IsZero() || time.Now().Before(s.Until)) {
		return
	}
	obj, err := notificationBroker()
	if err != nil {
		result.Err = err
		return
	}
	defer comWebCall(obj, 2)
	result.Enabled, err = notificationValue(obj, 4)
	if err != nil {
		result.Err = err
		return
	}
	if action == "start" && s.Token == "" {
		if result.Enabled {
			restricted, e := notificationValue(obj, 6)
			if e != nil {
				result.Err = e
				return
			}
			if restricted {
				result.Err = errors.New("Windows 系統管理員已鎖定通知設定")
				return
			}
		}
		if err = os.MkdirAll(dir, 0700); err != nil {
			result.Err = err
			return
		}
		var nonce [16]byte
		if _, err = rand.Read(nonce[:]); err != nil {
			result.Err = err
			return
		}
		s = quietLease{hex.EncodeToString(nonce[:]), result.Enabled, until}
		if !until.IsZero() {
			if err = installQuietTimer(dir, s); err != nil {
				result.Err = err
				return
			}
		}
		if err = writeQuiet(dir, s); err != nil {
			if !until.IsZero() {
				_ = quietTask("移除計時", "/Delete", "/TN", taskName(s), "/F")
			}
			result.Err = err
			return
		}
		result.Lease = s
		if result.Enabled {
			if err = setNotifications(obj, false); err != nil {
				// Keep recovery information if the write succeeded but readback failed.
				if unchanged, e := notificationValue(obj, 4); e == nil && unchanged {
					if !s.Until.IsZero() {
						_ = quietTask("移除計時", "/Delete", "/TN", taskName(s), "/F")
					}
					if os.Remove(filepath.Join(dir, "session.json")) == nil {
						result.Lease = quietLease{}
					}
				}
				result.Err = err
				return
			}
		}
		result.Enabled = false
		return
	}
	if s.Token != "" && (action == "stop" || action == "timer" || result.Enabled || (!s.Until.IsZero() && !time.Now().Before(s.Until))) {
		if s.PreviouslyEnabled && !result.Enabled {
			if err = setNotifications(obj, true); err != nil {
				result.Err = err
				return
			}
			result.Enabled = true
		}
		if !s.Until.IsZero() {
			if err = quietTask("移除還原排程", "/Delete", "/TN", taskName(s), "/F"); err != nil {
				// Already-removed tasks are harmless. Retain the journal if a real task remains.
				if quietTask("查詢排程", "/Query", "/TN", taskName(s)) == nil {
					result.Err = err
					return
				}
			}
		}
		err = os.Remove(filepath.Join(dir, "session.json"))
		if err != nil && !os.IsNotExist(err) {
			result.Err = err
			return
		}
		result.Lease = quietLease{}
	}
	return
}

func runQuietHelper() bool {
	if len(os.Args) < 2 || os.Args[1] != "--restore-notifications" {
		return false
	}
	if len(os.Args) != 3 || len(os.Args[2]) != 32 || strings.ContainsAny(os.Args[2], "/\\") {
		os.Exit(2)
	}
	if _, err := hex.DecodeString(os.Args[2]); err != nil {
		os.Exit(2)
	}
	exe, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	r := quietAction(filepath.Dir(exe), "timer", os.Args[2], time.Time{})
	if r.Err != nil {
		os.Exit(1)
	}
	return true
}
