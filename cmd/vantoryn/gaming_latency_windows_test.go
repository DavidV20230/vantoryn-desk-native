//go:build windows

package main

import (
	"image"
	"image/png"
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestGamingLatencyRetainsProbeFailuresAndDedupesTelemetry(t *testing.T) {
	now := time.Now()
	a := &Application{sys: systemMetrics{NetworkMs: 31, NetworkAt: now.Add(-40 * time.Second)}}
	a.sampleGamingNetworkChart()
	a.sampleGamingNetworkChart()
	a.sys.NetworkMs, a.sys.NetworkAt = 0, now.Add(-20*time.Second)
	a.sampleGamingNetworkChart()
	a.sys.NetworkMs, a.sys.NetworkAt = 54, now
	a.sampleGamingNetworkChart()
	if len(a.gameNetworkHistory) != 3 || a.gameNetworkHistory[0].ms != 31 || a.gameNetworkHistory[1].ms != 0 || a.gameNetworkHistory[2].ms != 54 {
		t.Fatalf("did not maintain one record per attempt: %v", a.gameNetworkHistory)
	}
}

func TestGamingLatencyNativeChartAtMinimumPanelSize(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old := uiLanguage()
	uiSetLanguage("en")
	defer uiSetLanguage(old)
	const w, h = 360, 420
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("no Windows memory DC")
	}
	defer pDeleteDC.Call(dc)
	var ptr unsafe.Pointer
	info := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	bmp, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bmp == 0 || ptr == nil {
		t.Fatal("no Windows DIB")
	}
	defer pDeleteObject.Call(bmp)
	ob, _, _ := pSelectObject.Call(dc, bmp)
	defer pSelectObject.Call(dc, ob)
	p := &Canvas{HDC: dc, W: w, H: h}
	r := gamingCompactRects(w, h).Chart
	p.fill(0, 0, w, h, backdrop)
	now := time.Now()
	history := []gamingLatencySample{}
	for i := range 30 {
		ms := float64(19 + (i*7)%11)
		if i == 12 {
			ms = 0
		} else if i == 21 {
			ms = 42
		}
		history = append(history, gamingLatencySample{now.Add(-time.Duration(30-i) * 20 * time.Second), ms})
	}
	drawGamingLatency(p, r, history, now)
	gdi32.NewProc("GdiFlush").Call()
	raw := unsafe.Slice((*uint32)(ptr), w*h)
	cmp := func(c uintptr) uint32 { return uint32((c&255)<<16 | c&0xff00 | c>>16&255) }
	accent := cmp(mixComic(dRGB(255, 181, 99), comicPaper, 30))
	outline := cmp(backdrop)
	hit := 0
	for y := range h {
		for x := range w {
			v := raw[y*w+x] & 0xffffff
			if !r.contains(x, y) && v != outline {
				t.Fatalf("graph painted outside the existing chart at %d,%d", x, y)
			}
			if y >= r.Y+30 && v == accent {
				hit++
			}
		}
	}
	if hit < 100 {
		t.Fatalf("latency samples not visible at minimum size (%d pixels)", hit)
	}
	if dest := os.Getenv("VANTORYN_LATENCY_CHART_PROOF"); dest != "" {
		im := image.NewRGBA(image.Rect(0, 0, r.W, r.H))
		for y := range r.H {
			for x := range r.W {
				v := raw[(r.Y+y)*w+r.X+x]
				j := (y*r.W + x) * 4
				im.Pix[j], im.Pix[j+1], im.Pix[j+2], im.Pix[j+3] = byte(v>>16), byte(v>>8), byte(v), 255
			}
		}
		f, err := os.Create(dest)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, im); err != nil {
			t.Fatal(err)
		}
	}
}
