package main

import "time"

const comicBeatDuration = 192 * time.Millisecond

type comicMotion struct {
	zones                []pickerRect
	hot, held, flash     pickerRect
	start, hoverAt       time.Time
	releaseFor, hoverFor time.Duration
	timer                bool
	studio               studioSurface
	tracking             bool
}

func intersectComicRect(a, b pickerRect) pickerRect {
	x, y := max(a.X, b.X), max(a.Y, b.Y)
	return pickerRect{x, y, max(0, min(a.X+a.W, b.X+b.W)-x), max(0, min(a.Y+a.H, b.Y+b.H)-y)}
}
func comicHit(zones []pickerRect, x, y int) pickerRect {
	for i := len(zones) - 1; i >= 0; i-- {
		if zones[i].contains(x, y) {
			return zones[i]
		}
	}
	return pickerRect{}
}
func (m *comicMotion) move(x, y int) bool {
	r := comicHit(m.zones, x, y)
	if m.hot == r {
		return false
	}
	m.hot = r
	m.hoverAt, m.hoverFor = time.Time{}, 0
	return true
}
func (m *comicMotion) press(x, y int) bool {
	m.move(x, y)
	m.held = m.hot
	m.flash, m.start = pickerRect{}, time.Time{}
	return m.held.W > 0
}
func (m *comicMotion) release(x, y int, t time.Time, motion bool) (redraw, animate bool) {
	redraw = m.move(x, y) || m.held.W > 0
	if motion && m.held.W > 0 && m.hot == m.held {
		m.flash, m.start = m.hot, t
		m.releaseFor = comicBeatDuration
		animate = true
	}
	m.held = pickerRect{}
	return
}
func motionProgress(now, start time.Time, duration time.Duration) (float64, bool) {
	if start.IsZero() || duration <= 0 {
		return 0, false
	}
	d := now.Sub(start)
	if d < 0 || d >= duration {
		return 0, false
	}
	return float64(d) / float64(duration), true
}
func (m *comicMotion) beat(now time.Time) int {
	if v, ok := motionProgress(now, m.start, m.releaseFor); ok {
		return 12 - int(v*12)
	}
	return 0
}
func (m *comicMotion) cancel() {
	m.hot, m.held, m.flash, m.tracking = pickerRect{}, pickerRect{}, pickerRect{}, false
	m.start, m.hoverAt = time.Time{}, time.Time{}
}
