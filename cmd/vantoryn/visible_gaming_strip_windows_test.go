//go:build windows && amd64

package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func renderGamingStripQA(t *testing.T, a *Application, hwnd uintptr) *image.RGBA {
	t.Helper()
	w, h := getClient(hwnd)
	dc, _, _ := pGetDC.Call(hwnd)
	if dc == 0 {
		t.Fatal("missing window DC")
	}
	defer pReleaseDC.Call(hwnd, dc)
	mem, _, _ := pCreateCompatibleDC.Call(dc)
	if mem == 0 {
		t.Fatal("missing render DC")
	}
	defer pDeleteDC.Call(mem)
	var data uintptr
	header := bitmapInfo{Size: uint32(unsafe.Sizeof(bitmapInfo{})), Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	dib, _, _ := pWallpaperDIB.Call(mem, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&data)), 0, 0)
	if dib == 0 || data == 0 {
		t.Fatal("missing render bitmap")
	}
	defer pDeleteObject.Call(dib)
	old, _, _ := pSelectObject.Call(mem, dib)
	defer pSelectObject.Call(mem, old)
	a.paintWidgetWithScroll(&Canvas{HDC: mem, W: w, H: h}, "gaming")
	gdi32.NewProc("GdiFlush").Call()
	pix := unsafe.Slice((*byte)(unsafe.Pointer(data)), w*h*4)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(out.Pix); i += 4 {
		out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = pix[i+2], pix[i+1], pix[i], 255
	}
	return out
}
func qaStripDifference(a, b *image.RGBA, r pickerRect) bool {
	for y := r.Y + 12; y < r.Y+29; y++ {
		for x := r.X + 4; x < r.X+r.W-4; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return true
			}
		}
	}
	return false
}
func TestGamingStripNativeClickAndPixels(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd := makeWindow("STATIC", "Gaming strip component QA", 35, 35, 505, 460, WS_EX_TOPMOST|gameOverlayNoActivate, WS_POPUP, 0)
	if hwnd == 0 {
		t.Fatal("could not create gaming window")
	}
	defer pDestroyWindow.Call(hwnd)
	cfg := state.Defaults()
	cfg.GameAutoTarget = false // synthetic rates use a fixed test target
	a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: cfg},
		handles: map[string]uintptr{"gaming": hwnd}, scrollOffsets: map[string]int{}, edge: map[string]*edgeState{}, windows: map[uintptr]string{hwnd: "gaming"}}
	// Use actual compact, icon, and restore handlers on a native window.
	a.clickWidget(hwnd, "gaming", 505-70, 27, false)
	cw, _ := getClient(hwnd)
	icon := gamingIconButton(cw)
	a.clickWidget(hwnd, "gaming", icon.X+12, icon.Y+12, false)
	if w, h := getClient(hwnd); w != 38 || h != 38 {
		t.Fatalf("icon mode dimensions %dx%d", w, h)
	}
	a.clickWidget(hwnd, "gaming", 18, 18, false)
	w, h := getClient(hwnd)
	if visible, _, _ := isWindowVisible.Call(hwnd); visible == 0 || w < 320 || h != state.GamingStripHeight || !a.store.Snapshot().Widgets["gaming"].Compact {
		t.Fatalf("invisible or wrong compact dimensions %dx%d", w, h)
	}
	before := renderGamingStripQA(t, a, hwnd)
	a.gameTargetPID = 42
	a.pmFPSWorker = &pmServiceWorker{pid: 42, hwnd: hwnd}
	a.pmFPS = fpsSnapshot{FPS: 108.1, Active: true, Updated: time.Now()}
	a.gameTelemetry.probe = gameProbe{pid: 42, elapsed: 29 * time.Millisecond, at: time.Now()}
	a.sys = systemMetrics{GPUUtilAvailable: true, GPUUtil: 53, GPUMemoryAvailable: true, GPUUsedGB: 4.2}
	after := renderGamingStripQA(t, a, hwnd)
	for i, r := range gamingStatsRects(w) {
		if !qaStripDifference(before, after, r) {
			t.Fatalf("metric %d was not visibly repainted", i)
		}
	}
	a.pmFPS.FPS = 85.7
	update := renderGamingStripQA(t, a, hwnd)
	if !qaStripDifference(after, update, gamingStatsRects(w)[0]) {
		t.Fatal("new FPS did not repaint its pixels")
	}
	if path := os.Getenv("VANTORYN_STRIP_LIVE_PNG"); path != "" {
		a.store.Mutate(func(c *state.Config) { c.GameAutoTarget = true })
		a.pmFPSWorker = nil
		a.pmFPS = fpsSnapshot{}
		a.gameTargetPID = 0
		a.gameTelemetry.probe = gameProbe{}
		defer func() {
			a.stopOwnedPresentMon()
			if s := a.pmFPSWorker; s != nil {
				s.cancel()
				<-s.done
			}
		}()
		stop := time.Now().Add(14 * time.Second)
		var sampler gpuSampler
		defer sampler.close()
		var prev string
		for time.Now().Before(stop) {
			a.autoDetectGameTarget()
			a.stepPMService()
			sampler.sample(&a.sys)
			v := a.liveFPSSnapshot()
			if strings.Contains(strings.ToLower(a.gameTargetExe), "dungeons") && v.Active {
				value := a.gameLiteMetricValues()[0]
				t.Logf("visible-render input at %s: %s FPS (%d frame samples)", time.Now().Format("15:04:05"), value, v.Frames)
				if prev != "" && prev != value {
					img := renderGamingStripQA(t, a, hwnd)
					f, err := os.Create(path)
					if err != nil {
						t.Fatal(err)
					}
					if err = png.Encode(f, img); err != nil {
						_ = f.Close()
						t.Fatal(err)
					}
					if err = f.Close(); err != nil {
						t.Fatal(err)
					}
					return
				}
				prev = value
			}
			time.Sleep(time.Second)
		}
		t.Fatal("no changing live Minecraft FPS on compact renderer")
	}
}
