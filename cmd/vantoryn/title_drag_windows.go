//go:build windows

package main

import (
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

const (
	dragPollMs              = 4
	dragWaitInput           = 0x04ff // QS_ALLINPUT
	dragWaitInputAvailable  = 4      // MWMO_INPUTAVAILABLE
	dragTimerHighResolution = 2
	dragTimerAccess         = 0x100002 // SYNCHRONIZE | TIMER_MODIFY_STATE
	wmTitleLeftDown         = 0x00a1   // WM_NCLBUTTONDOWN
	wmCaptureChanged        = 0x0215
	wmTitlePosChanged       = 0x0047                                                                               // WM_WINDOWPOSCHANGED
	titleMoveFlags          = SWP_NOSIZE | SWP_NOZORDER | SWP_NOACTIVATE | SWP_NOREDRAW | 0x0200 | 0x0400 | 0x2000 // additionally NOOWNERZORDER, NOSENDCHANGING, DEFERERASE
)

var titleGetCapture = user32.NewProc("GetCapture")

// Anchor once in desktop coordinates. Native caption moves can enter Explorer's
// snap loop and move the window again on release. Our borderless tools only
// need the original pointer offset and the newest physical mouse position.
type titleDragState struct {
	carry       *pickerCarry
	hwnd        uintptr
	dx, dy      int32
	start       RECT
	left, top   int32
	stale       map[uintptr]struct{}
	placing     bool
	requestedUp bool // Pointer intent before the Workbench's top-edge clamp.
	cursor      func() (POINT, bool)
	button      uintptr
	held        func(uintptr) bool
	timer       uintptr
}

func titleDesktopCursor() (POINT, bool) {
	var p POINT
	ok, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p, ok != 0
}

func (a *Application) beginTitleDrag(hwnd uintptr, x, y int32) bool {
	if a.sizingWindow != 0 || hwnd == 0 {
		return false
	}
	r := getRect(hwnd)
	if r.Right <= r.Left || r.Bottom <= r.Top {
		return false
	}
	pSetCapture.Call(hwnd)
	if h, _, _ := titleGetCapture.Call(); h != hwnd {
		return false
	}
	a.titleDrag = titleDragState{hwnd: hwnd, dx: x - r.Left, dy: y - r.Top, start: r, left: r.Left, top: r.Top}
	// Shared paint/telemetry paths already suspend animation and geometry
	// commits while this window is moving. Keep its rounding intact, though.
	a.sizingWindow = hwnd
	if hwnd == a.hwnd {
		a.titleDrag.cursor = titleDesktopCursor
		a.titleDrag.button = 1
		a.titleDrag.held = titlePhysicalButtonHeld

		if physical, _, _ := titleSystemMetric.Call(23); physical != 0 {
			a.titleDrag.button = 2
		}
		a.mimiClock.set(mimiSuspendedFrame)
	}
	if m := a.comic[hwnd]; m != nil {
		m.cancel()
		m.studio.stop(hwnd)
	}
	if hwnd == a.hwnd {
		if !a.startPickerCarry(&a.titleDrag) && a.titleDrag.hwnd == hwnd {
			a.titleDrag.timer, _, _ = titleTimerCreate.Call(0, 0, dragTimerHighResolution, dragTimerAccess)
		}
	}
	return true
}

func (a *Application) moveTitleDrag(hwnd uintptr, pt POINT) {
	d := &a.titleDrag
	if d.hwnd != hwnd || hwnd == 0 || d.placing {
		return
	}
	x, y := pt.X-d.dx, pt.Y-d.dy
	if a.windows[hwnd] == "workbench" {
		// Capture the direction even when the clamped native rectangle
		// cannot move any farther upward. Reset if the user pulls away.
		d.requestedUp = y < d.start.Top
		y = max(y, workbenchTitleTop(hwnd, pt))
	}
	if x == d.left && y == d.top {
		return
	}
	// Move the existing composition surface, not its 47 Win32 child
	// controls and their paint/layout cascades at every pointer update.
	flags := uintptr(titleMoveFlags)
	// The picker is a redirected, opaque DWM window now. Keep NOREDRAW
	// throughout the gesture: ordinary moves must not invalidate the
	// entire panel, all of its controls, and the exposed desktop on every
	// mouse sample. EndTitleDrag queues exactly one catch-up paint.
	d.placing = true
	ok, _, _ := pSetWindowPos.Call(hwnd, 0, signed(int(x)), signed(int(y)), 0, 0, flags)
	d.placing = false
	if ok != 0 && d.hwnd == hwnd {
		d.left, d.top = x, y
	}
}

func (a *Application) movePickerFromMouseMessage(hwnd, lp uintptr) {
	d := &a.titleDrag
	if d.hwnd != hwnd || hwnd == 0 {
		return
	}
	// The selector moves under its own captured pointer. A queued client
	// point can describe an older origin (and moves can generate more moves).
	// Sample the latest screen point instead of replaying older movement.
	if d.cursor != nil {
		a.refreshHeldPickerPoint()
		return
	}
	// Fallback for an unavailable input desktop or isolated synthetic tests.
	pt := POINT{X: int32(int16(lp)), Y: int32(int16(lp >> 16))}
	if ok, _, _ := pStudioClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt))); ok != 0 {
		a.moveTitleDrag(hwnd, pt)
	}
}

// The queue records the exact release point in desktop coordinates. Unlike
// a live cursor sample it doesn't drift if the user moves again after letting
// go; unlike button-up lParam it doesn't need the window's current origin.
func (a *Application) finishPickerTitleDragMessage(msg MSG) bool {
	if msg.Message != WM_LBUTTONUP || msg.Hwnd == 0 || msg.Hwnd != a.hwnd || msg.Hwnd != a.titleDrag.hwnd {
		return false
	}
	a.moveTitleDrag(msg.Hwnd, msg.Pt)
	a.endTitleDrag(msg.Hwnd, "_picker", true, true)
	return true
}

func (a *Application) endTitleDrag(hwnd uintptr, id string, release, dropped bool) {
	d := a.titleDrag
	if d.hwnd != hwnd || hwnd == 0 {
		return
	}
	a.titleDrag = titleDragState{}
	if d.timer != 0 {
		titleTimerClose.Call(d.timer)
	}
	a.sizingWindow = 0
	if d.carry != nil {
		setPickerCloak(hwnd, false)
		d.carry.cancel()
	}
	if release {
		if h, _, _ := titleGetCapture.Call(); h == hwnd {
			pReleaseCapture.Call()
		}
	}
	final := getRect(hwnd)
	if hwnd == a.hwnd {
		// Resume guide and full rendering only after the real picker is settled.
		if guide != nil && guide.a == a {
			guide.queueSpotlight()
		}
	}
	if id != "" && id != "_picker" {
		if final.Left != d.start.Left || final.Top != d.start.Top {
			// Clear the old edge as the window moves. A deliberate edge
			// drop below can dock it again at the destination.
			_, wasDocked := a.edge[id]
			delete(a.edge, id)
			if wasDocked || id == "gaming" {
				a.store.Mutate(func(c *state.Config) {
					v := c.Widgets[id]
					if wasDocked {
						v.EdgeDock = ""
					}
					if id == "gaming" {
						v.GamePositionManual = true
					}
					c.Widgets[id] = v
				})
				a.dirty = true
			}
		}
		if dropped {
			a.dockOnTitleDropWithIntent(id, hwnd, d.start, d.requestedUp)
		}
		a.updateWidgetGeometry(id, hwnd)
		if state.IsWebID(id) {
			a.notifyWebMoved(id)
		}
	}
	for h := range d.stale {
		if h != hwnd {
			invalidate(h)
		}
	}
	if hwnd == a.hwnd {
		a.mimiClock.set(mimiAnimationFrame)
	}
	invalidate(hwnd)
}

// During a selector title drag, cache already-painted sibling widgets too:
// a chart/theme repaint must not block the captured pointer on the same UI
// thread. Keep data acquisition and real notifications independent of paint.
func (a *Application) titleDragReusesFrame(hwnd uintptr) bool {
	d := &a.titleDrag
	if d.hwnd == 0 {
		return false
	}
	if hwnd == d.hwnd {
		return true
	}
	if d.hwnd != a.hwnd {
		return false
	}
	if d.stale == nil {
		d.stale = make(map[uintptr]struct{}, len(a.handles))
	}
	d.stale[hwnd] = struct{}{}
	return true
}

var (
	titleTimerCreate  = kernel32.NewProc("CreateWaitableTimerExW")
	titleTimerSet     = kernel32.NewProc("SetWaitableTimer")
	titleTimerClose   = kernel32.NewProc("CloseHandle")
	titlePeek         = user32.NewProc("PeekMessageW")
	titleWait         = user32.NewProc("MsgWaitForMultipleObjectsEx")
	titleButtonState  = user32.NewProc("GetAsyncKeyState")
	titleSystemMetric = user32.NewProc("GetSystemMetrics")
)

// Catch up to the live cursor while holding the caption, even when Windows
// coalesces the move notification. Keep the ordinary message order otherwise.
func (a *Application) nextPickerMessage(msg *MSG) uintptr {
	for a.hwnd != 0 && a.titleDrag.hwnd == a.hwnd && a.titleDrag.carry == nil {
		if got, _, _ := titlePeek.Call(uintptr(unsafe.Pointer(msg)), 0, 0, 0, 1); got != 0 {
			if msg.Message == 0x0012 {
				return 0
			}
			if msg.Hwnd != a.hwnd || msg.Message != WM_LBUTTONUP {
				a.refreshHeldPickerPoint()
			}
			return 1
		}
		a.refreshHeldPickerPoint()
		// QS_ALLINPUT, MWMO_INPUTAVAILABLE. Wait only while idle; no busy spin.
		waitForCapturedPointer(a.titleDrag.timer)
	}
	status, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(msg)), 0, 0, 0)
	return status
}

func (a *Application) refreshHeldPickerPoint() {
	d := &a.titleDrag
	if d.hwnd == 0 || d.hwnd != a.hwnd || d.cursor == nil || d.carry != nil {
		return
	}
	// Never follow the pointer past release; WM_LBUTTONUP carries its position.
	if d.held == nil || !d.held(d.button) {
		return
	}
	if pt, ok := d.cursor(); ok {
		a.moveTitleDrag(d.hwnd, pt)
	}
}

func waitForCapturedPointer(timer uintptr) {
	if timer != 0 {
		due := int64(-dragPollMs * 10000) // Relative 4ms in 100ns units.
		if ok, _, _ := titleTimerSet.Call(timer, uintptr(unsafe.Pointer(&due)), 0, 0, 0, 0); ok != 0 {
			titleWait.Call(1, uintptr(unsafe.Pointer(&timer)), 2*dragPollMs, dragWaitInput, dragWaitInputAvailable)
			return
		}
	}
	titleWait.Call(0, 0, dragPollMs, dragWaitInput, dragWaitInputAvailable)
}

func titlePhysicalButtonHeld(key uintptr) bool {
	value, _, _ := titleButtonState.Call(key)
	return value&0x8000 != 0
}

func (a *Application) discardDestroyedTitleDrag(hwnd uintptr) {
	d := a.titleDrag
	if d.hwnd != hwnd {
		return
	}
	a.titleDrag = titleDragState{}
	a.sizingWindow = 0
	if d.carry != nil {
		d.carry.cancel()
	}
	if d.timer != 0 {
		titleTimerClose.Call(d.timer)
	}
}
