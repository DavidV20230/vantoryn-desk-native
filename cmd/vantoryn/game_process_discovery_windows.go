//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

var gameProcessSession = kernel32.NewProc("ProcessIdToSessionId")

func knownGameRenderProcesses() []gameTarget {
	var session uint32
	if ok, _, _ := gameProcessSession.Call(uintptr(os.Getpid()), uintptr(unsafe.Pointer(&session))); ok == 0 {
		return nil
	}
	snap, err := syscall.CreateToolhelp32Snapshot(2, 0) // TH32CS_SNAPPROCESS
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(snap)
	row := syscall.ProcessEntry32{Size: uint32(unsafe.Sizeof(syscall.ProcessEntry32{}))}
	var targets []gameTarget
	for e := syscall.Process32First(snap, &row); e == nil; e = syscall.Process32Next(snap, &row) {
		exe := syscall.UTF16ToString(row.ExeFile[:])
		title := renderProcessGameTitle(exe)
		if title == "" {
			continue
		}
		var s uint32
		if ok, _, _ := gameProcessSession.Call(uintptr(row.ProcessID), uintptr(unsafe.Pointer(&s))); ok != 0 && s == session {
			targets = append(targets, gameTarget{PID: row.ProcessID, Exe: exe, Title: title})
		}
	}
	return targets
}

func automaticBackgroundTarget(windows, renderers []gameTarget) gameTarget {
	matches := make(map[uint32]gameTarget)
	for _, c := range renderers {
		if c.PID != 0 && renderProcessGameTitle(c.Exe) != "" {
			matches[c.PID] = c
		}
	}
	for _, c := range windows {
		if c.PID != 0 && safeAutoGameWindow(c.Exe, c.Path, c.Title, c.Width, c.Height, c.AreaWidth, c.AreaHeight) {
			matches[c.PID] = c
		}
	}
	if len(matches) != 1 {
		return gameTarget{}
	}
	for _, c := range matches {
		return c
	}
	return gameTarget{}
}
