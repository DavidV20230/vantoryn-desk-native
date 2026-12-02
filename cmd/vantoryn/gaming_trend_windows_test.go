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

func TestGamingTrendReadsLivePresentMonServiceAndIgnoresHeldSample(t *testing.T) {
	now := time.Now()
	s := &pmServiceWorker{pid: 7, hwnd: 1}
	a := &Application{gameTargetPID: 7, handles: map[string]uintptr{"gaming": 1}, pmFPSWorker: s}
	a.pmFPS = fpsSnapshot{FPS: 59.2, Updated: now.Add(-time.Second), Active: true}
	a.sampleGamingNetworkChart()
	a.sampleGamingNetworkChart()
	if len(a.gameFPSHistory.points) != 1 || a.gameFPSHistory.points[0].fps != 59.2 {
		t.Fatal(a.gameFPSHistory)
	}
	a.pmFPS = fpsSnapshot{FPS: 63.8, Updated: now, Active: true}
	a.sampleGamingNetworkChart()
	if len(a.gameFPSHistory.points) != 2 || a.gameFPSHistory.points[1].fps != 63.8 {
		t.Fatal(a.gameFPSHistory)
	}
	a.pmFPS = fpsSnapshot{}
	a.sampleGamingNetworkChart()
	if len(a.gameFPSHistory.points) != 2 {
		t.Fatal("added a non-measured frame rate")
	}
}

func TestGamingTrendNativePaint(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old := uiLanguage()
	uiSetLanguage("en")
	defer uiSetLanguage(old)
	const w, h = 694, 234
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("no Windows memory DC")
	}
	defer pDeleteDC.Call(dc)
	var ptr unsafe.Pointer
	info := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	bmp, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bmp == 0 || ptr == nil {
		t.Fatal("no native bitmap")
	}
	defer pDeleteObject.Call(bmp)
	ob, _, _ := pSelectObject.Call(dc, bmp)
	defer pSelectObject.Call(dc, ob)
	p := &Canvas{HDC: dc, W: w, H: h}
	p.fill(0, 0, w, h, backdrop)
	drawGamingTrend(p, pickerRect{12, 10, 330, 105}, gamingTrend{values: []float64{68, 71, 74, 68, 51, 62, 64, 61, -1, 57, 55, 59, 70, 77, 73, 72, 75, 70, 70}})
	drawGamingTrend(p, pickerRect{354, 10, 328, 105}, gamingTrend{values: []float64{19, 24, 29, 22, 24, 51, 27, 28, 28, 27, 18, 22, 22, 23, 21, 22, 19}, network: true})
	drawGamingTrend(p, pickerRect{12, 127, 330, 61}, gamingTrend{})
	drawGamingTrend(p, pickerRect{354, 127, 328, 61}, gamingTrend{values: []float64{65}})
	drawGamingTrend(p, pickerRect{12, 193, 330, 38}, gamingTrend{values: []float64{65, 67, 63, 61}})
	gdi32.NewProc("GdiFlush").Call()
	raw := unsafe.Slice((*uint32)(ptr), w*h)
	cmp := func(c uintptr) uint32 { return uint32((c&255)<<16 | c&0xff00 | c>>16&255) }
	fps, net := cmp(mixComic(teal, comicPaper, 36)), cmp(mixComic(dRGB(255, 181, 99), comicPaper, 30))
	count := func(r pickerRect, col uint32) (out int) {
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				if raw[y*w+x]&0xffffff == col {
					out++
				}
			}
		}
		return
	}
	if count(pickerRect{12, 32, 330, 80}, fps) < 100 || count(pickerRect{354, 32, 328, 80}, net) < 100 ||
		count(pickerRect{12, 151, 330, 34}, fps) > 0 || count(pickerRect{354, 151, 328, 34}, fps) == 0 {
		t.Fatal("different real states did not produce different visible traces")
	}
	if dest := os.Getenv("VANTORYN_CHART_PROOF"); dest != "" {
		im := image.NewRGBA(image.Rect(0, 0, w, h))
		for i, v := range raw {
			j := i * 4
			im.Pix[j], im.Pix[j+1], im.Pix[j+2], im.Pix[j+3] = byte(v>>16), byte(v>>8), byte(v), 255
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
