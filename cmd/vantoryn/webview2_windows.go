//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// WebView2 is hosted as a *child of its widget's HWND*. Its bounds are always
// derived from the parent client size: it cannot move as an independent overlay.
// COM calls are made on the same STA thread that owns the Win32 message pump.
type embeddedWebView struct {
	clipHost               uintptr
	clipBounds             RECT
	clipShown              bool
	hostBounds             RECT
	boundsSet              bool
	hostVisible            bool
	hostVisibleSet         bool
	hwnd                   uintptr
	controller             uintptr
	core                   uintptr
	url                    string
	loading                bool
	initializing           bool
	errorText              string
	youtubeNavRegistered   bool
	youtubeNavToken        int64
	youtubePopupToken      int64
	youtubePopupRegistered bool
	youtubePopupBlocked    uint32
	permissionToken        int64
	permissionRegistered   bool
	youtubeNavError        int32
	youtubeMapped          bool
	youtubePageReady       bool
	youtubePageShown       bool
}

type webGUID struct {
	d1 uint32
	d2 uint16
	d3 uint16
	d4 [8]byte
}

var iidIUnknown = webGUID{0, 0, 0, [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
var iidEnvHandler = webGUID{0x4e8a3389, 0xc9d8, 0x4bd2, [8]byte{0xb6, 0xb5, 0x12, 0x4f, 0xee, 0x6c, 0xc1, 0x4d}}
var iidControllerHandler = webGUID{0x6c4819f3, 0xc9b7, 0x4260, [8]byte{0x81, 0x27, 0xc9, 0xf5, 0xbd, 0xe7, 0xf6, 0x8c}}

type webCOMVTable struct{ QueryInterface, AddRef, Release, Invoke uintptr }
type webCOMHandler struct {
	vtbl   *webCOMVTable
	refs   int32
	owner  *Application
	kind   string
	widget string
}

var webHandlerVTbl webCOMVTable

// The Win32 message pump must be an STA before WebView2 is initialized.
// It is called after runtime.LockOSThread in main and released at exit.
var ole32 = syscall.NewLazyDLL("ole32.dll")
var coInitEx = ole32.NewProc("CoInitializeEx")
var coUninit = ole32.NewProc("CoUninitialize")

func initializeWebCOM() (func(), error) {
	hr, _, _ := coInitEx.Call(0, 2) // COINIT_APARTMENTTHREADED
	if webFailed(hr) {
		return nil, fmt.Errorf("CoInitializeEx: %s", hresultString(hr))
	}
	return func() { coUninit.Call() }, nil
}

func init() {
	webHandlerVTbl = webCOMVTable{
		QueryInterface: syscall.NewCallback(webQueryInterface),
		AddRef:         syscall.NewCallback(webAddRef),
		Release:        syscall.NewCallback(webRelease),
		Invoke:         syscall.NewCallback(webInvoke),
	}
}
func guidMatches(a, b *webGUID) bool { return *a == *b }
func webQueryInterface(self, iid, out uintptr) uintptr {
	if self == 0 || out == 0 || iid == 0 {
		return 0x80004003
	} // E_POINTER
	h := (*webCOMHandler)(unsafe.Pointer(self))
	expected := &iidEnvHandler
	switch h.kind {
	case "controller":
		expected = &iidControllerHandler
	case "youtube-navigation":
		expected = &youtubeNavigationIID
	case "youtube-popup":
		expected = &youtubePopupIID
	case "permission":
		expected = &webPermissionRequestedIID
	}
	given := (*webGUID)(unsafe.Pointer(iid))
	*(*uintptr)(unsafe.Pointer(out)) = 0
	if guidMatches(given, &iidIUnknown) || guidMatches(given, expected) {
		*(*uintptr)(unsafe.Pointer(out)) = self
		return webAddRef(self) & 0 // S_OK, with ref added
	}
	return 0x80004002 // E_NOINTERFACE
}
func webAddRef(self uintptr) uintptr {
	return uintptr(atomic.AddInt32(&(*webCOMHandler)(unsafe.Pointer(self)).refs, 1))
}
func webRelease(self uintptr) uintptr {
	r := atomic.AddInt32(&(*webCOMHandler)(unsafe.Pointer(self)).refs, -1)
	if r < 0 {
		return 0
	}
	// Callback objects are retained on Application.webCOMHandlers until shutdown
	// even after COM releases them, so Go never frees a pointer still in use.
	return uintptr(r)
}
func webInvoke(self, hr, result uintptr) uintptr {
	h := (*webCOMHandler)(unsafe.Pointer(self))
	if h == nil || h.owner == nil {
		return 0
	}
	switch h.kind {
	case "environment":
		h.owner.onWebEnvironment(hr, result)
	case "youtube-navigation":
		h.owner.onYouTubeNavigation(h.widget, hr, result) // sender and event args
	case "youtube-popup":
		return h.owner.blockYouTubePopup(h.widget, hr, result)
	case "permission":
		return enforceWebDevicePermission(result)
	default:
		h.owner.onWebController(h.widget, hr, result)
	}
	return 0 // S_OK
}
func (a *Application) newWebHandler(kind, widget string) *webCOMHandler {
	h := &webCOMHandler{vtbl: &webHandlerVTbl, refs: 1, owner: a, kind: kind, widget: widget}
	a.webCOMHandlers = append(a.webCOMHandlers, h)
	return h
}
func comWebCall(obj uintptr, index int, args ...uintptr) uintptr {
	if obj == 0 {
		return 0x80004003
	}
	vtable := *(*uintptr)(unsafe.Pointer(obj))
	proc := *(*uintptr)(unsafe.Pointer(vtable + uintptr(index)*unsafe.Sizeof(uintptr(0))))
	parameters := append([]uintptr{obj}, args...)
	result, _, _ := syscall.SyscallN(proc, parameters...)
	return result
}
func webFailed(hr uintptr) bool       { return uint32(hr)&0x80000000 != 0 }
func hresultString(hr uintptr) string { return fmt.Sprintf("HRESULT 0x%08X", uint32(hr)) }

func (a *Application) setWebError(id, txt string) {
	if v := a.webViews[id]; v != nil {
		v.loading = false
		v.errorText = txt
		if v.controller != 0 {
			// Never leave an opaque blank browser over an actionable error.
			v.setHostVisible(false)
		}
	}
	if hwnd := a.handles[id]; hwnd != 0 {
		invalidate(hwnd)
	}
}
func (a *Application) findWebLoader() (*syscall.DLL, error) {
	if a.webLoader != nil {
		return a.webLoader, nil
	}
	locations := []string{}
	if exe, err := os.Executable(); err == nil {
		locations = append([]string{filepath.Join(filepath.Dir(exe), "WebView2Loader.dll")}, locations...)
	}
	if cache, err := webLoaderCachePath(); err == nil {
		locations = append(locations, cache)
	}
	var last error
	for _, path := range locations {
		dll, err := syscall.LoadDLL(path)
		if err != nil {
			last = err
			continue
		}
		if _, err = dll.FindProc("CreateCoreWebView2EnvironmentWithOptions"); err == nil {
			a.webLoader = dll
			return dll, nil
		}
		_ = dll.Release()
		last = err
	}
	return nil, fmt.Errorf("缺少 WebView2Loader.dll：%w", last)
}
func webLoaderCachePath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "VantorynDesk", "WebView2Loader.dll"), nil
}
func (a *Application) startEmbeddedWebView(id string) {
	if !state.IsWebID(id) {
		return
	}
	hwnd := a.handles[id]
	if hwnd == 0 {
		return
	}
	cfg := a.store.Snapshot()
	entry := cfg.Website(id)
	v := a.webViews[id]
	if v == nil {
		address := entry.URL
		if id == state.YouTubeWidgetID {
			address = "https://www.youtube.com/"
		}
		if a.webViews == nil {
			a.webViews = make(map[string]*embeddedWebView)
		}
		v = &embeddedWebView{hwnd: hwnd, url: address}
		a.webViews[id] = v
	}
	if v.controller != 0 {
		a.resizeEmbeddedWebView(id)
		return
	}
	if a.webEnv != 0 {
		a.createWebController(id)
		return
	}
	if a.webEnvInit {
		v.loading = true
		return
	}
	dll, err := a.findWebLoader()
	if err != nil {
		a.setWebError(id, "缺少 WebView2 元件，點擊安裝")
		return
	}
	proc, err := dll.FindProc("CreateCoreWebView2EnvironmentWithOptions")
	if err != nil {
		a.setWebError(id, "WebView2 元件無法載入")
		return
	}
	a.webEnvInit = true
	v.loading = true
	h := a.newWebHandler("environment", "")
	cacheDir, _ := os.UserCacheDir()
	userData := filepath.Join(cacheDir, "VantorynDesk", "WebView2Profile")
	_ = os.MkdirAll(userData, 0700)
	hr, _, _ := proc.Call(0, uintptr(unsafe.Pointer(str(userData))), 0, uintptr(unsafe.Pointer(h)))
	if webFailed(hr) {
		a.webEnvInit = false
		a.setWebError(id, "無法啟動 WebView2："+hresultString(hr))
	}
}
func (a *Application) onWebEnvironment(hr, environment uintptr) {
	if webFailed(hr) || environment == 0 {
		a.webEnvInit = false
		a.webEnvError = "WebView2 Runtime 尚未就緒：" + hresultString(hr)
		for id := range a.webViews {
			a.setWebError(id, a.webEnvError)
		}
		return
	}
	// COM callback owns only a temporary reference. Retain one explicitly.
	comWebCall(environment, 1)
	a.webEnv = environment
	a.webEnvInit = false
	a.webEnvError = ""
	for id := range a.webViews {
		a.createWebController(id)
	}
}
func (a *Application) createWebController(id string) {
	v := a.webViews[id]
	if v == nil || v.hwnd == 0 || v.controller != 0 || v.loading && a.webEnv == 0 {
		return
	}
	if a.webEnv == 0 {
		return
	}
	if v.initializing {
		return
	}
	if v.clipHost == 0 {
		v.clipHost = createWebClipHost(v.hwnd)
		if v.clipHost == 0 {
			a.setWebError(id, "無法開啟網站工具視窗")
			return
		}
	}
	v.initializing = true
	v.loading = true
	h := a.newWebHandler("controller", id)
	hr := comWebCall(a.webEnv, 3, v.clipHost, uintptr(unsafe.Pointer(h)))
	if webFailed(hr) {
		v.initializing = false
		a.setWebError(id, "內嵌瀏覽器初始化失敗："+hresultString(hr))
	}
}
func (a *Application) onWebController(id string, hr, controller uintptr) {
	v := a.webViews[id]
	if v == nil || a.handles[id] == 0 {
		if controller != 0 {
			comWebCall(controller, 24)
		}
		return
	}
	if v != nil {
		v.initializing = false
	}
	if webFailed(hr) || controller == 0 {
		a.setWebError(id, "無法開啟網站工具："+hresultString(hr))
		return
	}
	// Retain the controller for the entire lifetime of its native parent.
	comWebCall(controller, 1)
	v.controller = controller
	var core uintptr
	if ret := comWebCall(controller, 25, uintptr(unsafe.Pointer(&core))); webFailed(ret) || core == 0 {
		comWebCall(v.controller, 24)
		comWebCall(v.controller, 2)
		v.controller = 0
		a.setWebError(id, "WebView2 內容初始化失敗："+hresultString(ret))
		return
	}
	v.core = core // get_CoreWebView2 returns an owned COM reference
	// Do not navigate any hosted content unless the embedded permission
	// guard is installed. The native open-in-browser action stays available.
	if ret := a.installWebDevicePermissionGuard(id, v); webFailed(ret) {
		comWebCall(v.core, 2)
		v.core = 0
		comWebCall(v.controller, 24)
		comWebCall(v.controller, 2)
		v.controller = 0
		a.setWebError(id, uiPick("無法啟用內嵌網頁權限保護，請改用瀏覽器開啟。", "无法启用嵌入网页权限保护，请改用浏览器打开。", "Embedded permission protection could not start. Open this page in your browser instead.", "埋め込みページの権限保護を開始できません。ブラウザーで開いてください。"))
		return
	}
	if a.store.Snapshot().IsYouTubeWidget(id) {
		popup := a.newWebHandler("youtube-popup", id)
		if ret := comWebCall(core, 44, uintptr(unsafe.Pointer(popup)), uintptr(unsafe.Pointer(&v.youtubePopupToken))); webFailed(ret) {
			a.setWebError(id, "無法啟用 YouTube 彈出視窗保護")
			return
		}
		v.youtubePopupRegistered = true
		nav := a.newWebHandler("youtube-navigation", id)
		v.youtubeNavRegistered = !webFailed(comWebCall(core, 15, uintptr(unsafe.Pointer(nav)), uintptr(unsafe.Pointer(&v.youtubeNavToken))))
	}
	v.loading = false
	v.errorText = ""
	a.resizeEmbeddedWebView(id)
	dest := str(v.url)
	if ret := comWebCall(core, 5, uintptr(unsafe.Pointer(dest))); webFailed(ret) {
		a.setWebError(id, "載入網址失敗："+hresultString(ret))
	}
	invalidate(v.hwnd)
}
func (a *Application) resizeEmbeddedWebView(id string) {
	v := a.webViews[id]
	if v == nil || v.controller == 0 || v.hwnd == 0 {
		return
	}
	w, h := getClient(v.hwnd)
	cfg := a.store.Snapshot().Widgets[id]
	_, collapsed := a.dockStatus(id)
	visible := !compactVisualMode(cfg.Compact, h) && !collapsed && h > webViewTop+webViewMinimumHeight && v.errorText == ""
	if !visible {
		v.setHostVisible(false)
		return
	}
	viewport, valid := webViewportBounds(w, h)
	if !valid {
		v.setHostVisible(false)
		return
	}
	frame := RECT{Left: int32(viewport.Left), Top: int32(viewport.Top), Right: int32(viewport.Right), Bottom: int32(viewport.Bottom)}
	if v.clipBounds != frame {
		r, _, _ := pSetWindowPos.Call(v.clipHost, 0, signed(viewport.Left), signed(viewport.Top), uintptr(viewport.Right-viewport.Left), uintptr(viewport.Bottom-viewport.Top), 0x114)
		if r == 0 {
			v.setHostVisible(false)
			return
		}
		v.clipBounds = frame
	}
	if a.sizingWindow == v.hwnd && v.boundsSet && v.hostVisible {
		return
	}
	bounds := RECT{Right: frame.Right - frame.Left, Bottom: frame.Bottom - frame.Top}
	if !v.boundsSet || v.hostBounds != bounds {
		if result := comWebCall(v.controller, 6, uintptr(unsafe.Pointer(&bounds))); !webFailed(result) {
			v.hostBounds, v.boundsSet = bounds, true
		}
	}
	v.setHostVisible(true)
}
func (v *embeddedWebView) setHostVisible(show bool) {
	if v.controller == 0 || (v.hostVisibleSet && v.hostVisible == show) {
		return
	}
	var flag uintptr
	if show {
		flag = 1
	}
	if result := comWebCall(v.controller, 4, flag); !webFailed(result) {
		v.hostVisible, v.hostVisibleSet = show, true
		if v.clipShown != show && v.clipHost != 0 {
			state := uintptr(SW_HIDE)
			if show {
				state = 4
			}
			pShowWindow.Call(v.clipHost, state)
			v.clipShown = show
		}
	}
}
func (a *Application) notifyWebMoved(id string) {
	if v := a.webViews[id]; v != nil && v.controller != 0 && a.sizingWindow != v.hwnd {
		comWebCall(v.controller, 23)
	}
}
func (a *Application) reloadEmbeddedWebView(id string) {
	v := a.webViews[id]
	if v == nil {
		a.startEmbeddedWebView(id)
		return
	}
	if v.core == 0 {
		a.startEmbeddedWebView(id)
		return
	}
	if a.store.Snapshot().IsYouTubeWidget(id) && !v.youtubePopupRegistered {
		a.closeEmbeddedWebView(id)
		a.startEmbeddedWebView(id)
		return
	}
	v.errorText = ""
	v.youtubeNavError = 0
	a.resizeEmbeddedWebView(id)
	destination := str(v.url)
	if ret := comWebCall(v.core, 5, uintptr(unsafe.Pointer(destination))); webFailed(ret) {
		a.setWebError(id, "網站重新載入失敗")
	}
}
func (a *Application) closeEmbeddedWebView(id string) {
	v := a.webViews[id]
	if v == nil {
		return
	}
	delete(a.webViews, id)
	if v.core != 0 {
		v.removeWebDevicePermissionGuard()
		if v.youtubePopupRegistered {
			comWebCall(v.core, 45, uintptr(v.youtubePopupToken))
		}
		if v.youtubeNavRegistered {
			comWebCall(v.core, 16, uintptr(v.youtubeNavToken))
		}
		comWebCall(v.core, 2)
		v.core = 0
	}
	if v.controller != 0 {
		comWebCall(v.controller, 24)
		comWebCall(v.controller, 2)
		v.controller = 0
	}
	if v.clipHost != 0 {
		pDestroyWindow.Call(v.clipHost)
		v.clipHost = 0
	}
}
func (a *Application) closeAllWebViews() {
	for id := range a.webViews {
		a.closeEmbeddedWebView(id)
	}
	if a.webEnv != 0 {
		comWebCall(a.webEnv, 2)
		a.webEnv = 0
	}
	if a.webLoader != nil {
		a.webLoader.Release()
		a.webLoader = nil
	}
}
func (a *Application) webviewMessage(id string) string {
	v := a.webViews[id]
	if v == nil {
		return "正在啟動網站…"
	}
	if v.errorText != "" {
		return v.errorText
	}
	if v.controller == 0 {
		return "正在開啟內嵌網站…"
	}
	return ""
}
func missingWebLoader(v *embeddedWebView) bool {
	return v != nil && strings.Contains(v.errorText, "缺少 WebView2 元件")
}

func webComfortRect(w int) pickerRect {
	if w < 270 {
		return pickerRect{}
	}
	return pickerRect{w - 201, 14, 74, 27}
}
func (a *Application) openComfortWebsite(hwnd uintptr, id string) {
	if !state.IsWebID(id) {
		return
	}
	url := a.store.Snapshot().Website(id).URL
	a.store.Mutate(func(c *state.Config) {
		v := c.Widgets[id]
		v.Compact = false
		c.Widgets[id] = v
	})
	a.setPanelSize(hwnd, id, state.WebsiteComfortSize(url))
	a.resizeEmbeddedWebView(id)
}

var webClipClassReady bool

func createWebClipHost(parent uintptr) uintptr {
	const class = "VantorynWebClipHost"
	if !webClipClassReady {
		if winClass(class, syscall.NewCallback(webClipWindowProc)) != nil {
			return 0
		}
		webClipClassReady = true
	}
	const style = 0x40000000 | WS_CLIPCHILDREN | 0x04000000 // WS_CHILD | WS_CLIPSIBLINGS
	return makeWindow(class, "", 0, 0, 1, 1, 0, style, parent)
}

func webClipWindowProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		var ps PAINTSTRUCT
		dc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			r := ps.RcPaint
			(&Canvas{HDC: dc}).fill(int(r.Left), int(r.Top), int(r.Right-r.Left), int(r.Bottom-r.Top), cardAlt)
			pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		}
		return 0
	}
	return callDefault(hwnd, uint32(msg), wp, lp)
}
