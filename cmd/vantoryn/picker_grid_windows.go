//go:build windows

package main

import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"

func (a *Application) togglePickerGrid(hwnd uintptr) {
	a.pickerGridHidden = !a.pickerGridHidden
	w, h := getClient(hwnd)
	g := a.pickerUI(w, h)
	if a.pickerKeyboardActive {
		// Removing the grid changes the indices of every footer control; let
		// keyboard users immediately press the same control again to reveal it.
		targets := g.focusTargets(len(state.PickerOrder(a.store.Snapshot())), a.pickerLeftScroll, a.pickerScroll)
		for i, v := range targets {
			if v.Kind == "grid-toggle" {
				a.pickerKeyboardIndex = i
				break
			}
		}
	}
	if a.windows[hwnd] == "_picker" {
		a.syncSelectorControls(hwnd, "_picker")
		if a.pickerKeyboardActive {
			a.focusSelectorIndex(hwnd, a.pickerKeyboardIndex)
		}
	}
	invalidate(hwnd)
}
