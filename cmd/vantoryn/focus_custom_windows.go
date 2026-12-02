//go:build windows

package main

import (
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"strconv"
	"strings"
	"unsafe"
)

func (a *Application) applyFocusDurations() {
	limits := [3]int{240, 120, 240}
	var values [3]int
	for i, field := range a.focusDurationEdits {
		value, err := strconv.Atoi(strings.TrimSpace(windowText(field)))
		if err != nil || value < 1 || value > limits[i] {
			message(a.handles["focus"], "自訂計時", fmt.Sprintf("請輸入 1–%d 分鐘。", limits[i]))
			return
		}
		values[i] = value
	}
	a.setFocusDurations(values)
}

func (a *Application) setFocusDurations(values [3]int) {
	a.update(func(c *state.Config) {
		c.FocusMinutes, c.BreakMinutes, c.FocusLongBreakMinutes = values[0], values[1], values[2]
	})
	if !a.mimiFocusInProgress() {
		minutes := values[0]
		if a.focusBreak {
			c := a.store.Snapshot()
			minutes = focusBreakMinutes(c.FocusCompleted, values[1], values[2], c.FocusLongBreakEvery)
		}
		a.focusPeriodSeconds, a.focusSeconds = minutes*60, minutes*60
		a.focusPaused = false
	}
	if hwnd := a.handles["focus"]; hwnd != 0 {
		invalidate(hwnd)
	}
}

func (a *Application) chooseFocusPreset(hwnd uintptr) {
	h, _, _ := pCreatePopupMenu.Call()
	if h == 0 {
		return
	}
	defer pDestroyMenu.Call(h)
	c := a.store.Snapshot()
	current := [3]int{c.FocusMinutes, c.BreakMinutes, c.FocusLongBreakMinutes}
	for i, p := range focusPresets {
		flags := uintptr(MF_STRING)
		if p.durations == current {
			flags |= 8
		}
		pAppendMenu.Call(h, flags, uintptr(i+1), uintptr(unsafe.Pointer(str(uiText(p.label)))))
	}
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	id, _, _ := pTrackPopupMenu.Call(h, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	if id == 0 || id > uintptr(len(focusPresets)) {
		return
	}
	values := focusPresets[id-1].durations
	for i, field := range a.focusDurationEdits {
		if field != 0 {
			pSetWindowText.Call(field, uintptr(unsafe.Pointer(str(strconv.Itoa(values[i])))))
		}
	}
	a.setFocusDurations(values)
}
