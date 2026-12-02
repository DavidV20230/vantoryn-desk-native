//go:build windows

package main

import (
	"runtime"
	"testing"
	"time"
)

func TestGamingLiveChartNativeFullAndCompactAtMinimumSizes(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const w, h = 390, 420
	f, raw := openFrameAtlas(0, w, h)
	if raw == nil {
		t.Fatal("no native GDI chart buffer")
	}
	defer f.clear()
	p := &Canvas{HDC: f.dc, W: w, H: h}
	a := &Application{gameTargetPID: 7, handles: map[string]uintptr{"gaming": 1}, pmFPSWorker: &pmServiceWorker{pid: 7, hwnd: 1}}
	now := time.Now()
	start := now.Add(-12 * time.Second)
	for i := 0; i <= 12; i++ {
		at := start.Add(time.Duration(i) * time.Second)
		a.gameFPSHistory.observe(at, 7, pmServiceSource, at, float64(55+(i*13)%29), true)
	}
	a.pmFPS = fpsSnapshot{FPS: 66, Updated: now, Active: true, Source: pmServiceSource}
	color := func(c uintptr) uint32 { return uint32((c&255)<<16 | c&0xff00 | c>>16&255) }
	accent := color(mixComic(teal, comicPaper, 36))
	for _, check := range []struct {
		name    string
		rect    pickerRect
		compact bool
	}{{"full", gamingCompactRects(w, h).Chart, false}, {"compact", gamingLiteTrendRect(w, 128), true}} {
		p.fill(0, 0, w, h, backdrop)
		a.drawGamingLiveChart(p, check.rect, now, check.compact)
		gdi32.NewProc("GdiFlush").Call()
		fpsLit := 0
		for y := range h {
			for x := range w {
				value := raw[y*w+x] & 0xffffff
				if !check.rect.contains(x, y) && value != color(backdrop) {
					t.Fatalf("%s painted outside its chart at %d,%d", check.name, x, y)
				}
				if y >= check.rect.Y+26 || check.compact {
					if check.rect.contains(x, y) && value == accent {
						fpsLit++
					}
				}
			}
		}
		if fpsLit < 25 {
			t.Fatalf("%s native chart had only %d visible FPS pixels", check.name, fpsLit)
		}
	}
}
