package main

type gamingRects struct {
	Auto, Target, Status, Start, Report, Output, Input, Volume pickerRect
	Metrics                                                    [2]pickerRect
	FPS, Ping, Chart                                           pickerRect
}

func gamingCompactRects(w, h int) gamingRects {
	gap, left, inner := 6, 17, w-34
	half := (inner - gap) / 2
	footerY := h - 49
	g := gamingRects{
		Target: pickerRect{left, 65, inner - 104, 26}, Auto: pickerRect{w - 111, 65, 94, 26},
		FPS: pickerRect{left, 150, half, 44}, Ping: pickerRect{left + half + gap, 150, half, 44},
		Chart:  pickerRect{left, 201, inner, max(22, h-349)},
		Volume: pickerRect{left, h - 140, inner, 25},
		Output: pickerRect{left, h - 110, half, 45}, Input: pickerRect{left + half + gap, h - 110, half, 45},
		Start: pickerRect{left, footerY, half, 34}, Report: pickerRect{left + half + gap, footerY, half, 34},
	}
	for i := 0; i < 2; i++ {
		g.Metrics[i] = pickerRect{left + i*(half+gap), 98, half, 45}
	}
	return g
}

func gamingLiteVolumeRect(w, h int) pickerRect { return pickerRect{12, h - 30, w - 24, 23} }
func gamingLiteTrendRect(w, h int) pickerRect  { return pickerRect{12, h - 41, w - 24, 9} }

// Each number has its own tile. Stacking the label over the value keeps
// the compact strip legible without taking space from the volume control.
func gamingStatsRects(w int) [4]pickerRect {
	const gap, left = 4, 12
	usable := max(4, w-2*left-3*gap)
	var out [4]pickerRect
	for i := range out {
		from, to := i*usable/4, (i+1)*usable/4
		out[i] = pickerRect{left + from + i*gap, 58, to - from, 27}
	}
	return out
}

func gamingIconButton(w int) pickerRect { return pickerRect{w - 155, 14, 30, 27} }
