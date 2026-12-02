package main

// focusLayout is shared by paint, native editors, and hit testing. Keep the
// numerals centered while giving the translated controls their own lanes.
type focusLayout struct {
	timer, phase, digits, progress, task, taskLabel, taskEdit, sound, preset, summary pickerRect
	minutes, minuteLabels, edits, options, actions                                    [3]pickerRect
	font                                                                              int
}

func focusLayoutFor(w, h int) focusLayout {
	width := min(w-34, 640)
	x := (w - width) / 2
	top := max(163, h/2-145)
	bottom := h - top
	row := func(y, height int) [3]pickerRect {
		var out [3]pickerRect
		for i := range out {
			left := x + i*(width+6)/3
			right := x + (i+1)*(width+6)/3 - 6
			out[i] = pickerRect{left, y, right - left, height}
		}
		return out
	}
	g := focusLayout{
		timer:     pickerRect{x, top, width, bottom - top},
		phase:     pickerRect{x + 10, top + 5, width - 20, 19},
		digits:    pickerRect{x + 10, top + 24, width - 20, bottom - top - 48},
		progress:  pickerRect{x + 16, bottom - 15, width - 32, 6},
		task:      pickerRect{x, top - 100, width, 42},
		taskLabel: pickerRect{x + 9, top - 99, width - 109, 15},
		taskEdit:  pickerRect{x + 9, top - 81, width - 109, 20},
		preset:    pickerRect{x + width - 90, top - 93, 80, 27},
		minutes:   row(top-52, 42),
		options:   row(bottom+8, 31),
		sound:     pickerRect{x, bottom + 45, width, 25},
		actions:   row(h-74, 39),
		summary:   pickerRect{x, h - 30, width, 19},
		font:      min(100, min((width-28)/4, (bottom-top-47)*3/4)),
	}
	for i, r := range g.minutes {
		g.minuteLabels[i] = pickerRect{r.X + 3, r.Y + 1, r.W - 6, 14}
		g.edits[i] = pickerRect{r.X + 4, r.Y + 15, r.W - 8, 26}
	}
	return g
}

func focusPrimaryAction(running, paused bool) string {
	if running {
		return "暫停"
	}
	if paused {
		return "繼續"
	}
	return "開始"
}
