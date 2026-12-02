//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

type youtubeQANavigation struct {
	vtbl   *webCOMVTable
	done   bool
	ok     int32
	status int32
}

var youtubeQANavIID = webGUID{0xd33a35bf, 0x1c49, 0x4f98, [8]byte{0x93, 0xab, 0x00, 0x6e, 0x05, 0x33, 0xfe, 0x1c}}

func youtubeQAQuery(self, iid, out uintptr) uintptr {
	if self == 0 || iid == 0 || out == 0 {
		return 0x80004003
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	match := (*webGUID)(unsafe.Pointer(iid))
	if *match == iidIUnknown || *match == youtubeQANavIID {
		*(*uintptr)(unsafe.Pointer(out)) = self
		return 0
	}
	return 0x80004002
}
func youtubeQARef(self uintptr) uintptr { return 1 }
func youtubeQACompleted(self, sender, args uintptr) uintptr {
	h := (*youtubeQANavigation)(unsafe.Pointer(self))
	comWebCall(args, 3, uintptr(unsafe.Pointer(&h.ok)))
	if h.ok == 0 {
		comWebCall(args, 4, uintptr(unsafe.Pointer(&h.status)))
		if h.status == 14 {
			return 0
		}
	}
	h.done = true
	return 0
}
func youtubeQAPump(limit time.Duration, success func() bool) bool {
	peek := user32.NewProc("PeekMessageW")
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		var msg MSG
		for i := 0; i < 64; i++ {
			m, _, _ := peek.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1)
			if m == 0 {
				break
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			pDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		}
		if success() {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

// This optional test loads public pages into an offscreen window and a fresh
// temporary web profile. No desktop interaction or account access is needed.
func TestYouTubeLiveWebViewIsolated(t *testing.T) {
	path := os.Getenv("VD_QA_YOUTUBE_LOADER")
	if path == "" {
		t.Skip("external public service probe is opt-in")
	}
	profile, err := os.MkdirTemp("", "Vantoryn-YouTube-QA-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		for i := 0; i < 10; i++ {
			if err := os.RemoveAll(profile); err == nil {
				return
			}
			time.Sleep(300 * time.Millisecond)
		}
		t.Log("temporary test profile still locked by WebView2 process shutdown")
	}()
	t.Setenv("LOCALAPPDATA", profile)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cleanup, e := initializeWebCOM()
	if e != nil {
		t.Fatal(e)
	}
	defer cleanup()
	h := makeWindow("STATIC", "Vantoryn YouTube QA", -8500, -8500, 724, 500, 0, WS_POPUP, 0)
	if h == 0 {
		t.Fatal("HWND")
	}
	defer pDestroyWindow.Call(h)
	dll, e := syscall.LoadDLL(path)
	if e != nil {
		t.Fatal(e)
	}
	cfg := state.Defaults()
	id := state.YouTubeWidgetID
	a := &Application{store: &state.Store{Config: cfg}, handles: map[string]uintptr{id: h}, windows: map[uintptr]string{h: id}, webViews: map[string]*embeddedWebView{}, webLoader: dll}
	defer func() { a.closeAllWebViews(); youtubeQAPump(1800*time.Millisecond, func() bool { return false }) }()
	a.startEmbeddedWebView(id)
	if !youtubeQAPump(15*time.Second, func() bool { return a.webViews[id].core != 0 || a.webViews[id].errorText != "" }) {
		t.Fatal("WebView2 timed out")
	}
	youtubeQAPump(500*time.Millisecond, func() bool { return false })
	v := a.webViews[id]
	if v.core == 0 {
		t.Fatal(v.errorText)
	}
	if !youtubeQAPump(22*time.Second, func() bool { return v.youtubePageReady || v.errorText != "" }) || !v.youtubePageReady || v.errorText != "" {
		t.Fatalf("official page failed: %s", v.errorText)
	}
	if !v.youtubePopupRegistered || v.youtubeMapped {
		t.Fatal("official site must use protected website view, not the player shell")
	}
	details := youtubeQAEval(t, v.core, "[location.origin,document.title]")
	if !strings.Contains(details, "https://www.youtube.com") || !strings.Contains(details, "YouTube") {
		t.Fatalf("unexpected official page: %s", details)
	}
	t.Log("Official page: " + details)
	for _, sz := range [][2]int{{724, 500}, {380, 315}, {920, 680}} {
		pSetWindowPos.Call(h, 0, 0, 0, uintptr(sz[0]), uintptr(sz[1]), 0x16)
		a.resizeEmbeddedWebView(id)
		expected, valid := webViewportBounds(sz[0], sz[1])
		var b RECT
		if hr := comWebCall(v.controller, 5, uintptr(unsafe.Pointer(&b))); webFailed(hr) || !valid || b.Left != 0 || b.Top != 0 || int(b.Right) != expected.Right-expected.Left || int(b.Bottom) != expected.Bottom-expected.Top || v.clipBounds.Right != int32(expected.Right) {
			t.Fatalf("%v incorrect embedded bounds: %+v", sz, b)
		}
		t.Logf("%v embedded bounds: %+v", sz, b)
	}
	last := v.youtubePopupBlocked
	// Default WebView2 script opening should raise NewWindowRequested if enabled.
	_ = youtubeQAEval(t, v.core, "(window.open('https://www.youtube.com/','_blank'), true)")
	if !youtubeQAPump(2*time.Second, func() bool { return v.youtubePopupBlocked > last }) {
		t.Fatal("popup cancellation was not observed")
	}
	t.Log("External popup was blocked")
	// Exercise a long page through the same native WebView host. Use a local
	// fixture so scroll geometry is reproducible without a login or network.
	v.youtubePageReady = false
	doc := "<!doctype html><html><body style='margin:0'><div style='height:5000px;background:linear-gradient(#4d749f,#d9985d)'></div></body></html>"
	if hr := comWebCall(v.core, 6, uintptr(unsafe.Pointer(str(doc)))); webFailed(hr) {
		t.Fatal(hresultString(hr))
	}
	if !youtubeQAPump(5*time.Second, func() bool { return v.youtubePageReady }) {
		t.Fatal("local web fixture did not load")
	}
	stable := v.hostBounds
	for _, y := range []int{0, 120, 350, 710, 1300, 2200, 3600, 100, 0} {
		script := fmt.Sprintf("window.scrollTo(0,%d); window.scrollY", y)
		if actual := youtubeQAEval(t, v.core, script); actual != strconv.Itoa(y) {
			t.Fatalf("Scroll want %d, got %s", y, actual)
		}
		a.resizeEmbeddedWebView(id)
		if v.hostBounds != stable || !v.hostVisible {
			t.Fatal("scroll changed the host frame or visibility")
		}
	}
	t.Log("Long web page scrolling and host geometry verified")
	oldApp := app
	app = a
	defer func() { app = oldApp }()
	windowProc(h, WM_ENTERSIZEMOVE, 0, 0)
	for i, w := range []int{925, 945, 975, 1000, 1040, 1055, 1015, 960, 875, 815, 735, 650, 560, 475, 405, 390, 420, 520, 620, 740, 850, 920, 980} {
		x := -8500
		if i >= 11 {
			x += 980 - w
		} // left edge held opposite right edge
		pSetWindowPos.Call(h, 0, signed(x), signed(-8500), uintptr(w), 680, 0x114)
		windowProc(h, WM_SIZE, 0, 0)
		youtubeQAPump(12*time.Millisecond, func() bool { return false })
		if !v.hostVisible || v.hostBounds != stable || v.clipBounds.Right != int32(w-webViewMargin) {
			t.Fatalf("drag %d: paint changed page layout/visibility or left a stale clip: %+v %+v", i, v.hostBounds, v.clipBounds)
		}
	}
	windowProc(h, WM_EXITSIZEMOVE, 0, 0)
	if v.hostBounds.Right != 980-2*webViewMargin || v.hostBounds == stable {
		t.Fatalf("page did not reflow to the last size when drag finished: %+v", v.hostBounds)
	}
	t.Log("23 left/right width changes held browser layout steady, then reflowed at release")
}

type youtubeQAScript struct {
	vtbl   *webCOMVTable
	done   bool
	result string
}

var youtubeQAScriptIID = webGUID{0x49511172, 0xcc67, 0x4bca, [8]byte{0x99, 0x23, 0x13, 0x71, 0x12, 0xf4, 0xc4, 0xcc}}

func youtubeQAScriptQuery(self, iid, out uintptr) uintptr {
	if self == 0 || iid == 0 || out == 0 {
		return 0x80004003
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	if given := *(*webGUID)(unsafe.Pointer(iid)); given != iidIUnknown && given != youtubeQAScriptIID {
		return 0x80004002
	}
	*(*uintptr)(unsafe.Pointer(out)) = self
	return 0
}
func youtubeQAScriptDone(self, hr, result uintptr) uintptr {
	h := (*youtubeQAScript)(unsafe.Pointer(self))
	h.done = true
	if !webFailed(hr) && result != 0 {
		var s []uint16
		for i := uintptr(0); i < 8192; i++ {
			c := *(*uint16)(unsafe.Pointer(result + i*2))
			if c == 0 {
				break
			}
			s = append(s, c)
		}
		h.result = syscall.UTF16ToString(s)
	}
	return 0
}
func youtubeQAEval(t *testing.T, core uintptr, query string) string {
	t.Helper()
	tbl := webCOMVTable{syscall.NewCallback(youtubeQAScriptQuery), syscall.NewCallback(youtubeQARef), syscall.NewCallback(youtubeQARef), syscall.NewCallback(youtubeQAScriptDone)}
	eval := &youtubeQAScript{vtbl: &tbl}
	defer runtime.KeepAlive(eval)
	if hr := comWebCall(core, 29, uintptr(unsafe.Pointer(str(query))), uintptr(unsafe.Pointer(eval))); webFailed(hr) {
		t.Fatal(hresultString(hr))
	}
	if !youtubeQAPump(4*time.Second, func() bool { return eval.done }) {
		t.Fatal("script observation timed out")
	}
	return eval.result
}
