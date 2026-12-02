//go:build windows

package main

import (
	"fmt"
	"image"
	"image/color"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var pGetCollapsedQARgn = user32.NewProc("GetWindowRgn")
var pCollapsedInRgn = gdi32.NewProc("PtInRegion")

func TestCollapsedThemeShapeNativeWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	prior, priorTheme := app, studioStyle
	c := state.Defaults()
	id, err := c.AddWebsiteWithIcon("Test web", "https://example.com", "music")
	if err != nil {
		t.Fatal(err)
	}
	a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: c}, handles: map[string]uintptr{}, windows: map[uintptr]string{}, edge: map[string]*edgeState{}, scrollOffsets: map[string]int{}}
	app = a
	defer func() { a.refreshStudioPalette(priorTheme); app = prior }()
	const class = "VantorynTinyShapesQA103"
	if err := winClass(class, syscall.NewCallback(windowProc)); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"system", id} {
		const w, h = 350, 220
		// Hidden QA windows: no pointer movement, focus changes or WebView.
		hwnd := makeWindow(class, "Vantoryn dock shape QA", 150, 180, w, h, 0, WS_POPUP, 0)
		if hwnd == 0 {
			t.Fatal("could not create actual dock test HWND")
		}
		defer pDestroyWindow.Call(hwnd)
		a.handles[target], a.windows[hwnd] = hwnd, target
		a.edge[target] = &edgeState{side: "left", expanded: true, normalX: 150, normalY: 180, normalW: w, normalH: h}
		a.collapseDock(target)
		read, _, _ := pCreateRectRgn.Call(0, 0, 1, 1)
		if read == 0 {
			t.Fatal("no empty test region")
		}
		defer pDeleteObject.Call(read)
		seen := map[[edgeTabH]uint64]string{}
		for _, theme := range studioThemes {
			// Theme changes must update already-collapsed HWNDs without a reopen.
			a.refreshStudioPalette(theme.key)
			outline, ok := collapsedTabArt[theme.key]
			if !ok {
				t.Fatalf("missing artwork for %s", theme.key)
			}
			if shared := seen[outline.outline]; shared != "" {
				t.Fatalf("%s has same collapsed shape as %s", theme.key, shared)
			}
			seen[outline.outline] = theme.key
			rect := getRect(hwnd)
			if rect.Right-rect.Left != edgeTabW || rect.Bottom-rect.Top != edgeTabH {
				t.Fatalf("%s changed dock geometry: %+v", theme.key, rect)
			}
			if rk, _, _ := pGetCollapsedQARgn.Call(hwnd, read); rk != 3 {
				t.Fatalf("%s native HWND not complex region (%d)", theme.key, rk)
			}
			area := 0
			for y := 0; y < edgeTabH; y++ {
				area += bits.OnesCount64(outline.outline[y])
				for x := 0; x < edgeTabW; x++ {
					want := collapsedTabHit(theme.key, x, y)
					has, _, _ := pCollapsedInRgn.Call(read, uintptr(x), uintptr(y))
					if (has != 0) != want {
						t.Fatalf("%s native shape disagrees at %d,%d", theme.key, x, y)
					}
				}
			}
			if area < 700 || area > 1380 || !collapsedTabHit(theme.key, 19, 19) {
				t.Fatalf("%s collapsed area not usable: %d", theme.key, area)
			}
			clientHit := func(x, y int) uintptr {
				return windowProc(hwnd, WM_NCHITTEST, 0, mouseDragParam(rect.Left+int32(x), rect.Top+int32(y)))
			}
			if clientHit(0, 0) != signed(-1) || clientHit(19, 19) != HTCLIENT {
				t.Fatalf("%s invisible corners receive clicks or center not clickable", theme.key)
			}
			windowProc(hwnd, WM_LBUTTONUP, 0, mouseDragParam(0, 0))
			if _, collapsed := a.dockStatus(target); !collapsed {
				t.Fatalf("%s invisible corner restored the widget", theme.key)
			}
			windowProc(hwnd, WM_LBUTTONUP, 0, mouseDragParam(19, 19))
			restored := getRect(hwnd)
			if restored.Right-restored.Left != w || restored.Bottom-restored.Top != h {
				t.Fatalf("%s failed actual click restore: %+v", theme.key, restored)
			}
			if rk, _, _ := pGetCollapsedQARgn.Call(hwnd, read); rk == 0 {
				t.Fatalf("%s restored window lost mask", theme.key)
			}
			if middle, _, _ := pCollapsedInRgn.Call(read, uintptr(w-40), uintptr(h-30)); middle == 0 {
				t.Fatalf("%s stale 38px mask on expanded widget", theme.key)
			}
			a.collapseDock(target)
		}
	}
}

func TestCollapsedThemeShapePaint(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldTheme := studioStyle
	defer installStudioPalette(oldTheme)
	const w, h = 40, 40
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("no test device")
	}
	defer pDeleteDC.Call(dc)
	var ptr unsafe.Pointer
	bmi := bitmapInfo{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	bm, _, _ := pWallpaperDIB.Call(dc, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bm == 0 || ptr == nil {
		t.Fatal("no test bitmap")
	}
	defer pDeleteObject.Call(bm)
	old, _, _ := pSelectObject.Call(dc, bm)
	defer pSelectObject.Call(dc, old)
	data := unsafe.Slice((*uint32)(ptr), w*h)
	p := &Canvas{HDC: dc, W: w, H: h}
	c := state.Defaults()
	paper := dRGB(114, 133, 160)
	const cols, tW, tH = 5, 186, 125
	sheet := image.NewRGBA(image.Rect(0, 0, cols*tW, 4*tH))
	for y := 0; y < sheet.Rect.Dy(); y++ {
		for x := 0; x < sheet.Rect.Dx(); x++ {
			shade := uint8(22)
			if (x/16+y/16)%2 == 0 {
				shade = 26
			}
			sheet.SetRGBA(x, y, color.RGBA{shade, shade + 4, shade + 12, 255})
		}
	}
	// Production icon for each theme, all real glyphs' corners checked; keep
	// an actual pixel montage of representative collapsed tools at 2x.
	example := []string{"system", "weather", "clock", "note", "workbench"}
	for i, theme := range studioThemes {
		installStudioPalette(theme.key)
		var captured [w * h]uint32
		for id := range iconNames {
			p.tool = widgetDesign(id)
			p.fill(0, 0, w, h, paper)
			gdiIconFlush.Call()
			background := data[39*w+39] & 0xffffff
			drawCollapsedIcon(p, c, id)
			gdiIconFlush.Call()
			painted := 0
			for y := 0; y < edgeTabH; y++ {
				for x := 0; x < edgeTabW; x++ {
					v := data[y*w+x] & 0xffffff
					on := collapsedTabHit(theme.key, x, y)
					if (v != background) != on {
						t.Fatalf("%s %s painted mask disagrees at %d,%d (pixel %x, backdrop %x)", theme.key, id, x, y, v, background)
					}
					if on && x >= 11 && x <= 26 && y >= 11 && y <= 26 {
						painted++
					}
				}
			}
			if painted < 240 {
				t.Fatal(fmt.Sprintf("%s %s phone-size mark area too narrow (%d)", theme.key, id, painted))
			}
			if id == example[i%len(example)] {
				copy(captured[:], data)
			}
		}
		dx, dy := i%cols*tW+tW/2-38, i/cols*tH+14
		for y := 0; y < edgeTabH; y++ {
			for x := 0; x < edgeTabW; x++ {
				if !collapsedTabHit(theme.key, x, y) {
					continue
				}
				v := captured[y*w+x]
				c := color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255}
				for j := 0; j < 2; j++ {
					for k := 0; k < 2; k++ {
						sheet.SetRGBA(dx+2*x+k, dy+2*y+j, c)
					}
				}
			}
		}
	}
	if out := os.Getenv("VANTORYN_FRAME_GALLERY"); out != "" {
		saveRailPNG(t, filepath.Join(out, "CollapsedThemeTabs.png"), sheet)
	}
}
