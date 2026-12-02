//go:build windows

package main

import (
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"unsafe"
)

var getLogicalDrives = kernel32.NewProc("GetLogicalDrives")

func availableSystemDrives() []string {
	mask, _, _ := getLogicalDrives.Call()
	out := make([]string, 0, 8)
	for i := 0; i < 26; i++ {
		if mask&(1<<i) != 0 {
			letter := fmt.Sprintf("%c:", 'A'+i)
			var available, total, free uint64
			if ok, _, _ := pGetDiskFreeSpaceEx.Call(uintptr(unsafe.Pointer(str(letter+"\\"))), uintptr(unsafe.Pointer(&available)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&free))); ok != 0 && total > 0 {
				out = append(out, letter)
			}
		}
	}
	return out
}
func (a *Application) showSystemDriveMenu(hwnd uintptr) {
	drives := availableSystemDrives()
	if len(drives) == 0 {
		message(hwnd, "磁碟監控", "目前沒有可讀取的磁碟容量。")
		return
	}
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	selected := a.store.Snapshot().SystemDrive
	for i, drive := range drives {
		label := drive
		if drive == selected {
			label = "✓ " + drive
		}
		pAppendMenu.Call(menu, MF_STRING, uintptr(5200+i), uintptr(unsafe.Pointer(str(uiText(label)))))
	}
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	choice, _, _ := pTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	if choice < 5200 || choice >= uintptr(5200+len(drives)) {
		return
	}
	a.update(func(c *state.Config) { c.SystemDrive = drives[choice-5200] })
	a.readTelemetry()
}
