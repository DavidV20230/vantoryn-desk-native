//go:build windows

package main

import (
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

var contextProbeOnce sync.Once
var contextProbeErr error
var contextProbeEnd = user32.NewProc("EndMenu")
var contextProbe *contextMenuProbe

type contextMenuProbe struct {
	labels map[string]bool
	paints int
}

func contextProbeProc(hwnd, msg, w, l uintptr) uintptr {
	if contextProbe != nil && l != 0 {
		switch msg {
		case themedMeasure:
			m := (*popupMeasureItem)(unsafe.Pointer(l))
			if row, ok := popupRows[m.data]; ok && m.kind == 1 {
				contextProbe.labels[row.label] = true
			}
		case themedDraw:
			d := (*popupDrawItem)(unsafe.Pointer(l))
			if _, ok := popupRows[d.data]; ok && d.kind == 1 {
				contextProbe.paints++
			}
		}
	}
	if msg == WM_TIMER && w == 14423 {
		contextProbeEnd.Call()
		return 0
	}
	return windowProc(hwnd, msg, w, l)
}
func TestC123RealContextMenuFrames(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const class = "VantorynContextMenuQA123"
	contextProbeOnce.Do(func() { contextProbeErr = winClass(class, syscall.NewCallback(contextProbeProc)) })
	if contextProbeErr != nil {
		t.Fatal(contextProbeErr)
	}
	h := makeWindow(class, "Vantoryn Context QA", -2000, -1000, 120, 60, WS_EX_TOOLWINDOW, WS_POPUP, 0)
	if h == 0 {
		t.Fatal("menu owner could not be created")
	}
	defer pDestroyWindow.Call(h)
	c := &contextMenuProbe{labels: map[string]bool{}}
	contextProbe = c
	defer func() { contextProbe = nil }()
	m, _, _ := pCreatePopupMenu.Call()
	sub, _, _ := pCreatePopupMenu.Call()
	if m == 0 || sub == 0 {
		t.Fatal("native menu was not created")
	}
	defer pDestroyMenu.Call(m)
	pAppendMenu.Call(sub, MF_STRING, 8, uintptr(unsafe.Pointer(str("感謝你的茶"))))
	pAppendMenu.Call(m, MF_STRING|8, 1, uintptr(unsafe.Pointer(str("Daily mode"))))
	pAppendMenu.Call(m, 0x10, sub, uintptr(unsafe.Pointer(str("Choose animation"))))
	pAppendMenu.Call(m, 0x800, 0, 0)
	pAppendMenu.Call(m, MF_STRING, 6, uintptr(unsafe.Pointer(str("關閉桌面咪咪"))))
	if id, _, _ := pSetTimer.Call(h, 14423, 240, 0); id == 0 {
		t.Fatal("safety timer unavailable")
	}
	defer pKillTimer.Call(h, 14423)
	before := time.Now()
	themedPopup(m, TPM_RETURNCMD|TPM_RIGHTBUTTON, POINT{24, 24}, h, "mimi")
	if time.Since(before) > time.Second {
		t.Fatal("popup did not close promptly")
	}
	if !c.labels["Daily mode"] || !c.labels["Choose animation"] || !c.labels["關閉桌面咪咪"] || c.paints < 3 || len(popupRows) != 0 {
		t.Fatalf("native menu missing measurements/paint/cleanup: %+v, rows left %d", c, len(popupRows))
	}
}

func TestC123ContextArtVariesAndPreservesContrast(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	restore := studioStyle
	defer installStudioPalette(restore)
	buffer, dst := openFrameAtlas(0, 330, 38)
	if dst == nil {
		t.Fatal("DIB unavailable")
	}
	defer buffer.clear()
	draw := func(theme, tool string) [2]uint64 {
		installStudioPalette(theme)
		clear(dst)
		popupRow{label: "Action / 詳細", tool: tool, theme: theme, unit: 96, first: true}.draw(&popupDrawItem{flags: 1, dc: buffer.dc, rect: RECT{0, 0, 330, 38}})
		var a, b uint64
		for i, p := range dst {
			if i%330 < 34 {
				a = a*131 + uint64(p)
			}
			b = b*131 + uint64(p)
		}
		return [2]uint64{a, b}
	}
	if a, b := draw("music", "weather"), draw("music", "stocks"); a[0] == b[0] {
		t.Fatal("tools share accent and glyph")
	}
	all := map[uint64]string{}
	for theme := range frameAnchors {
		key := draw(theme, "gaming")[1]
		if other := all[key]; other != "" {
			t.Fatalf("%s renders identically to %s", theme, other)
		}
		all[key] = theme
	}
}

func TestC123MimiAmbientPacing(t *testing.T) {
	if d := mimiWalkInterval(mimiClassic, 0); d < 60*time.Second || d > 75*time.Second {
		t.Fatal(d)
	}
	if d := mimiWalkInterval(mimiPlayful, 0); d < 45*time.Second || d >= mimiWalkInterval(mimiClassic, 0) {
		t.Fatal(d)
	}
	for i := 0; i < 16; i++ {
		if d := mimiIdleGap(i, mimiClassic); d < 2500*time.Millisecond || d > 4800*time.Millisecond {
			t.Fatal(d)
		}
	}
	if mimiIdleClip(4, true) != "yes" || mimiIdleClip(4, false) != "catIdle" {
		t.Fatal("idle slots must match the current form")
	}
}

var petPopupCloseTimer = syscall.NewCallback(func(_, _, _, _ uintptr) uintptr {
	contextProbeEnd.Call()
	return 0
})
