//go:build windows

package main

import (
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	dragDwmSet   = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	dragGDIFlush = gdi32.NewProc("GdiFlush")
)

const pickerCarryStyle uintptr = WS_EX_LAYERED | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | 0x08000000 | 0x20

// Native picker paints and its 40+ child windows stay on the app UI thread.
// During physical dragging a nonactivating compositor surface moves the
// last finished frame on a separate thread, with no per-position painting,
// native child relayout, window hook, animation, or pointer interpolation.
type pickerCarry struct {
	stop     chan struct{}
	stopOnce sync.Once
	ready    chan bool
	start    RECT
	anchor   POINT
	key      uintptr
	frame    studioBuffer
}

func (a *Application) startPickerCarry(d *titleDragState) bool {
	if a.webAddOpen || a.mimiOpen || a.pickerZoomMoving || a.guideOwnsPicker(d.hwnd) || !titlePhysicalButtonHeld(d.button) {
		return false
	}
	m := a.comic[d.hwnd]
	if m == nil || m.studio.base.dc == 0 {
		return false
	}
	w, h := int(d.start.Right-d.start.Left), int(d.start.Bottom-d.start.Top)
	if m.studio.w != w || m.studio.h != h || w*h > 8_500_000 {
		return false
	}
	if dragDwmSet.Find() != nil {
		return false
	}
	c := &pickerCarry{stop: make(chan struct{}), ready: make(chan bool, 1), start: d.start, anchor: POINT{d.dx, d.dy}, key: d.button}
	ref, _, _ := pGetDC.Call(d.hwnd)
	if ref == 0 {
		return false
	}
	open := c.frame.open(ref, w, h)
	pReleaseDC.Call(d.hwnd, ref)
	if !open {
		return false
	}
	studioCopy(c.frame.dc, m.studio.base.dc, pickerRect{0, 0, w, h})
	// Include only the app-owned visible numeric editor in the retained frame.
	// Other selector children provide accessibility and intentionally never draw.
	if f := a.selectorNative.controls[d.hwnd]["percent-0"]; f != nil && f.hwnd != 0 {
		drawCarryEditor(c.frame.dc, f.hwnd, f.spec.rect)
	}
	dragGDIFlush.Call()
	go c.run()
	select {
	case ok := <-c.ready:
		if !ok {
			return false
		}
	case <-time.After(50 * time.Millisecond):
		c.cancel()
		return false
	}

	hwnd := d.hwnd
	d.carry = c
	if !setPickerCloak(hwnd, true) {
		if d.carry == c {
			d.carry = nil
		}
		c.cancel()
		return false
	}
	// A sent native message can cancel capture during composition setup.
	if d.carry != c || d.hwnd != hwnd {
		setPickerCloak(hwnd, false)
		c.cancel()
		return false
	}
	return true
}

var carrySetViewport = gdi32.NewProc("SetViewportOrgEx")

func drawCarryEditor(dc, h uintptr, r pickerRect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	saved, _, _ := pSaveDC.Call(dc)
	if saved == 0 {
		return
	}
	pIntersectClipRect.Call(dc, signed(r.X), signed(r.Y), signed(r.X+r.W), signed(r.Y+r.H))
	carrySetViewport.Call(dc, signed(r.X), signed(r.Y), 0)
	pSendMessage.Call(h, 0x0317, dc, 0x04|0x08) // WM_PRINT, PRF_CLIENT | PRF_ERASEBKGND
	pRestoreDC.Call(dc, saved)
}

func setPickerCloak(hwnd uintptr, cloak bool) bool {
	var flag int32
	if cloak {
		flag = 1
	}
	hr, _, _ := dragDwmSet.Call(hwnd, 13, uintptr(unsafe.Pointer(&flag)), 4) // DWMWA_CLOAK
	return int32(hr) >= 0
}

func (c *pickerCarry) cancel() { c.stopOnce.Do(func() { close(c.stop) }) }

func (c *pickerCarry) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer c.frame.clear()
	w, h := c.start.Right-c.start.Left, c.start.Bottom-c.start.Top
	host := makeWindow("STATIC", "Vantoryn Picker Drag Surface", int(c.start.Left), int(c.start.Top), int(w), int(h), pickerCarryStyle, WS_POPUP, 0)
	if host == 0 {
		c.ready <- false
		return
	}
	defer pDestroyWindow.Call(host)
	// Do not let Windows add window show/hide animation to the handoff.
	var enabled int32 = 1
	dragDwmSet.Call(host, 3, uintptr(unsafe.Pointer(&enabled)), 4) // DWMWA_TRANSITIONS_FORCEDISABLED
	origin, size, src := POINT{c.start.Left, c.start.Top}, POINT{w, h}, POINT{}
	ok, _, _ := updateMimiLayer.Call(host, 0, uintptr(unsafe.Pointer(&origin)), uintptr(unsafe.Pointer(&size)), c.frame.dc, uintptr(unsafe.Pointer(&src)), 0, 0, 4) // ULW_OPAQUE
	if ok == 0 {
		c.ready <- false
		return
	}
	setRounded(host, int(w), int(h))
	select {
	case <-c.stop:
		return
	default:
	}
	if shown, _, _ := pSetWindowPos.Call(host, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE|SWP_SHOWWINDOW); shown == 0 {
		c.ready <- false
		return
	}
	c.ready <- true
	timer, _, _ := titleTimerCreate.Call(0, 0, dragTimerHighResolution, dragTimerAccess)
	if timer != 0 {
		defer titleTimerClose.Call(timer)
	}
	var msg MSG
	for {
		select {
		case <-c.stop:
			return
		default:
		}
		if titlePhysicalButtonHeld(c.key) {
			if pt, ok := titleDesktopCursor(); ok {
				pos := POINT{pt.X - c.anchor.X, pt.Y - c.anchor.Y}
				if pos != origin {
					if moved, _, _ := updateMimiLayer.Call(host, 0, uintptr(unsafe.Pointer(&pos)), 0, 0, 0, 0, 0, 0); moved != 0 {
						origin = pos
					}
				}
			}
		}
		for i := 0; i < 8; i++ {
			if any, _, _ := titlePeek.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1); any == 0 {
				break
			}
			if msg.Message == 0x0012 {
				return
			}
			pDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		}
		waitForCapturedPointer(timer)
	}
}
