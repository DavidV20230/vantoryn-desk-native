//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// Opt-in on an interactive test account: a nonactivating selector sits mostly
// beyond the desktop edge. Sample our own QA marker from the presented desktop
// at each reversal, not from GetWindowRect or a DwmFlush after the whole drag.
func TestSelectorMoveVisibleWhileHeld(t *testing.T) {
	if os.Getenv("VANTORYN_VISIBLE_DRAG_QA") != "1" {
		t.Skip("set VANTORYN_VISIBLE_DRAG_QA=1 on a visible test desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	savedApp, savedTheme := app, studioStyle
	defer func() { app = savedApp; installStudioPalette(savedTheme) }()
	const class = "VantorynSelectorDragQA81"
	titlePaintClassOnce.Do(func() { titlePaintClassErr = winClass(class, titleDragTestCallback()) })
	if titlePaintClassErr != nil {
		t.Fatal(titlePaintClassErr)
	}
	getPixel := gdi32.NewProc("GetPixel")
	desktopDC, _, _ := pGetDC.Call(0)
	if desktopDC == 0 {
		t.Fatal("display sample DC unavailable")
	}
	defer pReleaseDC.Call(0, desktopDC)
	left, _, _ := pGetSystemMetrics.Call(SM_XVIRTUALSCREEN)
	width, _, _ := pGetSystemMetrics.Call(SM_CXVIRTUALSCREEN)
	baseX := int(int32(left)) + int(width) - 154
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
			picker := makePickerWindow(class, "Vantoryn selector motion QA", baseX, 120, w, h)
			if picker == 0 {
				t.Fatal("native selector unavailable")
			}
			defer pDestroyWindow.Call(picker)
			a.hwnd = picker
			a.windows[picker] = "_picker"
			wa := workArea(picker)
			y := int(wa.Bottom) - 43
			setRounded(picker, w, h)
			pSetWindowPos.Call(picker, HWND_TOPMOST, signed(baseX), signed(y), 0, 0, SWP_NOSIZE|SWP_NOACTIVATE)
			pShowWindow.Call(picker, 4) // SW_SHOWNOACTIVATE
			pickerPaintComplete(picker)
			surface := &a.comicFor(picker).studio
			if surface.base.dc == 0 || len(a.selectorNative.controls[picker]) < 20 {
				t.Fatal("expected real selector art and child controls")
			}
			const markX, markY, anchorX, anchorY = 24, 17, 64, 27
			color := dRGB(253, 7, 183)
			mark := pickerRect{markX - 2, markY - 2, 5, 5}
			canvas := &Canvas{HDC: surface.base.dc, W: w, H: h}
			canvas.fill(mark.X, mark.Y, mark.W, mark.H, color)
			targetDC, _, _ := pGetDC.Call(picker)
			if targetDC == 0 {
				t.Fatal("picker surface DC unavailable")
			}
			studioCopy(targetDC, surface.base.dc, mark)
			pReleaseDC.Call(picker, targetDC)
			gdi32.NewProc("GdiFlush").Call()
			seen := func(x int) bool {
				pUpdateWindow.Call(picker)
				v, _, _ := getPixel.Call(desktopDC, signed(x+markX), signed(y+markY))
				return v == color
			}
			wait := func(x int) time.Duration {
				start := time.Now()
				for !seen(x) && time.Since(start) < 240*time.Millisecond {
					time.Sleep(time.Millisecond)
				}
				return time.Since(start)
			}
			if wait(baseX) >= 240*time.Millisecond {
				t.Fatal("QA marker not presented; no live compositor evidence available")
			}
			pSendMessage.Call(picker, wmTitleLeftDown, HTCAPTION, mouseDragParam(int32(baseX+anchorX), int32(y+anchorY)))
			if a.titleDrag.hwnd != picker {
				t.Fatal("main title could not capture the gesture")
			}
			last := baseX
			pointer := POINT{X: int32(baseX + anchorX), Y: int32(y + anchorY)}
			a.titleDrag.cursor = func() (POINT, bool) { return pointer, true }
			var samples []time.Duration
			for _, dx := range []int{70, 9, 89, 22, 82, 34, 75, 1, 94, 19, 86, 41} {
				target := baseX + dx
				began := time.Now()
				// Real captured-coordinate input is relative to the CURRENT
				// window origin, including on a direction reversal.
				pointer.X = int32(target + anchorX)
				pSendMessage.Call(picker, WM_MOUSEMOVE, 1, mouseDragParam(int32(target-last+anchorX), anchorY))
				if wait(target) >= 240*time.Millisecond || !seen(target) {
					t.Fatalf("while mouse held, visible edge did not reach requested x=%d after reversal from %d", target, last)
				}
				samples = append(samples, time.Since(began))
				last = target
			}
			if !a.finishPickerTitleDragMessage(MSG{Hwnd: picker, Message: WM_LBUTTONUP, Pt: pointer}) {
				t.Fatal("queued release not consumed")
			}
			if a.titleDrag.hwnd != 0 || getRect(picker).Left != int32(last) {
				t.Fatal("mouse release shifted the last presented origin")
			}
			var worst time.Duration
			for _, s := range samples {
				worst = max(worst, s)
			}
			t.Logf("%d visible desktop-pixel edge checks during held reversals: worst %.1fms; each %v", len(samples), float64(worst.Microseconds())/1000, samples)
		})
	}
}
