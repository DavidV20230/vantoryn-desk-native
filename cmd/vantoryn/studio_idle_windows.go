//go:build windows

package main

import (
	"math"
	"time"
	"unsafe"
)

const studioIdleTimer = 36

var studioGetUpdate = user32.NewProc("GetUpdateRect")
var studioForeground = user32.NewProc("GetForegroundWindow")
var studioRectVisible = gdi32.NewProc("RectVisible")

func (s *studioBuffer) clear() {
	if s.dc != 0 {
		pSelectObject.Call(s.dc, s.original)
		pDeleteObject.Call(s.bitmap)
		pDeleteDC.Call(s.dc)
	}
	*s = studioBuffer{}
}
func (s *studioBuffer) open(ref uintptr, w, h int) bool {
	if s.dc != 0 {
		return true
	}
	dc, _, _ := pCreateCompatibleDC.Call(ref)
	if dc == 0 {
		return false
	}
	b, _, _ := pCreateCompatibleBitmap.Call(ref, uintptr(w), uintptr(h))
	if b == 0 {
		pDeleteDC.Call(dc)
		return false
	}
	old, _, _ := pSelectObject.Call(dc, b)
	if old == 0 || old == ^uintptr(0) {
		pDeleteObject.Call(b)
		pDeleteDC.Call(dc)
		return false
	}
	*s = studioBuffer{dc, b, old}
	return true
}
func (s *studioSurface) free() {
	s.base.clear()
	s.frame.clear()
	s.pending = pickerRect{}
	s.w, s.h = 0, 0
}
func (s *studioSurface) stop(hwnd uintptr) {
	if s.interval != 0 {
		pKillTimer.Call(hwnd, studioIdleTimer)
	}
	s.interval = 0
	s.pending = pickerRect{}
}
func studioClientVisible(hwnd uintptr) bool {
	v, _, _ := isWindowVisible.Call(hwnd)
	i, _, _ := mimiIsIconic.Call(hwnd)
	return v != 0 && i == 0
}
func (s *studioSurface) setCadence(hwnd uintptr) {
	fg, _, _ := studioForeground.Call()
	ms := uintptr(34)
	if fg == hwnd {
		ms = 17
	}
	if s.eco {
		ms = workbenchEcoCadence
	}
	if s.interval != ms {
		if id, _, _ := pSetTimer.Call(hwnd, studioIdleTimer, ms, 0); id != 0 {
			s.interval = ms
		}
	}
}
func (a *Application) studioIdleTick(hwnd uintptr) {
	m := a.comic[hwnd]
	if m == nil {
		pKillTimer.Call(hwnd, studioIdleTimer)
		return
	}
	s := &m.studio
	if !s.on || a.gameFocusActive || !studioClientVisible(hwnd) {
		s.stop(hwnd)
		return
	}
	if a.titleDrag.hwnd == a.hwnd && a.hwnd != 0 || a.sizingWindow == hwnd || hwnd == a.hwnd && (a.mimiOpen || a.webAddOpen || a.pickerZoomMoving) {
		return
	}
	s.setCadence(hwnd)
	if n, _, _ := studioGetUpdate.Call(hwnd, 0, 0); n != 0 {
		return
	}
	for _, l := range s.lanes {
		for _, r := range [...]pickerRect{l.upper, l.lower} {
			if r.W < 2 || r.H < 1 {
				continue
			}
			q := studioRECT(r)
			pInvalidateRect.Call(hwnd, uintptr(unsafe.Pointer(&q)), 0)
			s.pending = studioUnion(s.pending, r)
		}
	}
}
func studioRECT(r pickerRect) RECT {
	return RECT{int32(r.X), int32(r.Y), int32(r.X + r.W), int32(r.Y + r.H)}
}
func studioRect(r RECT) pickerRect {
	return pickerRect{int(r.Left), int(r.Top), int(r.Right - r.Left), int(r.Bottom - r.Top)}
}
func studioCopy(dst, src uintptr, r pickerRect) {
	if r.W > 0 && r.H > 0 {
		pBitBlt.Call(dst, signed(r.X), signed(r.Y), uintptr(r.W), uintptr(r.H), src, signed(r.X), signed(r.Y), SRCCOPY)
	}
}
func (p *Canvas) trackStudioLane(r pickerRect, label string, face uintptr, fx studioInput, active bool) {
	if r.W < 14 || r.H < 12 {
		return
	}
	d := min(4, max(1, r.H/7))
	side := min(8, max(2, r.W/7))
	p.trackStudioButtonLanes(r, pickerRect{r.X + side, r.Y + 2, r.W - 2*side, d}, pickerRect{r.X + side, r.Y + r.H - 3 - d, r.W - 2*side, d}, label, face, fx, active)
}
func (p *Canvas) trackStudioButtonLanes(r, upper, lower pickerRect, label string, face uintptr, fx studioInput, active bool) {
	if p.motion == nil || !p.motion.studio.on || p.motion.studio.eco || fx.down || fx.release >= 0 {
		return
	}
	clip := p.motionClip
	if r.Y >= p.motionHeader {
		r.Y -= p.motionOffset
		upper.Y -= p.motionOffset
		lower.Y -= p.motionOffset
		clip = intersectComicRect(clip, pickerRect{0, p.motionHeader, p.W, clip.H})
	}
	in, out := intersectComicRect(upper, clip), intersectComicRect(lower, clip)
	if in.W < 4 && out.W < 4 {
		return
	}
	p.motion.studio.lanes = append(p.motion.studio.lanes, studioLane{in, out, studioButtonSeed(label, r.X, r.Y), studioButtonRole(label, active), toolKeyKind(p.tool.mark, label), p.tool.mark, face})
}

func (s *studioSurface) present(dc uintptr, dirty pickerRect, now time.Time) {
	if !s.on || len(s.lanes) == 0 || !s.frame.open(dc, s.w, s.h) {
		studioCopy(dc, s.base.dc, dirty)
		return
	}
	studioCopy(s.frame.dc, s.base.dc, dirty)
	for _, l := range s.lanes {
		for i, r := range [...]pickerRect{l.upper, l.lower} {
			q := studioRECT(intersectComicRect(r, dirty))
			if q.Right <= q.Left || q.Bottom <= q.Top {
				continue
			}
			if ok, _, _ := studioRectVisible.Call(dc, uintptr(unsafe.Pointer(&q))); ok != 0 {
				drawStudioLane(s.frame.dc, r, l, now, i)
			}
		}
	}
	studioCopy(dc, s.frame.dc, dirty)
}
func drawStudioLane(dc uintptr, r pickerRect, l studioLane, now time.Time, row int) {
	if r.W < 2 || r.H < 1 {
		return
	}
	t := studioIdlePhase(studioStyle, now, l.seed, l.role)
	if row == 1 {
		t = math.Mod(t+.47, 1)
	}
	if l.role == studioFrame {
		drawFrameOrnament(dc, r, studioStyle, l, t, row)
		return
	}
	u := .5 - .5*math.Cos(t*2*math.Pi)
	a, b := comicMint, comicPink
	switch l.role {
	case studioPrimary:
		b = comicGold
	case studioAppearance:
		a, b = comicPink, comicMint
	case studioDanger:
		a, b = comicPink, comicPaper
	case studioSelected:
		a, b = comicInk, comicBlueHi
	case studioGlyph:
		a, b = comicMint, comicPaper
	}
	c := mixComic(l.face, mixComic(a, b, int(u*170)), int(155+71*u))
	paintStudioTrack(dc, r, c, func(bit studioTrackSink) {
		w, h := r.W, r.H
		if row == 0 {
			if l.kind == keyPlain && l.tool != toolNone && toolIdleMotif(l.tool, w, h, u, t, bit) {
				return
			}
			if l.kind != keyPlain {
				studioActionTrack(l.kind, w, h, t, l.seed, bit)
				return
			}
		}
		studioThemeTrack(studioStyle, w, h, t, row, bit)
	})
}
