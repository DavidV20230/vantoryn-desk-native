//go:build windows

package main

import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"

// Resize once and let WM_SIZE lay out the final frame. MoveWindow(..., TRUE)
// calls UpdateWindow before returning, so it forces the click handler to wait
// for a full GDI paint and makes successive size changes paint intermediate views.
func queuePanelBounds(hwnd uintptr, x, y, w, h int) {
	pSetWindowPos.Call(hwnd, 0, signed(x), signed(y), uintptr(w), uintptr(h), SWP_NOZORDER|SWP_NOACTIVATE)
}

func (a *Application) finishWidgetCompactResize(id string, height int) bool {
	if id == "gaming" {
		return false
	}
	cfg, _ := a.store.Widget(id)
	if !shouldExitCompactOnResize(cfg.Compact, height) {
		return false
	}
	a.store.Mutate(func(c *state.Config) {
		v := c.Widgets[id]
		v.Compact = false
		v.NormalHeight = height
		c.Widgets[id] = v
	})
	a.dirty = true
	return true
}
