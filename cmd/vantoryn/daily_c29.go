package main

import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"

type todoDeletion struct {
	item  state.Todo
	index int
	valid bool
}

func restoreDeletedTodo(items []state.Todo, u todoDeletion) []state.Todo {
	if !u.valid {
		return items
	}
	i := clamp(u.index, 0, len(items))
	items = append(items, state.Todo{})
	copy(items[i+1:], items[i:])
	items[i] = u.item
	return items
}
func todoUndoRect(w int) pickerRect { return pickerRect{w - 100, 67, 83, 27} }

type todoRowGeometry struct{ toggle, priority, remove pickerRect }

func todoRowLayout(w, y int) todoRowGeometry {
	return todoRowGeometry{pickerRect{15, y, w - 108, 39}, pickerRect{w - 90, y + 4, 32, 31}, pickerRect{w - 52, y + 4, 32, 31}}
}

type noteToolbar struct {
	status, fontSize, editor, paper, tray pickerRect
	colors                                [5]pickerRect
	actions                               [4]pickerRect
}

func noteToolbarLayout(w, h int) noteToolbar {
	g := noteToolbar{
		status:   pickerRect{16, 60, w - 143, 20},
		fontSize: pickerRect{w - 120, 60, 104, 20},
		paper:    pickerRect{12, 84, w - 24, h - 144},
		editor:   pickerRect{18, 89, w - 36, h - 154},
		tray:     pickerRect{12, h - 54, w - 24, 43},
	}
	for i := range g.colors {
		g.colors[i] = pickerRect{15 + 20*i, h - 49, 19, 32}
	}
	right, left := w-14, max(120, w-211)
	span := right - left
	gap := 4
	// Keep more space for translated Insert Date / Save than the symbolic A keys.
	cut := [...]int{0, 32, 50, 68, 100}
	for i := range g.actions {
		x := left + span*cut[i]/100
		end := left + span*cut[i+1]/100
		width := end - x
		if i != len(g.actions)-1 {
			width -= gap
		}
		g.actions[i] = pickerRect{x, h - 49, width, 32}
	}
	return g
}

type focusPreset struct {
	label     string
	durations [3]int
}

var focusPresets = [...]focusPreset{
	{"短衝刺 · 15 / 3 / 10", [3]int{15, 3, 10}},
	{"番茄鐘 · 25 / 5 / 15", [3]int{25, 5, 15}},
	{"深度專注 · 50 / 10 / 25", [3]int{50, 10, 25}},
}
