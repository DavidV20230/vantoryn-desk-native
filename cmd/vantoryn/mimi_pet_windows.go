//go:build windows

package main

import (
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"syscall"
	"time"
	"unsafe"
)

const mimiPetClass = "VantorynDeskMimiDesktopPet"

var mimiPetCallback uintptr
var updateMimiLayer = user32.NewProc("UpdateLayeredWindow")
var monitorFromMimiPoint = user32.NewProc("MonitorFromPoint")
var mimiDoubleClickTime = user32.NewProc("GetDoubleClickTime")
var mimiGetCapture = user32.NewProc("GetCapture")

var mimiPetPreviewFrame func([]byte)

type mimiDesktopPet struct {
	transition      butlerMotion
	transitionPose  petPose
	attention       mimiAttention
	shownMotion     butlerMotion
	changingAt      time.Time
	h, dc, bmp, old uintptr
	clock           *mimiFrameClock
	presentedPos    POINT
	pixels          []byte

	pos, origin, down                               POINT
	dragRadius                                      POINT
	start, changed, lastInput, motionAt, lastStroke time.Time
	playBeat, strokeDirection                       int
	doubleClick, locked, walkOff                    bool
	clickAt, strokeCooldown                         time.Time
	mimiTalkAt                                      time.Time
	mimiTalkSeq                                     int
	mimiWelcome, chatQuiet                          bool
	lastChatTool                                    string
	widgetHandoff                                   bool
	clickMode                                       int
	strokeX, strokes                                int
	mode                                            int
	pressed, dragging, showing, reduce, ready       bool
	walk                                            mimiPetWalk
	presence                                        mimiPresenceState
	idle                                            mimiPetIdleCycle
	last                                            petPose
	spriteGirl, spriteTargetGirl                    bool
	spriteStarted                                   time.Time
	spriteLast                                      int
	approvedWalkPending                             int
	approvedIdle                                    mimiApprovedIdleClock
	butlerIdle, catBlink                            mimiButlerIdleClock
	approvedCursor                                  mimiMotionCursor
	scale, presentedExtent                          int
	pickupPresented, breathPresented                int
	heldSince, dropSince, breathSince               time.Time
	scaledSurface                                   mimiDesktopSurface
	motionCursor                                    mimiMotionCursor
	motionPresented                                 *mimiMotionClip
	motionPresentedTick                             int
	blinkPresented                                  int
	motionAtStart                                   time.Time
	motionChoice, motionPending                     string
	blackAction                                     string
	c193Meter                                       mimiFrameMeter
	c186Start                                       time.Time
	c186Action, c186Presented                       int
	blackActionStart                                time.Time
	blackPresented                                  string
	blackPresentedTick                              int
}

func (a *Application) initMimiPet() bool {
	p := &a.mimiPet
	if p.h != 0 {
		return true
	}
	if mimiPetCallback == 0 {
		cb := syscall.NewCallback(mimiPetProc)
		if err := winClass(mimiPetClass, cb); err != nil {
			return false
		}
		mimiPetCallback = cb
	}
	if len(mimiFourPawNeutral()) == 0 {
		return false
	}
	area := workArea(a.hwnd)
	c := a.store.Snapshot()
	p.scale = mimiPetSizePercent(c.MimiPetScale)
	size := int32(p.extent())
	p.pos = POINT{area.Right - size - 20, area.Bottom - size - 12}
	p.locked, p.walkOff = c.MimiPetLocked, c.MimiPetWalkOff
	if c.MimiPetPositioned {
		p.pos = p.clampPoint(POINT{int32(c.MimiPetX), int32(c.MimiPetY)})
	}
	p.h = makeWindow(mimiPetClass, uiPick("咪咪 · 桌面貓", "咪咪 · 桌面猫", "Mimi · Desktop cat", "ミミ・デスクの猫"), int(p.pos.X), int(p.pos.Y), int(size), int(size), WS_EX_TOPMOST|WS_EX_LAYERED|WS_EX_TOOLWINDOW|0x08000000, WS_POPUP, a.hwnd)
	if p.h == 0 {
		return false
	}
	p.dc, _, _ = pCreateCompatibleDC.Call(0)
	bmi := bitmapInfo{Size: 40, Width: petSize, Height: -petSize, Planes: 1, BitCount: 32}
	var bits unsafe.Pointer
	if p.dc != 0 {
		p.bmp, _, _ = pWallpaperDIB.Call(p.dc, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	}
	if p.bmp == 0 || bits == nil {
		pDestroyWindow.Call(p.h)
		return false
	}
	p.old, _, _ = pSelectObject.Call(p.dc, p.bmp)
	p.pixels = unsafe.Slice((*byte)(bits), petSize*petSize*4)
	warmMimiIdleArt()
	return true
}

// Desktop visibility is an in-memory, explicit opt-in. Saved configuration
// supplies coordinates and preferences only once this control is activated.
func (a *Application) toggleMimiPet() {
	if a.exiting || a.hwnd == 0 {
		return
	}
	p := &a.mimiPet
	if p.showing {
		a.hideMimiPet()
		return
	}
	if !a.initMimiPet() {
		message(a.hwnd, "咪咪", "桌面小貓沒有成功開啟。")
		return
	}
	warmMimiMotion()
	warmMimiApproved()
	warmMimiPickup()
	p.heldSince, p.dropSince, p.breathSince = time.Time{}, time.Time{}, time.Time{}
	p.showing = true
	p.presence = mimiPresenceState{profile: mimiProfile(a.store.Snapshot().MimiPetProfile)}
	p.approvedIdle = mimiApprovedIdleClock{}
	p.butlerIdle.restart()
	p.catBlink.restart()
	p.start = time.Now()
	p.mimiWelcome, p.mimiTalkAt = false, p.start.Add(mimiPromptCooldown)
	p.walk.home = p.pos
	p.reduce = !comicMotionAllowed()
	p.motionAt = p.start
	p.react(petIdle)
	p.walk.after = p.start.Add(mimiWalkInterval(p.presence.profile, 0))
	p.idle.next = p.start.Add(1500 * time.Millisecond)
	if !p.paint(time.Now()) {
		p.showing = false
		pDestroyWindow.Call(p.h)
		message(a.hwnd, "咪咪", "Windows 沒能顯示桌面小貓。")
		return
	}
	pShowWindow.Call(p.h, 4) // SW_SHOWNOACTIVATE
	p.clock = newMimiFrameClock(p.h, mimiAnimationFrame)
	go warmMimiC186() // Decode before the first manual action, off the UI thread.
	invalidate(a.hwnd)
}

// Mark only a handoff with real tools. Simply summoning Mimi from the
// selector doesn't transform a pet-only session into a widget session.
func (a *Application) mimiMarkWidgetHandoff() {
	a.mimiPet.widgetHandoff = len(a.handles) > 0
}

func shouldExitMimiHandoff(exiting, handoff, pickerVisible bool, widgets int) bool {
	return !exiting && handoff && !pickerVisible && widgets == 0
}

func (a *Application) mimiShouldExitWithLastWidget() bool {
	if a.hwnd == 0 || a.exiting || !a.mimiPet.widgetHandoff || len(a.handles) != 0 {
		return false
	}
	v, _, _ := isWindowVisible.Call(a.hwnd)
	return shouldExitMimiHandoff(a.exiting, a.mimiPet.widgetHandoff, v != 0, len(a.handles))
}

func (a *Application) hideMimiPet() {
	a.mimiPet.c186Start = time.Time{}
	p := &a.mimiPet
	if !p.showing {
		return
	}
	p.stopWalk(time.Now())
	p.clearFullMotion()
	p.blackAction = ""
	p.approvedWalkPending = 0
	p.approvedIdle = mimiApprovedIdleClock{}
	p.butlerIdle.restart()
	p.catBlink.restart()
	p.motionPresented = nil
	if !p.spriteStarted.IsZero() {
		p.spriteGirl = p.spriteTargetGirl
		p.spriteStarted = time.Time{}
	}
	closePetDialogue()
	p.showing = false
	p.clickAt = time.Time{}
	p.mimiTalkAt = time.Time{}
	if p.pressed {
		p.pressed, p.dragging = false, false
		pReleaseCapture.Call()
	}
	pDestroyWindow.Call(p.h) // Release the real layered popup, not merely its visibility.
	if v, _, _ := isWindowVisible.Call(a.hwnd); v == 0 && len(a.handles) == 0 && !a.exiting {
		// When Mimi is the last UI, dismissing her must quit rather than leave
		// a hidden message loop. Bring the selector back only if saving failed.
		a.exitAllWidgetsAndApp()
		if !a.exiting {
			a.showPickerFront()
		}
		return
	}
	invalidate(a.hwnd)
}
func (p *mimiDesktopPet) react(mode int) {
	p.reactAt(mode, time.Now())
}

func (p *mimiDesktopPet) reactAt(mode int, now time.Time) {
	mode = mimiPublicDesktopAction(mode)
	p.approvedIdle.active = false
	p.blackAction = ""
	if mode == petCarry || mode == petNap || mode == petWake {
		p.clearFullMotion()
	}
	if p.ready {
		p.transition, p.transitionPose, p.changingAt = p.shownMotion, p.last, now
	}
	p.stopWalk(now)
	p.deferIdle(now)
	p.mode, p.changed, p.lastInput = mode, now, now
}
func (p *mimiDesktopPet) canFollowMimiPointer(z petPose, quiet, chatting bool) bool {
	return !p.reduce && !quiet && !chatting && !p.pressed && p.mode == petIdle && z.form == petIdle && p.idle.started.IsZero()
}
func (p *mimiDesktopPet) paint(now time.Time) bool {
	if !p.showing || p.h == 0 || len(p.pixels) == 0 {
		return false
	}
	if p.pressed && !p.dragging && p.ready {
		return true
	}
	if now.Sub(p.motionAt) > 2*time.Second {
		p.reduce = !comicMotionAllowed()
		p.motionAt = now
	}
	if p.mode != petIdle && p.mode != petCarry {
		p.mode = petIdle
	}
	if p.mode == petCarry && !p.pressed && !p.dragging {
		p.mode = petIdle
	}
	mode, transforming := p.fullBodyFrame(now)
	p.idle.started = time.Time{} // never invoke the retired random routine.
	p.clearFullMotion()
	if !isMimiApprovedAction(p.blackAction) {
		p.blackAction = ""
	}
	var cursor POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	center := p.petCenter()
	dx, dy := int(cursor.X-center.X), int(cursor.Y-center.Y)
	busy := app != nil && app.focusRunning && !app.focusBreak
	chatting := petDlg.h != 0 && !petDlg.passive
	quiet := p.presence.profile == mimiCalm
	r := p.petPixel(125)
	pointerNear := dx*dx+dy*dy < r*r
	near := pointerNear || chatting || busy || quiet || p.presence.menu || guide != nil
	pickup := mimiPickupPose(now, p.heldSince, p.dropSince, p.dragging, p.reduce || transforming)
	if transforming || p.spriteGirl || busy || p.pressed || pickup >= 0 || (quiet && !p.walk.manual) {
		if !p.walk.started.IsZero() || !p.walk.pause.IsZero() {
			p.stopWalk(now)
		}
	} else if mimiApprovedWalkReady() {
		if v := p.approvedWalkPending; v != 0 {
			p.approvedWalkPending = 0
			if v == 2 {
				p.beginWalk(now, true)
			} else {
				p.beginBlackWalk(now, v)
			}
		}
		p.walkTick(now, near)
	}
	occupied := busy || petDlg.h != 0 || guide != nil
	p.tickApprovedIdle(now, pointerNear, occupied || transforming || pickup >= 0)
	id, at, tick := p.blackFrame(now, transforming)
	restBlocked := transforming || occupied || p.pressed || p.dragging ||
		p.reduce || p.presence.obscured || p.presence.menu || pickup >= 0
	celC186 := p.c186Frame(now, restBlocked || quiet || (!p.c186Start.IsZero() && !comicMotionAllowed()))
	idle := &p.catBlink
	if p.spriteGirl {
		idle = &p.butlerIdle
	}
	if !transforming && !p.spriteGirl {
		mode = -1 // Keep the four-paw baseline and existing approved motions.
	}
	lid := 0
	if restBlocked || celC186 >= 0 {
		idle.restart()
	} else if id != "" {
		idle.deferFrame(now, p.presence.profile)
	} else {
		lid = idle.sample(now, p.presence.profile, false)
	}
	breath := p.breathSample(now, restBlocked || id != "" || celC186 >= 0)
	if mimiIdleData == nil {
		// A malformed asset must not hide either form or stall the window.
		breath, lid = -1, 0
	}
	prevC186 := p.c186Presented
	if p.ready && p.pos == p.presentedPos && p.spriteLast == mode && p.pickupPresented == pickup && p.breathPresented == breath && p.presentedExtent == p.extent() &&
		p.blackPresented == id && p.blackPresentedTick == tick && p.blinkPresented == lid && p.c186Presented == celC186 {
		p.c193Meter.record(now, celC186, false)
		return true
	}
	if !mimiPaintPickup(p.pixels, p.spriteGirl, pickup) && !p.paintBlackFrame(id, at) && !paintMimiC186(p.pixels, celC186) &&
		!mimiPaintIdle(p.pixels, mimiIdleForm(p.spriteGirl), breath, lid) {
		if mode < 0 || !paintFullBodyMimi(p.pixels, mode) {
			if !paintFourPawCatStage(p.pixels) {
				return false
			}
		}
	}
	dc, extent := p.desktopPaintSurface()
	if dc == 0 {
		return false
	}
	pt := POINT{}
	sz := POINT{int32(extent), int32(extent)}
	blend := [4]byte{0, 0, 255, 1}
	ok, _, _ := updateMimiLayer.Call(p.h, 0, uintptr(unsafe.Pointer(&p.pos)), uintptr(unsafe.Pointer(&sz)), dc, uintptr(unsafe.Pointer(&pt)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	p.ready = ok != 0
	if p.ready {
		p.c193Meter.record(now, celC186, prevC186 != celC186)
		p.c186Presented = celC186
		p.blackPresented, p.blackPresentedTick = id, tick
		p.motionPresented, p.blinkPresented = nil, lid
		p.spriteLast, p.pickupPresented, p.breathPresented, p.presentedExtent = mode, pickup, breath, extent
		if p.presentedPos != p.pos {
			p.presentedPos = p.pos
			followPetDialogue(p)
		}
		if mimiPetPreviewFrame != nil {
			mimiPetPreviewFrame(p.pixels)
		}
	}
	return p.ready
}

func mimiClampPet(pos POINT) POINT { return mimiClampPetSize(pos, petSize) }

func mimiClampPetSize(pos POINT, extent int) POINT {
	size := int32(extent)
	mid := POINT{pos.X + size/2, pos.Y + size/2}
	packed := uintptr(uint64(uint32(mid.X)) | uint64(uint32(mid.Y))<<32)
	h, _, _ := monitorFromMimiPoint.Call(packed, 2)
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if h == 0 {
		return pos
	}
	if ok, _, _ := pGetMonitorInfo.Call(h, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return pos
	}
	r := info.Work
	pos.X = int32(clamp(int(pos.X), int(r.Left)-15, max(int(r.Left)-15, int(r.Right)-extent+16)))
	pos.Y = int32(clamp(int(pos.Y), int(r.Top)-6, max(int(r.Top)-6, int(r.Bottom)-extent+14)))
	return pos
}
func (p *mimiDesktopPet) move(target POINT) {
	if target != p.pos {
		if ok, _, _ := pSetWindowPos.Call(p.h, 0, signed(int(target.X)), signed(int(target.Y)), 0, 0, SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE); ok == 0 {
			return
		}
		p.pos, p.presentedPos = target, target
		followPetDialogue(p)
	}
}

// Use the current screen pointer instead of reinterpreting a queued
// client-relative sample against the pet window's already-moved position.
func mimiCurrentPointer(fallback POINT) POINT {
	var screen POINT
	if ok, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&screen))); ok != 0 {
		return screen
	}
	return fallback
}

func (p *mimiDesktopPet) dragTo(screen POINT) {
	p.move(p.heldTopLeft(screen))
}

func (a *Application) mimiCancelDrag(now time.Time) {
	p := &a.mimiPet
	moved := p.dragging
	p.pressed, p.dragging, p.doubleClick = false, false, false
	p.heldSince, p.dropSince = time.Time{}, time.Time{}
	p.clickAt = time.Time{}
	if moved {
		p.move(p.clampPoint(p.pos))
		p.reactAt(petIdle, now)
		a.mimiSavePosition()
	} else {
		p.lastInput = now
	}
}

func (a *Application) mimiSavePosition() {
	p := &a.mimiPet
	p.walk.home = p.pos
	_ = a.store.Update(func(c *state.Config) {
		c.MimiPetPositioned, c.MimiPetX, c.MimiPetY = true, int(p.pos.X), int(p.pos.Y)
	})
}

func mimiClickAction(pt POINT, w uintptr) int {
	if w&8 != 0 {
		return petWatch
	}
	book := pt.X >= 125 && pt.Y >= 146
	if w&4 != 0 {
		if book {
			return petChecklist
		}
		return petMonocle
	}
	if book {
		return petNotebook
	}
	if pt.Y >= 146 {
		return petTidy
	}
	return petPerk
}

func (a *Application) mimiOpenEditor(id string) {
	if !a.mimiOpenTool(id) {
		return
	}
	h := a.handles[id]
	editor := func() uintptr {
		switch id {
		case "todo":
			return a.todoEdit
		case "note":
			return a.noteEdit
		case "clock":
			return a.clockAlarmEdit
		}
		return 0
	}
	isVisible := func(e uintptr) bool {
		if e == 0 {
			return false
		}
		v, _, _ := isWindowVisible.Call(e)
		return v != 0
	}
	if !isVisible(editor()) {
		a.setPanelSize(h, id, state.WidgetDetailSize[id])
	}
	if e := editor(); isVisible(e) {
		pSetFocus.Call(e)
	}
}

func (a *Application) mimiFocusInProgress() bool {
	return a.focusRunning || a.focusPaused
}

// Recall existing windows without changing the saved selector, contents, or layer mode.
var mimiIsIconic = user32.NewProc("IsIconic")

const mimiRecallFirst = 100

func (a *Application) mimiWidgetNeedsRestore(id string) bool {
	h := a.handles[id]
	if h == 0 {
		return false
	}
	_, collapsed := a.dockStatus(id)
	minimized, _, _ := mimiIsIconic.Call(h)
	visible, _, _ := isWindowVisible.Call(h)
	return collapsed || minimized != 0 || visible == 0
}

func (a *Application) mimiRecallWidget(id string, foreground bool) {
	h := a.handles[id]
	if h == 0 {
		return
	}
	if _, collapsed := a.dockStatus(id); collapsed {
		a.expandDock(id)
	}
	if minimized, _, _ := mimiIsIconic.Call(h); minimized != 0 {
		pShowWindow.Call(h, SW_RESTORE)
	} else if visible, _, _ := isWindowVisible.Call(h); visible == 0 {
		pShowWindow.Call(h, 4) // SW_SHOWNOACTIVATE
	}
	if foreground {
		pSetForegroundWindow.Call(h)
	}
	invalidate(h)
}

func (p *mimiDesktopPet) runDialogueAction(a *Application, sel uintptr, pt POINT) {
	if sel >= mimiRecallFirst {
		var open []string
		for _, id := range state.PickerOrder(a.store.Snapshot()) {
			if a.handles[id] != 0 {
				open = append(open, id)
			}
		}
		if n := int(sel - mimiRecallFirst); n < len(open) {
			a.mimiRecallWidget(open[n], true)
		}
		return
	}
	switch sel {
	case 27:
		for id := range a.handles {
			if a.mimiWidgetNeedsRestore(id) {
				a.mimiRecallWidget(id, false)
			}
		}
	case 1:
		a.mimiOpenEditor("todo")
	case 2:
		a.mimiOpenEditor("note")
	case 3:
		if a.mimiFocusInProgress() {
			a.mimiOpenTool("focus")
		} else {
			a.runMimiAction("專注 25 分鐘")
		}
	case 15:
		if a.mimiFocusInProgress() {
			a.toggleFocusTimer()
			if h := a.handles["focus"]; h != 0 {
				invalidate(h)
			}
		}
	case 16:
		a.mimiOpenTool("calendar")
	case 17:
		a.mimiOpenEditor("clock")
	case 18:
		locked := !p.locked
		if a.store.Update(func(c *state.Config) { c.MimiPetLocked = locked }) == nil {
			p.locked = locked
			p.stopWalk(time.Now())
			p.clearFullMotion()
			p.motionPresented = nil
		}
	case 19:
		p.stopWalk(time.Now())
		p.clearFullMotion()
		p.motionPresented = nil
		area := workArea(p.h)
		size := int32(p.extent())
		p.move(p.clampPoint(POINT{area.Right - size - 20, area.Bottom - size - 12}))
		a.mimiSavePosition()
	case 25:
		off := !p.walkOff
		if a.store.Update(func(c *state.Config) { c.MimiPetWalkOff = off }) == nil {
			p.walkOff = off
			p.stopWalk(time.Now())
			p.clearFullMotion()
			p.motionPresented = nil
			if !off {
				p.walk.after = time.Now().Add(mimiWalkInterval(p.presence.profile, p.walk.turn))
			}
		}
	case 20, 21, 22, 23:
		if !a.mimiFocusInProgress() {
			a.runMimiAction(fmt.Sprintf("專注 %d 分鐘", []int{5, 15, 25, 50}[sel-20]))
		}
	case 5:
		a.showPickerFront()
	case 28:
		a.showStudioMenuAt(p.h, pt)
	case 6:
		a.hideMimiPet()
	}
}
func mimiPetProc(h, msg, w, l uintptr) uintptr {
	if themedPopupMessage(h, msg, l) {
		return 1
	}
	a := app
	if a == nil {
		return callDefault(h, uint32(msg), w, l)
	}
	p := &a.mimiPet
	now := time.Now()
	local := POINT{int32(int16(LOWORD(l))), int32(int16(HIWORD(l)))}
	abs := POINT{p.pos.X + local.X, p.pos.Y + local.Y}
	switch msg {
	case 0x21:
		return 3 // MA_NOACTIVATE
	case WM_PAINT:
		var ps PAINTSTRUCT
		pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case mimiFrameMessage:
		if p.showing && p.clock.consume(w) {
			if p.pressed {
				capture, _, _ := mimiGetCapture.Call()
				if capture != h {
					a.mimiCancelDrag(now)
				}
			}
			if !p.clickAt.IsZero() && !p.pressed && !now.Before(p.clickAt) {
				p.clickAt = time.Time{}
				a.openPetDialogue(p.down)
			}
			if a.tickMimiPresence(now) {
				p.paint(now)
			}
			return 0
		}
	case WM_LBUTTONDOWN, WM_LBUTTONDBLCLK:
		p.c186Start = time.Time{}
		if !p.showing {
			return 0
		}
		p.stopWalk(now)
		p.stopApprovedIdle()
		p.pressed, p.dragging = true, false
		p.heldSince, p.dropSince = time.Time{}, time.Time{}
		p.doubleClick = msg == WM_LBUTTONDBLCLK
		p.clickAt = time.Time{}
		p.down, p.origin = abs, p.pos
		p.dragRadius = mimiDragRadius(h)
		p.lastInput = now
		pSetCapture.Call(h)
		if held, _, _ := mimiGetCapture.Call(); held != h {
			a.mimiCancelDrag(now)
		}
		return 0
	case WM_MOUSEMOVE:
		if !p.showing {
			return 0
		}
		if p.pressed {
			screen := mimiCurrentPointer(abs)
			if !p.locked && (p.dragging || mimiDragCrossed(p.down, screen, p.dragRadius)) {
				first := !p.dragging
				if first {
					p.dragging = true
					p.heldSince = now
					p.reactAt(petCarry, now)
				}
				p.dragTo(screen)
				if first {
					p.paint(now)
				}
			}
		}
		return 0
	case WM_LBUTTONUP:
		if !p.pressed {
			return 0
		}
		a.finishMimiPress(now, abs, local, w)
		return 0
	case 0x215, 0x1f: // WM_CAPTURECHANGED / WM_CANCELMODE.
		if msg == 0x1f {
			p.clickAt = time.Time{}
		}
		if p.pressed {
			a.mimiCancelDrag(now)
			if msg == 0x1f {
				pReleaseCapture.Call()
			}
		}
		return 0
	case 0x7e: // WM_DISPLAYCHANGE
		if p.showing {
			p.stopWalk(now)
			p.move(p.clampPoint(p.pos))
			followPetDialogue(p)
			p.walk.home = p.pos
		}
		return 0
	case 0x208: // No obsolete middle-click nap or wake.
		return 0
	case WM_RBUTTONUP:
		if p.showing && !p.pressed {
			p.clickAt = time.Time{}
			p.stopWalk(now)
			a.openMimiPetMenu(abs)
		}
		return 0
	case WM_CLOSE:
		a.hideMimiPet()
		return 0
	case WM_DESTROY:
		closePetDialogue()
		stopMimiFrameClock(&p.clock)
		p.scaledSurface.release()
		if p.old != 0 {
			pSelectObject.Call(p.dc, p.old)
		}
		if p.bmp != 0 {
			pDeleteObject.Call(p.bmp)
		}
		if p.dc != 0 {
			pDeleteDC.Call(p.dc)
		}
		p.h, p.dc, p.bmp, p.old = 0, 0, 0, 0
		p.pixels = nil
		p.showing, p.ready = false, false
		p.lastChatTool = ""
		return 0
	}
	return callDefault(h, uint32(msg), w, l)
}
