//go:build windows

package main

import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"

const (
	vkTab   = 9
	vkEnter = 13
	vkShift = 16
	vkSpace = 32
	vkLeft  = 37
	vkUp    = 38
	vkRight = 39
	vkDown  = 40
)

func (a *Application) pickerKey(hwnd, key uintptr) bool {
	if a.webAddOpen {
		return false
	}
	w, h := getClient(hwnd)
	g := a.pickerUI(w, h)
	targets := g.focusTargets(len(state.PickerOrder(a.store.Snapshot())), a.pickerLeftScroll, a.pickerScroll)
	if len(targets) == 0 {
		return false
	}
	switch key {
	case vkTab:
		step := 1
		if shift, _, _ := pGetKeyState.Call(vkShift); int16(shift) < 0 {
			step = -1
		}
		if !a.pickerKeyboardActive {
			a.pickerKeyboardIndex = 0
			if step < 0 {
				a.pickerKeyboardIndex = len(targets) - 1
			}
		} else {
			a.pickerKeyboardIndex = (a.pickerKeyboardIndex + step + len(targets)) % len(targets)
		}
		a.pickerKeyboardActive = true
		if targets[a.pickerKeyboardIndex].Kind == "launch" && countSelected(a.store.Snapshot()) == 0 {
			a.pickerKeyboardIndex = (a.pickerKeyboardIndex + step + len(targets)) % len(targets)
		}
		a.ensurePickerFocusVisible(g, targets[a.pickerKeyboardIndex])
		a.focusSelectorIndex(hwnd, a.pickerKeyboardIndex)
		invalidate(hwnd)
		return true
	case vkEnter, vkSpace:
		if !a.pickerKeyboardActive || a.pickerKeyboardIndex >= len(targets) {
			return false
		}
		target := targets[a.pickerKeyboardIndex]
		if target.Kind == "opacity" {
			a.changePickerOpacity(10)
		} else {
			x, y := target.Rect.X+target.Rect.W/2, target.Rect.Y+target.Rect.H/2
			a.comicKeyboardClick(hwnd, x, y)
			a.clickPicker(hwnd, x, y, false)
		}
		invalidate(hwnd)
		return true
	case vkLeft, vkDown, vkRight, vkUp:
		if a.pickerKeyboardActive && a.pickerKeyboardIndex < len(targets) && targets[a.pickerKeyboardIndex].Kind == "opacity" {
			delta := 5
			if key == vkLeft || key == vkDown {
				delta = -5
			}
			a.changePickerOpacity(delta)
			return true
		}
	case VK_ESCAPE:
		pPostMessage.Call(hwnd, WM_CLOSE, 0, 0)
		return true
	}
	return false
}

func (a *Application) ensurePickerFocusVisible(g pickerGeometry, t pickerFocusTarget) {
	s := func(n int) int { return pickerS(g, n) }
	switch t.Area {
	case "left":
		if t.Rect.Y < g.LeftContentTop+s(2) {
			a.pickerLeftScroll -= g.LeftContentTop + s(2) - t.Rect.Y
		} else if t.Rect.Y+t.Rect.H > g.LeftContentBottom-s(2) {
			a.pickerLeftScroll += t.Rect.Y + t.Rect.H - (g.LeftContentBottom - s(2))
		}
		a.pickerLeftScroll = g.clampLeftScroll(a.pickerLeftScroll)
	case "grid":
		if t.Rect.Y < g.GridTop+s(2) {
			a.pickerScroll -= g.GridTop + s(2) - t.Rect.Y
		} else if t.Rect.Y+t.Rect.H > g.GridBottom-s(2) {
			a.pickerScroll += t.Rect.Y + t.Rect.H - (g.GridBottom - s(2))
		}
		a.pickerScroll = g.scroll(a.pickerScroll, 0)
	}
}

func (a *Application) changePickerOpacity(delta int) {
	a.update(func(c *state.Config) {
		c.GlobalOpacity = max(0, min(255, c.GlobalOpacity+delta))
	})
}

func (a *Application) paintPickerFocus(p *Canvas, g pickerGeometry, cardCount int) {
	if !a.pickerKeyboardActive {
		return
	}
	targets := g.focusTargets(cardCount, a.pickerLeftScroll, a.pickerScroll)
	if a.pickerKeyboardIndex < 0 || a.pickerKeyboardIndex >= len(targets) {
		return
	}
	target := targets[a.pickerKeyboardIndex]
	r := target.Rect
	// White corners remain visible on both the dark cards and purple buttons.
	p.focusRect(r.X, r.Y, r.W, r.H, max(1, pickerS(g, 2)), ink)
}

func (a *Application) dockKey(hwnd uintptr, key uintptr) bool {
	w, h := getClient(hwnd)
	if compactVisualMode(a.store.Snapshot().Widgets["dock"].Compact, h) {
		return false
	}
	switch key {
	case vkTab:
		step := 1
		if shift, _, _ := pGetKeyState.Call(vkShift); int16(shift) < 0 {
			step = -1
		}
		if !a.dockKeyboardActive {
			a.dockKeyboardIndex = 0
			if step < 0 {
				a.dockKeyboardIndex = 2
			}
		} else {
			a.dockKeyboardIndex = (a.dockKeyboardIndex + step + 3) % 3
		}
		a.dockKeyboardActive = true
		a.focusSelectorIndex(hwnd, a.dockKeyboardIndex)
		invalidate(hwnd)
		return true
	case vkEnter, vkSpace:
		if !a.dockKeyboardActive {
			return false
		}
		r := makeDockGeometry(w).Actions[a.dockKeyboardIndex]
		x, y := r.X+r.W/2, r.Y+r.H/2
		a.comicKeyboardClick(hwnd, x, y)
		a.clickWidget(hwnd, "dock", x, y, false)
		return true
	}
	return false
}
