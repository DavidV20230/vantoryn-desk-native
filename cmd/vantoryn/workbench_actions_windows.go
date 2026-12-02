//go:build windows

package main

import (
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const workbenchWakeDuration = 30 * time.Minute

type workbenchPlatform interface {
	animation() (on, available bool)
	setAnimation(on bool) bool
	requestWake() uintptr
	releaseWake(handle uintptr) bool
}

type windowsWorkbench struct{}

const (
	spiGetClientAreaAnimation = 0x1042
	spiSetClientAreaAnimation = 0x1043
	spiPersistAndNotify       = 0x0001 | 0x0002
	powerReasonSimpleString   = 0x00000001
	powerRequestSystem        = 1
)

var (
	workbenchKernel32   = syscall.NewLazyDLL("kernel32.dll")
	workbenchPowerNew   = workbenchKernel32.NewProc("PowerCreateRequest")
	workbenchPowerSet   = workbenchKernel32.NewProc("PowerSetRequest")
	workbenchPowerClear = workbenchKernel32.NewProc("PowerClearRequest")
)

func (windowsWorkbench) animation() (bool, bool) {
	var enabled int32
	ok, _, _ := comicSysParam.Call(spiGetClientAreaAnimation, 0, uintptr(unsafe.Pointer(&enabled)), 0)
	return enabled != 0, ok != 0
}

func (windowsWorkbench) setAnimation(on bool) bool {
	var v uintptr
	if on {
		v = 1
	}
	ok, _, _ := comicSysParam.Call(spiSetClientAreaAnimation, 0, v, spiPersistAndNotify)
	return ok != 0
}

// REASON_CONTEXT's simple string occupies the first member of its union.
// Keep the other union words zero-initialized and preserve native alignment.
type workbenchPowerReason struct {
	version, flags uint32
	reason         *uint16
	reserved       [2]uintptr
}

func (windowsWorkbench) requestWake() uintptr {
	reason := workbenchPowerReason{flags: powerReasonSimpleString, reason: str("Vantoryn Desk: temporary user-requested idle sleep pause")}
	h, _, _ := workbenchPowerNew.Call(uintptr(unsafe.Pointer(&reason)))
	if h == 0 || h == ^uintptr(0) {
		return 0
	}
	ok, _, _ := workbenchPowerSet.Call(h, powerRequestSystem)
	if ok == 0 {
		_ = syscall.CloseHandle(syscall.Handle(h))
		return 0
	}
	return h
}

func (windowsWorkbench) releaseWake(handle uintptr) bool {
	cleared, _, _ := workbenchPowerClear.Call(handle, powerRequestSystem)
	err := syscall.CloseHandle(syscall.Handle(handle))
	return cleared != 0 || err == nil
}

func (b *workbenchProbe) platform() workbenchPlatform {
	if b.system != nil {
		return b.system
	}
	return windowsWorkbench{}
}

func (b *workbenchProbe) cancelWake() bool {
	if b.wakeHandle == 0 {
		return true
	}
	if !b.platform().releaseWake(b.wakeHandle) {
		return false
	}
	b.wakeHandle = 0
	b.wakeDeadline = time.Time{}
	return true
}

func (a *Application) expireWorkbenchWake(now time.Time) {
	w := &a.workbench
	if w.wakeHandle != 0 && !now.Before(w.wakeDeadline) {
		if !w.cancelWake() {
			w.status = "wake-unavailable"
		} else {
			w.status = "wake-ended"
		}
		invalidate(a.handles["workbench"])
	}
}

type workbenchStartupStatus uint8

const (
	workbenchStartupUnavailable workbenchStartupStatus = iota
	workbenchStartupOff
	workbenchStartupOn
	workbenchStartupOther
)

// This surface manages Vantoryn's own documented per-user Run entry only.
// A different installed copy owns a different command and is never replaced here.
func (a *Application) readWorkbenchStartup() workbenchStartupStatus {
	command, err := a.loginStartup.command()
	if err != nil {
		return workbenchStartupUnavailable
	}
	actual, err := a.loginStartup.platform().Read()
	if err != nil {
		return workbenchStartupUnavailable
	}
	switch {
	case actual == "":
		a.loginStartup.known, a.loginStartup.enabled = true, false
		return workbenchStartupOff
	case strings.EqualFold(actual, command):
		a.loginStartup.known, a.loginStartup.enabled = true, true
		return workbenchStartupOn
	default:
		a.loginStartup.known, a.loginStartup.enabled = true, false
		return workbenchStartupOther
	}
}

func (a *Application) toggleWorkbenchStartup() bool {
	current := a.readWorkbenchStartup()
	if current != workbenchStartupOff && current != workbenchStartupOn {
		return false
	}
	desired, want := "", workbenchStartupOff
	if current == workbenchStartupOff {
		next, err := a.loginStartup.command()
		if err != nil {
			return false
		}
		desired, want = next, workbenchStartupOn
	}
	if err := a.loginStartup.platform().Write(desired); err != nil {
		return false
	}
	return a.readWorkbenchStartup() == want
}

func (a *Application) refreshWorkbenchControls(now time.Time) {
	w := &a.workbench
	if !w.controlsAt.IsZero() && now.Sub(w.controlsAt) < workbenchSampleInterval {
		return
	}
	w.controlsAt = now
	w.startup = a.readWorkbenchStartup()
	w.animOn, w.animKnown = w.platform().animation()
}

func (a *Application) toggleWorkbenchAnimation() bool {
	w := &a.workbench
	platform := w.platform()
	before, available := platform.animation()
	if !available || !platform.setAnimation(!before) {
		return false
	}
	after, known := platform.animation()
	w.animOn, w.animKnown = after, known
	return known && after != before
}

func (a *Application) toggleWorkbenchPower(now time.Time) bool {
	w := &a.workbench
	if w.wakeHandle != 0 {
		return w.cancelWake()
	}
	handle := w.platform().requestWake()
	if handle == 0 {
		return false
	}
	w.wakeHandle = handle
	w.wakeDeadline = now.Add(workbenchWakeDuration)
	return true
}
