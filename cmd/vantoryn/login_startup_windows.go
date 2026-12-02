//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

const loginRunSubkey = `Software\Microsoft\Windows\CurrentVersion\Run`
const loginRunValue = "VantorynDesk.UserStartup"

type loginStartupBackend interface {
	Read() (string, error)
	Write(string) error
}
type winLoginStartup struct{}

var loginRegCreate = syscall.NewLazyDLL("advapi32.dll").NewProc("RegCreateKeyExW")
var loginRegSet = syscall.NewLazyDLL("advapi32.dll").NewProc("RegSetValueExW")
var loginRegDelete = syscall.NewLazyDLL("advapi32.dll").NewProc("RegDeleteValueW")

func openLoginRun(access uint32) (syscall.Handle, error) {
	var key syscall.Handle
	err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, str(loginRunSubkey), 0, access, &key)
	return key, err
}
func (winLoginStartup) Read() (string, error) {
	key, err := openLoginRun(1)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer syscall.RegCloseKey(key)
	var kind uint32
	var value [512]uint16
	length := uint32(len(value) * 2)
	err = syscall.RegQueryValueEx(key, str(loginRunValue), nil, &kind, (*byte)(unsafe.Pointer(&value[0])), &length)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if kind != 1 || length%2 != 0 || length > uint32(len(value)*2) {
		return "", errors.New("unrecognized startup entry")
	}
	return syscall.UTF16ToString(value[:length/2]), nil
}
func (winLoginStartup) Write(value string) error {
	key, err := openLoginRun(2)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		if value == "" {
			return nil
		}
		// A new local user profile may not have a Run key yet.
		result, _, _ := loginRegCreate.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(str(loginRunSubkey))), 0, 0, 0, 2, 0, uintptr(unsafe.Pointer(&key)), 0)
		if result != 0 {
			return syscall.Errno(result)
		}
		err = nil
	}
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(key)
	var result uintptr
	if value == "" {
		result, _, _ = loginRegDelete.Call(uintptr(key), uintptr(unsafe.Pointer(str(loginRunValue))))
		if result == uintptr(syscall.ERROR_FILE_NOT_FOUND) {
			return nil
		}
	} else {
		utf16, err := syscall.UTF16FromString(value)
		if err != nil {
			return err
		}
		result, _, _ = loginRegSet.Call(uintptr(key), uintptr(unsafe.Pointer(str(loginRunValue))), 0, 1, uintptr(unsafe.Pointer(&utf16[0])), uintptr(len(utf16)*2))
	}
	if result != 0 {
		return syscall.Errno(result)
	}
	return nil
}

type loginStartupState struct {
	backend        loginStartupBackend
	executable     string
	known, enabled bool
}

func (s *loginStartupState) command() (string, error) {
	e := s.executable
	if e == "" {
		var err error
		e, err = os.Executable()
		if err != nil {
			return "", err
		}
	}
	if strings.ContainsAny(e, "\x00\r\n\"") || !strings.HasSuffix(strings.ToLower(e), ".exe") {
		return "", fmt.Errorf("unsupported executable path")
	}
	// The per-user Run entry must be an exact quoted executable path, not a shell command.
	value := "\"" + e + "\""
	if len(syscall.StringToUTF16(value)) > 260 {
		return "", errors.New("startup path is too long")
	}
	return value, nil
}
func (s *loginStartupState) platform() loginStartupBackend {
	if s.backend != nil {
		return s.backend
	}
	return winLoginStartup{}
}
func (s *loginStartupState) refresh() error {
	s.known = true
	command, err := s.command()
	if err != nil {
		return err
	}
	actual, err := s.platform().Read()
	if err != nil {
		return err
	}
	s.enabled = strings.EqualFold(actual, command)
	return nil
}
func (s *loginStartupState) active() bool {
	if !s.known {
		_ = s.refresh()
	}
	return s.enabled
}
func (s *loginStartupState) toggle() error {
	if err := s.refresh(); err != nil {
		return err
	}
	command, err := s.command()
	if err != nil {
		return err
	}
	desired := !s.enabled
	if !desired {
		command = ""
	}
	if err = s.platform().Write(command); err != nil {
		return err
	}
	if err = s.refresh(); err != nil {
		return err
	}
	if s.enabled != desired {
		return errors.New("Windows did not save the startup choice")
	}
	return nil
}
func (a *Application) toggleLoginStartup(hwnd uintptr) {
	if err := a.loginStartup.toggle(); err != nil {
		message(hwnd, uiText(loginStartupLabel()), uiPick("無法更新開機啟動設定。", "无法更新开机启动设置。", "Couldn't update Windows startup.", "Windows の起動設定を更新できませんでした。"))
	}
	invalidate(hwnd)
}
