//go:build windows

package main

import (
	"os"
	"unsafe"
)

func openBundledSource(hwnd uintptr) {
	exe, err := os.Executable()
	if err != nil {
		message(hwnd, "原始碼", "無法取得目前程式位置。")
		return
	}
	dir := bundledSourceDir(exe)
	if dir == "" {
		message(hwnd, "原始碼", "請解壓縮完整 Windows 測試封包；同版原始碼位於 EXE 旁的 Source 資料夾。")
		return
	}
	result, _, _ := pShellExecute.Call(hwnd, uintptr(unsafe.Pointer(str("open"))), uintptr(unsafe.Pointer(str(dir))), 0, 0, uintptr(SW_SHOW))
	if result <= 32 {
		message(hwnd, "原始碼", "無法開啟 Source 資料夾。")
	}
}
