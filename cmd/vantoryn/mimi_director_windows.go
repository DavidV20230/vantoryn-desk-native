//go:build windows

package main

import "time"

var mimiDragSystemMetric = user32.NewProc("GetSystemMetrics")
var mimiDragDPIMetric = user32.NewProc("GetSystemMetricsForDpi")

// Windows DragDetect uses a rectangle. Sample its radius once at pointer-down.
func mimiDragRadius(h uintptr) POINT {
	var dpi uintptr
	if menuWindowDPI.Find() == nil {
		dpi, _, _ = menuWindowDPI.Call(h)
	}
	metric := func(which uintptr) int32 {
		if dpi > 0 && mimiDragDPIMetric.Find() == nil {
			if n, _, _ := mimiDragDPIMetric.Call(which, dpi); n > 0 && n < 1000 {
				return int32(max(1, (n+1)/2))
			}
		}
		if n, _, _ := mimiDragSystemMetric.Call(which); n > 0 && n < 1000 {
			return int32(max(1, (n+1)/2))
		}
		return 4
	}
	return POINT{metric(68), metric(69)} // SM_CXDRAG, SM_CYDRAG
}

func mimiDragCrossed(origin, pt, radius POINT) bool {
	dx, dy := int64(pt.X)-int64(origin.X), int64(pt.Y)-int64(origin.Y)
	x, y := int64(max(1, radius.X)), int64(max(1, radius.Y))
	return dx < -x || dx > x || dy < -y || dy > y
}

// Use the mouse-up message's recorded desktop point, not wherever the
// pointer happened to move after release or relative to a shifted sprite.
func (a *Application) finishMimiPressMessage(msg MSG) bool {
	p := &a.mimiPet
	if msg.Message != WM_LBUTTONUP || msg.Hwnd == 0 || msg.Hwnd != p.h || !p.pressed {
		return false
	}
	local := POINT{msg.Pt.X - p.pos.X, msg.Pt.Y - p.pos.Y}
	a.finishMimiPress(time.Now(), msg.Pt, local, msg.WParam)
	return true
}

func (a *Application) finishMimiPress(now time.Time, screen, local POINT, modifiers uintptr) {
	p := &a.mimiPet
	if !p.pressed {
		return
	}
	crossed := mimiDragCrossed(p.down, screen, p.dragRadius)
	moved := p.dragging || (crossed && !p.locked)
	p.pressed, p.dragging, p.doubleClick = false, false, false
	if held, _, _ := mimiGetCapture.Call(); held == p.h {
		pReleaseCapture.Call()
	}
	p.lastInput = now
	p.resetStrokes()
	switch {
	case moved:
		if !p.heldSince.IsZero() {
			p.dropSince = now
		}
		p.heldSince = time.Time{}
		p.dragTo(screen)
		p.move(p.clampPoint(p.pos))
		p.reactAt(petIdle, now)
		if petDlg.passive && petDlg.expires.Before(now.Add(4*time.Second)) {
			petDlg.expires = now.Add(4 * time.Second)
		}
		a.mimiSavePosition()
	case crossed:
		p.heldSince = time.Time{}
		// A locked pet does not move, but a drag is still not a chat request.
	default:
		ms, _, _ := mimiDoubleClickTime.Call()
		p.clickAt = now.Add(time.Duration(ms) * time.Millisecond)
	}
	p.paint(now)
}

func (p *mimiDesktopPet) mayDoze(now time.Time, threshold time.Duration, quietForInteraction bool) bool {
	return !quietForInteraction && !p.pressed && !p.dragging && !p.presence.menu && !p.presence.obscured &&
		p.mode == petIdle && p.clickAt.IsZero() && p.motionChoice == "" && p.walk.started.IsZero() &&
		p.walk.pause.IsZero() && p.idle.started.IsZero() && now.Sub(p.lastInput) > threshold
}

func (p *mimiDesktopPet) mayPetStroke(now time.Time) bool {
	return !p.reduce && !p.presence.obscured && !p.presence.menu && !p.pressed && p.mode == petIdle &&
		p.spriteStarted.IsZero() && p.motionChoice == "" && p.clickAt.IsZero() && !now.Before(p.strokeCooldown) &&
		p.walk.started.IsZero() && p.walk.pause.IsZero() && (petDlg.h == 0 || petDlg.passive)
}
func (p *mimiDesktopPet) resetStrokes() {
	p.strokes, p.strokeDirection, p.strokeX = 0, 0, 0
	p.lastStroke = time.Time{}
}
func (p *mimiDesktopPet) strokesStep(now time.Time, x int) bool {
	if p.lastStroke.IsZero() || now.Sub(p.lastStroke) > 500*time.Millisecond {
		p.resetStrokes()
		p.strokeX, p.lastStroke = x, now
		return false
	}
	step := x - p.strokeX
	if absMimi(step) < 12 {
		return false
	}
	direction := 1
	if step < 0 {
		direction = -1
	}
	if direction != p.strokeDirection {
		p.strokeDirection = direction
		p.strokes++
	}
	p.strokeX, p.lastStroke = x, now
	if p.strokes < 3 {
		return false
	}
	p.resetStrokes()
	p.strokeCooldown = now.Add(4 * time.Second)
	return true
}
