//go:build windows

package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestWorkbenchOptInAndRestore(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cfg := state.Defaults()
	widget, ok := cfg.Widgets["workbench"]
	if !ok || widget.Visible || cfg.DeskEco {
		t.Fatal("workbench must start available but disabled")
	}
	path := filepath.Join(t.TempDir(), "config.json")
	a := &Application{store: &state.Store{Path: path, Config: cfg}}
	toggle, windows := workbenchControls(widget.Width)
	for _, r := range windows {
		if r.Y < toggle.Y+toggle.H || r.X < 10 || r.X+r.W > widget.Width-10 || r.Y+r.H > 306 {
			t.Fatalf("bad action geometry %+v", r)
		}
	}
	for _, want := range []bool{true, false} {
		before := a.store.Snapshot()
		a.clickWorkbench(0, widget.Width, toggle.X+2, toggle.Y+2, before)
		after, err := state.ReadJSON(path)
		if err != nil || after.DeskEco != want || a.workbench.status != "" || after.StudioStill != before.StudioStill || after.GameAutoTarget != before.GameAutoTarget {
			t.Fatalf("opt-in/restore failed want=%t got=%t err=%v status=%q", want, after.DeskEco, err, a.workbench.status)
		}
	}
	if workbenchEcoCadence <= 34 {
		t.Fatal("eco should use a lower idle cadence")
	}
	m := &comicMotion{}
	m.studio.on, m.studio.eco = true, true
	p := &Canvas{W: 400, H: 340, motion: m}
	p.trackStudioLane(pickerRect{10, 50, 82, 28}, "workbench", 0, studioInput{release: -1}, false)
	if len(m.studio.lanes) != 0 {
		t.Fatal("eco should suppress decorative button ticks")
	}
	prior := studioStyle
	defer installStudioPalette(prior)
	installStudioPalette("rain")
	p.trackFrameOrnaments("_picker")
	if len(m.studio.lanes) != 1 || m.studio.lanes[0].role != studioFrame {
		t.Fatal("eco must retain the theme's outer frame")
	}
}

func TestWorkbenchReadOnlyProbe(t *testing.T) {
	at := time.Now()
	b := workbenchProbe{}
	if !b.sample(at) || !b.ramOK || !b.diskOK || b.cpuOK {
		t.Fatalf("expected RAM/disk immediately and CPU pending: %+v", b)
	}
	if b.sample(at.Add(time.Millisecond)) {
		t.Fatal("probed too often")
	}
	time.Sleep(32 * time.Millisecond)
	if !b.sample(at.Add(workbenchSampleInterval)) {
		t.Fatal("no second sample")
	}
	if !b.cpuOK || b.cpu < 0 || b.cpu > 100 {
		t.Fatalf("unexpected CPU counter %+v", b)
	}
	if v, ok := workbenchCPU(10, 60, 20, 30, 90, 30); !ok || v != 50 {
		t.Fatalf("CPU delta got %v ready=%t", v, ok)
	}
	if _, ok := workbenchCPU(10, 60, 20, 70, 90, 30); ok {
		t.Fatal("invalid deltas must not show bogus CPU")
	}
}

func TestWorkbenchPaintTwoModes(t *testing.T) {
	out := os.Getenv("VANTORYN_FRAME_GALLERY")
	if out == "" {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldTheme, oldLang := studioStyle, uiLanguage()
	defer installStudioPalette(oldTheme)
	defer uiSetLanguage(oldLang)
	installStudioPalette("prism")
	uiSetLanguage("zh-TW")
	const w, h = 402, 420
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("no native DC")
	}
	defer pDeleteDC.Call(dc)
	var ptr unsafe.Pointer
	b := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	bm, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&b)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bm == 0 || ptr == nil {
		t.Fatal("no native bitmap")
	}
	defer pDeleteObject.Call(bm)
	old, _, _ := pSelectObject.Call(dc, bm)
	defer pSelectObject.Call(dc, old)
	raw := unsafe.Slice((*uint32)(ptr), w*h)
	p := &Canvas{HDC: dc, W: w, H: h}
	c := state.Defaults()
	c.ComicTheme, c.ComicBackdrop = "prism", "match"
	a := &Application{store: &state.Store{Config: c}}
	now := time.Now()
	a.workbench.sample(now)
	time.Sleep(35 * time.Millisecond)
	a.workbench.sample(now.Add(workbenchSampleInterval))
	im := image.NewRGBA(image.Rect(0, 0, w*2+12, h))
	for i := 0; i < 2; i++ {
		a.store.Config.DeskEco = i == 1
		a.paintWidget(p, "workbench")
		gdi32.NewProc("GdiFlush").Call()
		for j, v := range raw {
			im.SetRGBA(j%w+i*(w+12), j/w, color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255})
		}
	}
	saveRailPNG(t, filepath.Join(out, "Workbench.png"), im)
}

func TestWorkbenchHorizontalSwitchGeometry(t *testing.T) {
	for _, w := range []int{340, 402, 720} {
		eco, actions := workbenchControls(w)
		focus := workbenchFocusControl(w)
		if eco.Y != focus.Y || eco.W <= 2*eco.H || eco.X+eco.W >= focus.X {
			t.Fatalf("invalid mode switches: %+v %+v", eco, focus)
		}
		right := actions[0].X + actions[0].W
		for i, hit := range actions {
			row := workbenchActionRow(w, i)
			if hit.W <= 2*hit.H || hit.X-row.X < row.W/2 || hit.X+hit.W != right ||
				hit.Y <= row.Y || hit.Y+hit.H >= row.Y+row.H || hit.Y+hit.H >= 306 {
				t.Fatalf("%dpx row %d: hitbox %+v outside its control column %+v", w, i, hit, row)
			}
		}
		if actions[1].W <= actions[0].W || actions[2].W != actions[0].W || actions[3].W != actions[0].W {
			t.Fatalf("storage must remain a separate command: %+v", actions)
		}
	}
}
