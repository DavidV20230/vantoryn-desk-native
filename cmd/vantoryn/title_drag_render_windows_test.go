//go:build windows

package main

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var pTitleTestDwmFlush = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmFlush")
var titlePaintClassOnce sync.Once
var titlePaintClassErr error
var titlePaintProbe *[2]int

func titlePaintProbeProc(hwnd, msg, wp, lp uintptr) uintptr {
	if p := titlePaintProbe; p != nil {
		if msg == 0x0046 {
			p[0]++
		}
		if msg == WM_MOVE {
			p[1]++
		}
	}
	return windowProc(hwnd, msg, wp, lp)
}

func titleDragTestCallback() uintptr { return syscall.NewCallback(titlePaintProbeProc) }

func TestTitleDragWithRealSelectorPaint(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	savedApp, savedTheme := app, studioStyle
	defer func() { app = savedApp; installStudioPalette(savedTheme) }()
	const class = "VantorynSelectorDragQA81"
	titlePaintClassOnce.Do(func() { titlePaintClassErr = winClass(class, titleDragTestCallback()) })
	if titlePaintClassErr != nil {
		t.Fatal(titlePaintClassErr)
	}
	for _, zoom := range []int{100, 150, 200} {
		t.Run(fmt.Sprintf("%d%%", zoom), func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			w, h := pickerDimensions(zoom)
			c := state.Defaults()
			c.QuickPresetScale = zoom
			c.ComicTheme, c.ComicBackdrop = "pageflip", "match"
			installStudioPalette(c.ComicTheme)
			a := &Application{store: &state.Store{Config: c}, windows: map[uintptr]string{}, handles: map[string]uintptr{}, edge: map[string]*edgeState{}}
			app = a
			sx, _, _ := pGetSystemMetrics.Call(SM_XVIRTUALSCREEN)
			sy, _, _ := pGetSystemMetrics.Call(SM_YVIRTUALSCREEN)
			// Real native selector and children, but outside the display.
			// No pointer warping, focus switch or customer settings.
			hwnd := makePickerWindow(class, "Vantoryn native drag/render QA", int(int32(sx))-w-500, int(int32(sy))-h-200, w, h)
			if hwnd == 0 {
				t.Fatal("selector HWND unavailable")
			}
			defer pDestroyWindow.Call(hwnd)
			a.hwnd = hwnd
			a.windows[hwnd] = "_picker"
			setRounded(hwnd, w, h)
			pShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
			paint := func() { invalidate(hwnd); pUpdateWindow.Call(hwnd) }
			paint()
			surface := &a.comicFor(hwnd).studio
			if surface.base.dc == 0 {
				// On a fully occluded test desktop DWM can skip WM_PAINT. Prime
				// the ordinary renderer without ever moving the user's cursor.
				a.syncSelectorControls(hwnd, "_picker")
				dc, _, _ := pGetDC.Call(hwnd)
				if surface.base.open(dc, w, h) {
					surface.w, surface.h = w, h
					p := &Canvas{HDC: surface.base.dc, W: w, H: h}
					a.comicBegin(p, hwnd)
					a.paintPicker(p)
				}
				if dc != 0 {
					pReleaseDC.Call(hwnd, dc)
				}
			}
			if surface.w != w || surface.h != h || surface.base.dc == 0 || a.selectorNative.controls[hwnd]["percent-0"] == nil {
				t.Fatal("real selector did not paint with native controls")
			}
			dwmRect := func() (RECT, bool) {
				var r RECT
				proc := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
				if proc.Find() != nil || pTitleTestDwmFlush.Find() != nil {
					return r, false
				}
				if flushed, _, _ := pTitleTestDwmFlush.Call(); uint32(flushed) != 0 {
					return r, false
				}
				hr, _, _ := proc.Call(hwnd, 9, uintptr(unsafe.Pointer(&r)), unsafe.Sizeof(r)) // DWMWA_EXTENDED_FRAME_BOUNDS
				return r, uint32(hr) == 0
			}
			dwmStart, hasDWM := dwmRect()
			start := getRect(hwnd)
			windowProc(hwnd, wmTitleLeftDown, HTCAPTION, mouseDragParam(start.Left+55, start.Top+24))
			if a.titleDrag.hwnd != hwnd {
				t.Fatal("selector lost capture")
			}
			pointer := POINT{X: start.Left + 55, Y: start.Top + 24}
			a.titleDrag.cursor = func() (POINT, bool) { return pointer, true }
			held := true
			a.titleDrag.held = func(uintptr) bool { return held }
			var worstMove, total, forcedPaint, peakPaint time.Duration
			var notices [2]int
			titlePaintProbe = &notices
			defer func() { titlePaintProbe = nil }()
			for i := 0; i < 128; i++ {
				x := start.Left + int32((i*197)%360)
				y := start.Top + int32((i*27)%61)
				before := time.Now()
				// Feed a queued point relative to the initial origin even
				// after movement. The picker must ignore that stale offset.
				pointer = POINT{X: x + 55, Y: y + 24}
				pSendMessage.Call(hwnd, WM_MOUSEMOVE, 1, mouseDragParam(x+55-start.Left, y+24-start.Top))
				elapsed := time.Since(before)
				total += elapsed
				if elapsed > worstMove {
					worstMove = elapsed
				}
				if r := getRect(hwnd); r.Left != x || r.Top != y {
					t.Fatalf("step %d must arrive immediately: %+v", i, r)
				}
				if i%8 == 0 {
					// An explicit repaint storm is intentionally harsher
					// than an ordinary move in the compositor.
					beganPaint := time.Now()
					paint()
					thisPaint := time.Since(beganPaint)
					forcedPaint += thisPaint
					peakPaint = max(peakPaint, thisPaint)
					a.studioIdleTick(hwnd)
					tickPageBeat(hwnd)
				}
			}
			titlePaintProbe = nil
			if notices != ([2]int{}) {
				t.Fatalf("the move hot path must not synthesize repeated position/size notifications: %+v", notices)
			}
			t.Logf("drag WM_WINDOWPOSCHANGING=%d WM_MOVE=%d", notices[0], notices[1])
			final := getRect(hwnd)
			// A stale move can sit ahead of button-up. The current cursor is
			// already elsewhere; it must not move the real window after release.
			released := pointer
			held = false
			pointer.X += 300
			pSendMessage.Call(hwnd, WM_MOUSEMOVE, 1, mouseDragParam(70, 30))
			if after := getRect(hwnd); after != final {
				t.Fatalf("stale move chased the cursor past release: %+v -> %+v", final, after)
			}

			if hasDWM {
				if r, ok := dwmRect(); ok {
					if r.Left-dwmStart.Left != final.Left-start.Left || r.Top-dwmStart.Top != final.Top-start.Top {
						t.Fatalf("DWM frame lagged requested drag: %+v -> %+v; client %+v -> %+v", dwmStart, r, start, final)
					}
					t.Logf("compositor frame moved (%d,%d) before button-up", r.Left-dwmStart.Left, r.Top-dwmStart.Top)
				}
			} else {
				t.Log("DWM frame query unavailable on this desktop")
			}
			// The cursor has already moved since the release was queued;
			// use that queue event's exact desktop point, not today's sample
			// nor a stale client lParam interpreted at the moved origin.
			pointer.X += 180
			if !a.finishPickerTitleDragMessage(MSG{Hwnd: hwnd, Message: WM_LBUTTONUP, LParam: mouseDragParam(-175, 24), Pt: released}) {
				t.Fatal("queued release not consumed")
			}
			if r := getRect(hwnd); r != final {
				t.Fatalf("stale input shifted the final position: %+v vs %+v", r, final)
			}
			paint()
			if queued, _, _ := studioGetUpdate.Call(hwnd, 0, 0); queued != 0 {
				t.Fatal("selector retained dirty paint after drop")
			}
			if hasDWM {
				if r, ok := dwmRect(); ok && (r.Left-dwmStart.Left != final.Left-start.Left || r.Top-dwmStart.Top != final.Top-start.Top) {
					t.Fatalf("DWM frame moved again after button-up: %+v", r)
				}
			}
			t.Logf("real opaque non-layered selector with %d native child controls: %d direct moves avg %s max %s; forced paints avg %s max %s", len(a.selectorNative.controls[hwnd]), 128, total/128, worstMove, forcedPaint/16, peakPaint)
		})
	}
}
