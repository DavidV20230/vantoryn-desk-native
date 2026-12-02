//go:build windows

package main

import "time"

const pageBeatTimer = 73
const pageBeatMS = 520

var pageBeatArmed = make(map[uintptr]int)

func pageBeatAt(t time.Time) int { return int((t.UnixMilli() / pageBeatMS) % 3) }

func pageBeatPlaying() bool {
	return app != nil && !app.store.Snapshot().StudioStill && comicMotionAllowed()
}

func syncPageBeat(hwnd uintptr, enabled bool) {
	if hwnd == 0 {
		return
	}
	_, active := pageBeatArmed[hwnd]
	if !enabled || !comicMotionAllowed() {
		if active {
			pKillTimer.Call(hwnd, pageBeatTimer)
			delete(pageBeatArmed, hwnd)
		}
		return
	}
	if !active {
		if r, _, _ := pSetTimer.Call(hwnd, pageBeatTimer, 90, 0); r != 0 {
			pageBeatArmed[hwnd] = pageBeatAt(time.Now())
		}
	}
}

func tickPageBeat(hwnd uintptr) {
	if !studioClientVisible(hwnd) || !pageBeatPlaying() {
		syncPageBeat(hwnd, false)
		return
	}
	if hwnd == app.hwnd && (app.sizingWindow == hwnd || app.pickerZoomMoving || app.mimiOpen || app.webAddOpen) {
		return
	}
	frame := pageBeatAt(time.Now())
	if pageBeatArmed[hwnd] != frame {
		pageBeatArmed[hwnd] = frame
		invalidate(hwnd)
	}
}

func sceneContainedRect(r pickerRect) (x, y, w, h int) {
	a, b, w, h := fitImageContain(120, 76, r.W, r.H)
	return r.X + a, r.Y + b, w, h
}

// Thin margin accents echo the speed lines without masking any comic panel.
func drawPageBeat(p *Canvas, r pickerRect) {
	if r.W < 116 || r.H < 54 {
		return
	}
	phase := pageBeatAt(time.Now())
	w := max(16, r.W/17)
	x := r.X + r.W - w - max(7, r.W/32)
	y := r.Y + r.H - max(6, r.H/30)
	for i := 0; i <= phase; i++ {
		offset := max(4, r.H/95) * i
		p.line(x+offset*2, y-offset, x+w+offset*2, y-offset, dRGB(242, 102, 116), max(1, r.H/320))
	}
}
