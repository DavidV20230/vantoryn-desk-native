//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestCryptoNativeResizeKeepsSearchAndWheel(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	prev := app
	defer func() { app = prev }()
	const id = "crypto"
	hwnd := makeWindow("STATIC", "Crypto resize QA", 240, 220, 700, 610, 0, WS_POPUP, 0)
	if hwnd == 0 {
		t.Fatal("native QA window unavailable")
	}
	defer pDestroyWindow.Call(hwnd)
	a := &Application{store: &state.Store{Config: state.Defaults(), Path: filepath.Join(t.TempDir(), "config.json")}, handles: map[string]uintptr{id: hwnd}, windows: map[uintptr]string{hwnd: id}, edge: map[string]*edgeState{}, scrollOffsets: map[string]int{}}
	app = a
	// The native routes are tested with an isolated QA profile/no HTTP calls.
	a.gameFocusActive = true
	a.refreshing = map[string]bool{}
	a.chartPending = map[string]bool{}
	a.store.Config.CryptoSymbols = "BTC:CRYPTO, ETH:CRYPTO, SOL:CRYPTO"
	for _, sym := range splitSymbols(a.store.Config.CryptoSymbols) {
		a.refreshing[sym] = true
		for _, rng := range market.RangeOrder {
			a.chartPending[chartKey(sym, rng)] = true
		}
	}
	releaseAt := func(x, y int) { windowProc(hwnd, WM_LBUTTONUP, 0, uintptr(x)|uintptr(y)<<16) }
	var limits MINMAXINFO
	windowProc(hwnd, WM_GETMINMAXINFO, 0, uintptr(unsafe.Pointer(&limits)))
	if limits.MinTrackSize.X != 252 || limits.MinTrackSize.Y != 316 {
		t.Fatalf("unexpected minimum: %+v", limits.MinTrackSize)
	}
	for _, size := range [][2]int{{700, 610}, {422, 562}, {422, 561}, {421, 562}, {252, 560}, {252, 316}, {700, 610}} {
		pSetWindowPos.Call(hwnd, 0, 0, 0, uintptr(size[0]), uintptr(size[1]), SWP_NOMOVE|SWP_NOZORDER|SWP_NOACTIVATE)
		windowProc(hwnd, WM_SIZE, 0, 0)
		w, h := getClient(hwnd)
		if w != size[0] || h != size[1] {
			t.Fatalf("unexpected real client size %dx%d", w, h)
		}
		if a.cryptoEdit == 0 {
			t.Fatal("native search missing")
		}
		e, r := getRect(a.cryptoEdit), getRect(hwnd)
		paintW := w
		if cryptoDocumentHeight(w, h) > h {
			paintW -= widgetScrollbarGutter
		}
		want := cryptoEditorLayout(paintW, h)
		want.Y, want.H = centerEditTextBox(want.Y, want.H)
		if int(e.Left-r.Left) != want.X || int(e.Top-r.Top) != want.Y || int(e.Right-e.Left) != want.W {
			t.Fatalf("search editor displaced: %+v vs %+v", e, want)
		}
		if _, hidden := a.dockStatus(id); hidden {
			t.Fatal("manual resize collapsed the widget")
		}
		if cryptoUsesOriginalDetail(w, h) {
			releaseAt(145, 206) // original next watchlist page
			if a.cryptoPage != 1 {
				t.Fatal("original next-page control did not respond")
			}
			releaseAt(34, 206) // original previous page
			if a.cryptoPage != 0 {
				t.Fatal("original previous-page control did not respond")
			}
			g := marketFooter(true, w, h)
			i := len(g.ranges) - 1
			r := g.ranges[i]
			releaseAt(r.X+r.W/2, r.Y+r.H/2)
			if got := a.store.Snapshot().CryptoChartRange; got != market.RangeOrder[i] {
				t.Fatalf("original range control did not respond: %q", got)
			}
		}
		if h == 316 {
			for i := 0; i < 6; i++ {
				windowProc(hwnd, WM_MOUSEWHEEL, uintptr(0xFF88)<<16, 0)
			}
			offset := a.scrollOffsets[id]
			g := cryptoPanelLayout(paintW, h)
			if offset <= 0 || g.remove.Y+g.remove.H-offset > h {
				t.Fatalf("watchlist controls not reachable with wheel, offset %d", offset)
			}
			releaseAt(g.next.X+g.next.W/2, g.next.Y+g.next.H/2-offset)
			if a.cryptoPage != 1 {
				t.Fatal("reflow watchlist page did not respond after scroll")
			}
			releaseAt(g.prev.X+g.prev.W/2, g.prev.Y+g.prev.H/2-offset)
			if a.cryptoPage != 0 {
				t.Fatal("reflow previous watchlist page did not respond")
			}
		} else if a.scrollOffsets[id] != 0 {
			t.Fatalf("stale scroll after expanding: %d", a.scrollOffsets[id])
		}
	}
}
