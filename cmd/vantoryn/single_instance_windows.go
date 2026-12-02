//go:build windows

package main

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var createInstanceMutex = kernel32.NewProc("CreateMutexW")
var findInstanceWindow = user32.NewProc("FindWindowW")

// One native process per settings profile prevents the same desktop tool from
// appearing twice. Isolated QA profiles can still run beside the owner's app.
func instanceSuffix(path string) string {
	hash := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(path))))
	return fmt.Sprintf("%x", hash[:12])
}
func holdSingleInstance(configPath string) (func(), bool, error) {
	name := str("Local\\VantorynDeskPreview17_" + instanceSuffix(configPath))
	handle, _, callErr := createInstanceMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if handle == 0 {
		return nil, false, fmt.Errorf("CreateMutexW: %v", callErr)
	}
	if callErr == syscall.ERROR_ALREADY_EXISTS {
		closeHandle.Call(handle)
		return nil, true, nil
	}
	return func() { closeHandle.Call(handle) }, false, nil
}

func showExistingInstance() {
	hwnd, _, _ := findInstanceWindow.Call(uintptr(unsafe.Pointer(str(nameClass))), uintptr(unsafe.Pointer(str("Vantoryn Desk"))))
	if hwnd != 0 {
		pSetWindowPos.Call(hwnd, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_SHOWWINDOW)
		pSetForegroundWindow.Call(hwnd)
	}
}
