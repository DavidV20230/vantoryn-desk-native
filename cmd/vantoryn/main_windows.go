//go:build windows

package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/maintenance"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/news"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/weather"
)

var nameClass string

var app *Application
var callback uintptr
var editBackgroundBrush uintptr
var descriptions = map[string]string{"dock": "快捷設定 · 桌面配置", "clock": "日期 · 時間 · 提醒", "crypto": "搜尋幣種 · USD 現貨報價", "market": "加權指數 · 獨立查詢", "weather": "天氣預報 · 氣溫 · 降雨", "system": "CPU · 記憶體 · 磁碟", "gaming": "FPS · 延遲 · 遊戲偵測", "cleaner": "本機快取 · 磁碟容量", "workbench": "系統檢視 · Vantoryn 省資源", "todo": "任務清單 · 勾選完成", "note": "備忘紀錄 · 即時保存", "focus": "番茄鐘 · 專注工作", "calendar": "節日與日期", "dnd": "管理 Windows 全系統勿擾", "stocks": "股票與指數 · 分頁走勢", "news": "即時新聞 · 搜尋 · 來源", "report": "FPS · 1% Low · 幀時間", "web_add": "新增網站"}

type Application struct {
	workbench                   workbenchProbe
	gameFocusActive             bool
	gameFocusArmed              bool
	gameBench                   gameBenchmark
	stockPointer, cryptoPointer trendPointer

	widgetOwner                                              uintptr
	selectorNative                                           selectorWindows
	store                                                    *state.Store
	hwnd                                                     uintptr
	windows                                                  map[uintptr]string
	handles                                                  map[string]uintptr
	noteEdit                                                 uintptr
	focusTaskEdit                                            uintptr
	focusDurationEdits                                       [3]uintptr
	clockAlarmEdit                                           uintptr
	clockAlarmPage                                           int
	calendarEventEdit                                        uintptr
	newsEdit                                                 uintptr
	stockEdit                                                uintptr
	cryptoEdit                                               uintptr
	stockSearchCancel                                        context.CancelFunc
	stockSearchSeq                                           uint64
	stockSearchQuery                                         string
	stockRemote                                              []market.StockItem
	stockSearchMu                                            sync.Mutex
	weatherEdit                                              uintptr
	todoEdit                                                 uintptr
	pickerScroll                                             int
	pickerGridHidden                                         bool
	pickerLeftScroll                                         int
	loginStartup                                             loginStartupState
	pickerKeyboardIndex                                      int
	pickerKeyboardActive                                     bool
	dockKeyboardIndex                                        int
	dockKeyboardActive                                       bool
	pickerDisplayScale                                       float64
	pickerZoomFrom                                           float64
	pickerZoomTo                                             float64
	pickerQueuedPercent                                      int
	pickerZoomStarted                                        time.Time
	pickerZoomMoving                                         bool
	pickerStartRect                                          RECT
	pickerEndRect                                            RECT
	zoomSnapshotDC                                           uintptr
	zoomSnapshotBitmap                                       uintptr
	zoomSnapshotOld                                          uintptr
	zoomSnapshotWidth                                        int
	zoomSnapshotHeight                                       int
	imported                                                 bool
	exiting                                                  bool
	dirty                                                    bool
	lastSave                                                 time.Time
	focusRunning                                             bool
	focusPaused                                              bool
	focusBreak                                               bool
	focusSeconds                                             int
	focusPeriodSeconds                                       int
	focusDeadline                                            time.Time
	reminders                                                reminderWindow
	quote                                                    map[string]market.Snapshot
	liveTrace                                                map[string][]liveQuotePoint
	streamSymbol                                             string
	streamCancel                                             context.CancelFunc
	streamTrade                                              market.Snapshot
	stockCharts                                              map[string]market.Snapshot
	chartPending                                             map[string]bool
	secondCharts                                             secondChartCache
	quoteMu                                                  sync.Mutex
	marketRepaint                                            atomic.Uint32
	refreshing                                               map[string]bool
	sys                                                      systemMetrics
	sysMu                                                    sync.Mutex
	weather                                                  weather.Snapshot
	weatherMu                                                sync.Mutex
	weatherSuggestions                                       []weather.Place
	weatherSearchCancel                                      context.CancelFunc
	weatherSearchSeq                                         uint64
	weatherSearchReady                                       chan weatherSearchResult
	lastWeatherFetch                                         time.Time
	lastNewsFetch                                            time.Time
	newsMu                                                   sync.Mutex
	newsRequest                                              uint64
	weatherRequest                                           uint64
	newsSnapshot                                             news.Snapshot
	newsHero                                                 wallBitmap
	lastFetch                                                time.Time
	lastCryptoFetch                                          time.Time
	lastStockTapeFetch                                       time.Time
	cryptoPage                                               int
	quiet                                                    quietResult
	quietCurrentAction                                       string
	quietQueuedAction                                        string
	quietQueuedDeadline                                      time.Time
	quietBusy                                                bool
	quietChecked                                             time.Time
	quietResults                                             chan quietResult
	quietError                                               string
	quietEdit                                                uintptr
	calendarMonth                                            int
	calendarYear                                             int
	calendarSelectedDay                                      int
	noteDirty                                                bool
	focusTaskDirty                                           bool
	noteSaveError                                            string
	notePending                                              bool
	skipRelease                                              bool
	edge                                                     map[string]*edgeState
	lastCheckedFPS                                           time.Time
	fpsConsentResult                                         chan fpsInstallResult
	fpsConsentPromptOpen, fpsConsentOffered, fpsServiceReady bool
	fpsInstallStatus                                         fpsInstallResult
	fpsSetup                                                 fpsSetupState
	fpsSetupResult                                           chan fpsSetupState
	fpsSetupCancel                                           func()
	fpsReadPending                                           bool
	fpsReadResult                                            chan fpsSampleResult
	fpsInput                                                 fpsSampleInput
	performanceFPS                                           fpsSnapshot
	rtssFPS                                                  rtssFPSState
	pmFPSWorker                                              *pmServiceWorker
	pmFPS                                                    fpsSnapshot
	pmLastTry                                                time.Time
	pmLastTryPID                                             uint32
	pmRetry                                                  fpsServiceRetry
	gameReportOpen                                           bool
	gameOptionsOpen                                          bool
	gameFPSHistory                                           gamingFPSHistory
	gameNetworkHistory                                       []gamingLatencySample
	gameNetworkHistoryAt                                     time.Time
	gameAudioInputName, gameAudioOutputName                  string
	gameAudioNamesAt                                         time.Time
	gameCPUHistory                                           []float64
	gameGPUHistory                                           []float64
	audioVolumeEndpoint                                      uintptr
	audioVolumeOpened                                        time.Time
	audioVolumeAvailable                                     bool
	audioVolumeStep                                          uint32
	audioVolumeSteps                                         uint32
	audioVolumePercent                                       int
	audioVolumeDragging                                      bool
	gameTargetPID                                            uint32
	gameTargetHWND                                           uintptr
	gameCaptureManualStopPID                                 uint32
	gameTelemetry                                            gameTelemetryState
	gameTargetTitle                                          string
	gameTargetExe                                            string
	gameAutoCaptureAttemptPID                                uint32
	gameTargetSince                                          time.Time
	fpsMonitor                                               fpsMonitorSelection
	fpsGeneration                                            uint64
	fpsRefresh                                               gamingFPSRefresh
	fpsFocusPID                                              uint32
	fpsHadForeground                                         bool
	fpsResumedAt                                             time.Time
	lastGameBackgroundScan                                   time.Time
	stockPage                                                int
	todoOffset                                               int
	todoUndo                                                 todoDeletion
	comic                                                    map[uintptr]*comicMotion
	mimiReact                                                time.Time
	mimiOpen                                                 bool
	mimiEdit                                                 uintptr
	mimiResult                                               string
	mimiSaid                                                 string
	mimiState                                                int
	mimiAt                                                   time.Time
	mimiRig                                                  mimiMotion
	mimiLook                                                 int
	mimiClock                                                *mimiFrameClock
	mimiPending                                              string
	mimiDue                                                  time.Time
	mimiPet                                                  mimiDesktopPet
	todoFilter                                               int
	newsOffset                                               int
	scrollOffsets                                            map[string]int
	webEditors                                               map[string]uintptr
	pickerDragMode                                           int
	scrollDragID                                             string
	scrollDragHwnd                                           uintptr
	sizingWindow                                             uintptr
	titleDrag                                                titleDragState
	sizingStartRect                                          RECT
	webNameEditors                                           map[string]uintptr
	webAddOpen                                               bool
	webAddIcon                                               string
	webAddNameEdit                                           uintptr
	webAddURLEdit                                            uintptr
	webViews                                                 map[string]*embeddedWebView
	webEnv                                                   uintptr
	webEnvInit                                               bool
	webEnvError                                              string
	webLoader                                                *syscall.DLL
	webCOMHandlers                                           []*webCOMHandler
	webInstallBusy                                           bool
	webInstallMu                                             sync.Mutex
	webInstallErr                                            error
	webInstallPath                                           string
	cleanMu                                                  sync.Mutex
	cleanPlan                                                maintenance.Plan
	cleanErr                                                 error
	cleanBusy                                                bool
	cleanAnimFrame                                           int
	cleanLastCount                                           int
	cleanLastBytes                                           int64
	controllerLastChange                                     time.Time
	controllerLastProbe                                      time.Time
	controllerStickDisplay                                   [4]float64
	controllerCheck                                          controllerCheck
	controllerDetails                                        bool
	autoCleanCheck                                           time.Time
	perfMu                                                   sync.Mutex
	perfCmd                                                  *exec.Cmd
	perfStarting                                             bool
	perfStopping                                             bool
	perfErr                                                  error
}
type weatherSearchResult struct {
	seq    uint64
	places []weather.Place
}

var gamingOverlayOnly bool

const gamingReadoutTimer = 1723
const gamingChartTimer = 1724

func main() {
	gamingOverlayOnly = len(os.Args) == 2 && os.Args[1] == "--gaming-overlay"
	defer cleanupIntegratedCollector()
	if runQuietHelper() {
		return
	}
	runtime.LockOSThread()
	cleanupCOM, comErr := initializeWebCOM()
	if comErr != nil {
		message(0, "Vantoryn Desk", "Windows 內嵌網頁初始化失敗："+comErr.Error())
		return
	}
	defer cleanupCOM()
	pSetProcessDPIAware.Call()
	path, err := state.ConfigPath()
	if err == nil && len(os.Args) == 2 && os.Args[1] == "--youtube-site-preview" {
		if exe, e := os.Executable(); e == nil {
			path = filepath.Join(filepath.Dir(exe), "YouTube-Site-Preview-Profile", "config.json")
		} else {
			err = e
		}
	}
	if err != nil {
		message(0, "Vantoryn Desk", "無法讀取設定位置："+err.Error())
		return
	}
	nameClass = "VantorynRecoveryWin32_1113OwnerPreview17_" + instanceSuffix(path)
	releaseInstance, existing, instanceErr := holdSingleInstance(path)
	if instanceErr != nil {
		message(0, "Vantoryn Desk", "單例保護啟動失敗："+instanceErr.Error())
		return
	}
	if existing {
		if !gamingOverlayOnly {
			showExistingInstance()
		}
		return
	}
	defer releaseInstance()
	s, imported, err := state.OpenWithDefaults(applyDesktopDefaults)
	if err != nil {
		message(0, "Vantoryn Desk", "無法建立獨立的測試設定資料夾: "+err.Error())
		return
	}
	if err := repairBackgroundAssets(s); err != nil {
		message(0, "Vantoryn Desk", "背景圖片設定無法保存："+err.Error())
		return
	}
	uiSetLanguage(s.Config.Language)
	setInterfaceFontPercent(s.Config.UIFontPercent)
	installStudioPalette(s.Config.ComicTheme)
	editBackgroundBrush, _, _ = pCreateSolidBrush.Call(cardAlt)
	app = &Application{store: s, windows: map[uintptr]string{}, handles: map[string]uintptr{}, quote: map[string]market.Snapshot{}, liveTrace: map[string][]liveQuotePoint{}, stockCharts: map[string]market.Snapshot{}, chartPending: map[string]bool{}, refreshing: map[string]bool{}, edge: map[string]*edgeState{}, scrollOffsets: map[string]int{}, webEditors: map[string]uintptr{}, webNameEditors: map[string]uintptr{}, webViews: map[string]*embeddedWebView{}, imported: imported, weatherSearchReady: make(chan weatherSearchResult, 8)}
	now := time.Now()
	app.quietResults = make(chan quietResult, 1)
	app.fpsReadResult = make(chan fpsSampleResult, 1)
	if dir, e := quietDir(); e == nil {
		app.quiet.Lease, _ = readQuiet(dir)
	}
	app.pickerDisplayScale = float64(nearestPickerZoom(s.Config.QuickPresetScale))
	app.calendarYear, app.calendarMonth = now.Year(), int(now.Month())
	app.calendarSelectedDay = now.Day()
	app.focusPeriodSeconds = s.Config.FocusMinutes * 60
	app.focusSeconds = app.focusPeriodSeconds
	purple = colorhex(s.Config.AccentHex)
	callback = syscall.NewCallback(windowProc)
	if err = winClass(nameClass, callback); err != nil {
		message(0, "啟動失敗", err.Error())
		return
	}
	sw, _, _ := pGetSystemMetrics.Call(SM_CXSCREEN)
	sh, _, _ := pGetSystemMetrics.Call(SM_CYSCREEN)
	// Keep the original-style four-column selector wide enough for readable cards.
	w, h := pickerDimensions(nearestPickerZoom(s.Config.QuickPresetScale))
	if int(sw) < w+36 {
		w = int(sw) - 36
	}
	if int(sh) < h+70 {
		h = int(sh) - 70
	}
	if w < 660 {
		w = 660
	}
	if h < 400 {
		h = 400
	}
	x, y := (int(sw)-w)/2, (int(sh)-h)/2
	hwnd := makePickerWindow(nameClass, "Vantoryn Desk", x, y, w, h)
	if hwnd == 0 {
		message(0, "啟動失敗", "CreateWindowExW 無法建立 Windows 原生視窗")
		return
	}
	// An invisible owner keeps floating widgets out of the taskbar while allowing
	// accessibility clients to enumerate each titled window.
	app.widgetOwner = makeWindow("STATIC", "", 0, 0, 0, 0, WS_EX_TOOLWINDOW, WS_POPUP, 0)
	app.hwnd = hwnd
	app.windows[hwnd] = "_picker"
	setRounded(hwnd, w, h)
	if gamingOverlayOnly {
		app.openPinnedGamingOverlay()
		if app.handles["gaming"] == 0 {
			pDestroyWindow.Call(hwnd)
			return
		}
	} else {
		app.revealStartupPicker()
		pPostMessage.Call(hwnd, mimiStartupGuideMessage, 0, 0)
	}
	pSetTimer.Call(hwnd, 1, 1000, 0)
	app.mimiClock = newMimiFrameClock(hwnd, mimiAnimationFrame)
	var msg MSG
	for {
		status := app.nextPickerMessage(&msg)
		if int32(status) <= 0 {
			break
		}
		// Send captured pointer input straight to the existing native
		// window. No guide, keyboard or editor inspection on this hot path.
		if msg.Hwnd == app.hwnd && app.titleDrag.hwnd == app.hwnd {
			if msg.Message == WM_MOUSEMOVE {
				app.movePickerFromMouseMessage(msg.Hwnd, msg.LParam)
				continue
			}
			if app.finishPickerTitleDragMessage(msg) {
				continue
			}
		}
		if guideIntercept(msg) {
			continue
		}
		if msg.Message == WM_KEYDOWN && msg.WParam == 0x70 && (msg.Hwnd == app.hwnd || app.selectorByHandle(app.hwnd, msg.Hwnd) != nil) {
			app.showMimiGuide()
			continue
		}
		if msg.Message == WM_KEYDOWN && app.mimiOpen && app.mimiKey(msg.Hwnd, msg.WParam) {
			continue
		}
		if msg.Hwnd == app.todoEdit && msg.Message == WM_KEYDOWN && msg.WParam == vkEnter && !todoIMEComposing(app.todoEdit) {
			app.addTodoDraft()
			continue
		}
		if msg.Message == WM_KEYDOWN && msg.WParam == vkEnter && !todoIMEComposing(msg.Hwnd) {
			for _, field := range app.focusDurationEdits {
				if msg.Hwnd != 0 && msg.Hwnd == field {
					app.applyFocusDurations()
					goto handledInput
				}
			}
			if app.submitYouTubeEdit(msg.Hwnd) {
				continue
			}
			if msg.Hwnd == app.stockEdit {
				app.addStockFromSearch()
				continue
			}
			if msg.Hwnd == app.cryptoEdit {
				app.addCryptoFromSearch()
				continue
			}
		}
		if msg.Message == WM_KEYDOWN && app.selectorFormKey(msg.Hwnd, msg.WParam) {
			continue
		}
		if app.finishPickerTitleDragMessage(msg) || app.finishMimiPressMessage(msg) {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	handledInput:
	}
	app.stopOwnedPresentMon()
	app.closeAllWebViews()
	if app.widgetOwner != 0 {
		pDestroyWindow.Call(app.widgetOwner)
	}
	app.closeAudioVolume()
	stopAlertSound()
	releaseWallpaperRenderCache()
	clearStudioSceneCache()
	gpuPDH.close()
	if editBackgroundBrush != 0 {
		pDeleteObject.Call(editBackgroundBrush)
	}
	releaseNoteBrushes()
	_ = app.store.Save()
}
func windowProc(hwnd uintptr, msg uintptr, wparam, lparam uintptr) uintptr {
	if themedPopupMessage(hwnd, msg, lparam) {
		return 1
	}
	if app == nil {
		return callDefault(hwnd, uint32(msg), wparam, lparam)
	}
	id := app.windows[hwnd]
	if msg == WM_NCCALCSIZE {
		return 0
	}
	switch uint32(msg) {
	case 0x0112: // WM_SYSCOMMAND
		if id == "gaming" && wparam&0xfff0 == 0xf020 { // SC_MINIMIZE
			app.setGamingStrip(true, "")
			return 0
		}
	case 0x85: // WM_NCPAINT: the borderless canvas occupies the entire window.
		return 0
	case 0x86: // WM_NCACTIVATE: update activation without painting a system frame.
		return callDefault(hwnd, uint32(msg), wparam, signed(-1))
	case 0x03B9: // WM_MCINOTIFY: close the completed MP3 device.
		_ = mci("close vantoryn_alert", 0)
		return 0
	case mimiStartupGuideMessage:
		if hwnd == app.hwnd && !gamingOverlayOnly && !app.exiting && guide == nil && practiceActive == nil && guideHostVisible(hwnd) && app.store.Snapshot().WelcomeGuidePending {
			app.showMimiGuide()
		}
		return 0
	case guideResumePracticeMessage:
		if practiceActive != nil && practiceActive.a == app {
			practiceActive.sync()
		}
		return 0
	case WM_PAINT:
		if id == "_picker" && app.pickerZoomMoving && app.paintPickerSnapshotDirect(hwnd) {
			return 0
		}
		paintDoubleBuffered(hwnd, func(p *Canvas) {
			app.comicBegin(p, hwnd)
			if id == "_picker" || hwnd == app.hwnd {
				if !app.pickerZoomMoving || !app.paintPickerSnapshot(p) {
					app.paintPicker(p)
				}
			} else {
				app.paintWidgetWithScroll(p, id)
				app.paintWidgetPracticeFocus(p, hwnd)
			}
		}, func() {
			if id == "_picker" || id == "dock" {
				app.syncSelectorControls(hwnd, id)
			}
		})
		return 0
	case 0x0006: // WM_ACTIVATE: synchronize, without hiding an in-window guide on focus loss.
		if id == "_picker" && guide != nil && guide.a == app && guide.spot != nil {
			// Query the final foreground after activation, not its transitory
			// WM_ACTIVATE value (clicking a child or using monitor 2).
			guide.queueSpotlight()
		} else if id == "_picker" && LOWORD(wparam) != 0 {
			pPostMessage.Call(hwnd, mimiStartupGuideMessage, 0, 0)
		}
	case 0x0018: // WM_SHOWWINDOW
		if wparam == 0 {
			if id == "_picker" && guide != nil && guide.a == app {
				guide.hideSpotlight()
			}
			if m := app.comic[hwnd]; m != nil {
				m.studio.stop(hwnd)
			}
		} else if id != "" {
			invalidate(hwnd)
		}
	case 0x1a: // WM_SETTINGCHANGE, including Windows animation preferences.
		for h, m := range app.comic {
			m.studio.stop(h)
			invalidate(h)
		}
		return callDefault(hwnd, uint32(msg), wparam, lparam)
	case 0x0021: // WM_MOUSEACTIVATE
		if id == "gaming" {
			return 3 // MA_NOACTIVATE: deliver the click without switching focus.
		}
	case WM_ERASEBKGND:
		return 1
	case WM_KEYDOWN:
		if id == "_picker" && app.pickerKey(hwnd, wparam) {
			return 0
		}
		if id == "dock" && app.dockKey(hwnd, wparam) {
			return 0
		}
	case WM_KILLFOCUS:
		if id == "_picker" {
			app.pickerKeyboardActive = false
			invalidate(hwnd)
		} else if id == "dock" {
			app.dockKeyboardActive = false
			invalidate(hwnd)
		}
	case WM_GETMINMAXINFO:
		if lparam != 0 {
			lim := (*MINMAXINFO)(unsafe.Pointer(lparam))
			if id == "" {
				// CreateWindowEx sends this before the HWND is entered in our
				// map. Keep restored 38px edge tabs from being inflated.
				lim.MinTrackSize = POINT{X: edgeTabW, Y: edgeTabH}
			} else if id == "_picker" {
				lim.MinTrackSize = POINT{X: 660, Y: 400}
			} else {
				if ed := app.edge[id]; ed != nil && !ed.expanded {
					lim.MinTrackSize = POINT{X: edgeTabW, Y: edgeTabH}
					return 0
				}
				cfg := app.store.Snapshot().Widgets[id]
				minW, minH := widgetMinSize(id, cfg.Compact)
				wa := workArea(hwnd)
				lim.MinTrackSize = POINT{X: min(minW, int32(wa.Right-wa.Left-20)), Y: min(minH, int32(wa.Bottom-wa.Top-20))}
				if id == "dock" && !cfg.Compact {
					lim.MaxTrackSize = POINT{X: 360, Y: 240}
				}
			}
		}
		return 0
	case 0x0046: // WM_WINDOWPOSCHANGING
		if state.IsWebID(id) && app.sizingWindow == hwnd && lparam != 0 {
			// No stale pixels from the old client rectangle during drag.
			type webWindowPos struct {
				hwnd, after uintptr
				x, y, w, h  int32
				flags       uint32
			}
			(*webWindowPos)(unsafe.Pointer(lparam)).flags |= 0x0100 // SWP_NOCOPYBITS
		}
		return callDefault(hwnd, uint32(msg), wparam, lparam)
	case WM_SIZE:
		if app.sizingWindow == hwnd && state.IsWebID(id) {
			app.resizeEmbeddedWebView(id)
			invalidate(hwnd)
			return 0
		}
		app.comicLeave(hwnd)
		if id == "_picker" {
			app.mimiLook = 0
		}
		w, h := getClient(hwnd)
		if w > 0 && h > 0 && app.sizingWindow != hwnd {
			app.applyWidgetWindowShape(hwnd, id, w, h)
		}
		if id == "_picker" && !app.pickerZoomMoving {
			app.layoutAddWebsiteEditors()
			app.layoutMimiAssistant()
		}
		if id != "" && id != "_picker" {
			// Do not persist the transient height when crossing the compact
			// threshold in a live border drag. Finish against the final size.
			if app.sizingWindow != hwnd {
				app.finishWidgetCompactResize(id, h)
			}
			app.scrollOffsets[id] = clampScroll(app.scrollOffsets[id], app.widgetDocumentHeight(id, w, h), h)
			app.updateWidgetGeometry(id, hwnd)
			app.layoutEditor(id, hwnd)
		}
		if !(id == "_picker" && app.pickerZoomMoving) {
			invalidate(hwnd)
		}
		return 0
	case wmTitlePosChanged:
		if app.titleDrag.hwnd == hwnd && app.titleDrag.placing {
			return 0 // Native origin already changed; skip synthesizing WM_MOVE/WM_SIZE.
		}
	case WM_MOVE:
		if app.sizingWindow == hwnd && state.IsWebID(id) {
			return 0
		}
		if app.titleDrag.hwnd == hwnd {
			return 0
		}
		if id != "" && id != "_picker" {
			app.updateWidgetGeometry(id, hwnd)
			if state.IsWebID(id) {
				app.notifyWebMoved(id)
			}
		}
		return 0
	case WM_NCHITTEST:
		if app.titleDrag.hwnd == hwnd {
			return HTCLIENT
		}
		if id != "" {
			return app.hitTest(hwnd, id, lparam)
		}
	case wmTitleLeftDown:
		if id != "" && wparam == HTCAPTION && app.beginTitleDrag(hwnd, int32(int16(lparam)), int32(int16(lparam>>16))) {
			return 0
		}
	case wmCaptureChanged:
		if app.titleDrag.hwnd == hwnd && lparam != hwnd {
			app.endTitleDrag(hwnd, id, false, false)
			return 0
		}
	case 0x1f: // WM_CANCELMODE: discard an unfinished visual gesture.
		if app.titleDrag.hwnd == hwnd {
			app.endTitleDrag(hwnd, id, true, false)
		}
		if m := app.comic[hwnd]; m != nil {
			m.cancel()
			invalidate(hwnd)
		}
		return callDefault(hwnd, uint32(msg), wparam, lparam)
	case WM_LBUTTONDOWN:
		if app.guideBlocksPicker(hwnd) {
			return 0
		}
		app.comicClick(hwnd, LOWORD(lparam), HIWORD(lparam), true)
		if id == "gaming" && ((!app.gameReportOpen && !app.gameOptionsOpen) || app.store.Snapshot().Widgets[id].Compact) {
			w, h := getClient(hwnd)
			g := gamingCompactRects(w, h)
			volume := g.Volume
			if app.store.Snapshot().Widgets[id].Compact {
				volume = gamingLiteVolumeRect(w, h)
			}
			if (!smallPanel(id, w, h) || app.store.Snapshot().Widgets[id].Compact) && volume.contains(LOWORD(lparam), HIWORD(lparam)) && LOWORD(lparam) >= volume.X+74 {
				app.audioVolumeDragging = true
				app.adjustAudioVolume(LOWORD(lparam), volume)
				pSetCapture.Call(hwnd)
				return 0
			}
		}
		if id != "" && id != "_picker" && app.scrollGutterHit(id, hwnd, LOWORD(lparam), HIWORD(lparam)) {
			app.scrollDragID = id
			app.scrollDragHwnd = hwnd
			app.scrollWidgetAt(id, hwnd, HIWORD(lparam))
			pSetCapture.Call(hwnd)
			return 0
		}
		if id == "_picker" {
			x, y := LOWORD(lparam), HIWORD(lparam)
			w, h := getClient(hwnd)
			g := app.pickerUI(w, h)
			opacityX := g.OpacityX
			if x >= opacityX && x <= opacityX+g.OpacityW && y >= g.OpacityY-somePickerButtonPadding(g) && y <= g.OpacityY+somePickerButtonPadding(g) {
				app.pickerDragMode = 2
				pSetCapture.Call(hwnd)
				return 0
			}
		}
		return callDefault(hwnd, uint32(msg), wparam, lparam)
	case WM_LBUTTONUP:
		if app.titleDrag.hwnd == hwnd {
			pt := POINT{X: int32(int16(lparam)), Y: int32(int16(lparam >> 16))}
			if converted, _, _ := pStudioClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt))); converted != 0 {
				app.moveTitleDrag(hwnd, pt)
			}
			app.endTitleDrag(hwnd, id, true, true)
			return 0
		}
		if app.guideBlocksPicker(hwnd) {
			return 0
		}
		app.comicClick(hwnd, LOWORD(lparam), HIWORD(lparam), false)
		if id == "gaming" && app.audioVolumeDragging {
			app.audioVolumeDragging = false
			pReleaseCapture.Call()
			return 0
		}
		if id == "_picker" {
			app.pickerKeyboardActive = false
		} else if id == "dock" {
			app.dockKeyboardActive = false
		}
		if app.scrollDragID != "" && app.scrollDragHwnd == hwnd {
			app.scrollWidgetAt(app.scrollDragID, hwnd, HIWORD(lparam))
			app.scrollDragID = ""
			app.scrollDragHwnd = 0
			pReleaseCapture.Call()
			return 0
		}
		if id == "_picker" && app.pickerDragMode != 0 {
			mode := app.pickerDragMode
			app.pickerDragMode = 0
			pReleaseCapture.Call()
			app.adjustPickerSlider(mode, LOWORD(lparam))
			return 0
		}
		if id == "_picker" && app.skipRelease {
			app.skipRelease = false
			return 0
		}
		if id == "_picker" {
			app.clickPicker(hwnd, LOWORD(lparam), HIWORD(lparam), false)
		} else if id != "" {
			app.clickWidget(hwnd, id, LOWORD(lparam), HIWORD(lparam), false)
		}
		return 0
	case WM_LBUTTONDBLCLK:
		if app.guideBlocksPicker(hwnd) {
			return 0
		}
		if id == "_picker" {
			app.skipRelease = true
			app.openPickerCard(LOWORD(lparam), HIWORD(lparam))
		}
		return 0
	case WM_RBUTTONUP:
		if app.guideBlocksPicker(hwnd) {
			return 0
		}
		if id == "_picker" && app.mimiOpen {
			return 0
		}
		if id == "_picker" {
			w, h := getClient(hwnd)
			g := app.pickerUI(w, h)
			if g.mimiCardRect().contains(LOWORD(lparam), HIWORD(lparam)) {
				app.mimiPickerPopup(hwnd)
				return 0
			}
			ids := state.PickerOrder(app.store.Snapshot())
			if idx := g.indexAt(LOWORD(lparam), HIWORD(lparam), app.pickerScroll, len(ids)); idx >= 0 {
				target := ids[idx]
				if target != "web_add" {
					app.pickerCardMenu(hwnd, target)
				}
			}
		} else if id != "" {
			app.widgetPopup(hwnd, id)
		}
		return 0
	case WM_MOUSEMOVE:
		if app.titleDrag.hwnd == hwnd {
			if hwnd == app.hwnd {
				app.movePickerFromMouseMessage(hwnd, lparam)
			} else if pt, ok := titleDesktopCursor(); ok {
				app.moveTitleDrag(hwnd, pt)
			}
			return 0
		}
		app.comicMove(hwnd, LOWORD(lparam), HIWORD(lparam))
		if id == "_picker" {
			app.mimiPoint(LOWORD(lparam), HIWORD(lparam))
		}
		if (id == "stocks" || id == "crypto") && app.sizingWindow == 0 {
			x, y := LOWORD(lparam), HIWORD(lparam)+app.scrollOffsets[id]
			if !app.trendPointer(id).plot.contains(x, y) {
				x = 0
			}
			if x != app.trendPointer(id).x {
				if app.trendPointer(id).x == 0 && x != 0 {
					e := trackMouseEvent{Flags: 2, Hwnd: hwnd}
					e.Size = uint32(unsafe.Sizeof(e))
					pTrackMouse.Call(uintptr(unsafe.Pointer(&e)))
				}
				app.trendPointer(id).x = x
				invalidate(hwnd)
			}
		}
		if id == "gaming" && app.audioVolumeDragging {
			w, h := getClient(hwnd)
			volume := gamingCompactRects(w, h).Volume
			if app.store.Snapshot().Widgets[id].Compact {
				volume = gamingLiteVolumeRect(w, h)
			}
			app.adjustAudioVolume(LOWORD(lparam), volume)
			return 0
		}
		if app.scrollDragID != "" && app.scrollDragHwnd == hwnd {
			app.scrollWidgetAt(app.scrollDragID, hwnd, HIWORD(lparam))
			return 0
		}
		// Dock tabs expand ONLY on click, never from a hover event.
		if id == "_picker" && app.pickerDragMode != 0 {
			if app.pickerDragMode == 2 {
				app.adjustPickerSlider(2, LOWORD(lparam))
			}
			// Window resizing moves the slider itself; apply scale on release to avoid jitter.
			return 0
		}
		return callDefault(hwnd, uint32(msg), wparam, lparam)
	case WM_MOUSELEAVE:
		if hwnd == app.titleDrag.hwnd {
			return 0
		}
		app.comicLeave(hwnd)
		if (id == "stocks" || id == "crypto") && app.trendPointer(id).x != 0 {
			app.trendPointer(id).x = 0
			invalidate(hwnd)
		}
		return 0
	case 0x0214: // WM_SIZING: keep the top/title inside the destination screen.
		if id == "workbench" && lparam != 0 && (wparam == 3 || wparam == 4 || wparam == 5) {
			proposed := (*RECT)(unsafe.Pointer(lparam))
			top := workArea(hwnd).Top
			if proposed.Top < top {
				proposed.Top = top
			}
			return 1
		}
	case WM_ENTERSIZEMOVE:
		app.sizingWindow = hwnd
		app.sizingStartRect = getRect(hwnd)
		pSetWindowRgn.Call(hwnd, 0, 0)
		return 0
	case WM_EXITSIZEMOVE:
		if app.sizingWindow == hwnd {
			app.sizingWindow = 0
			w, h := getClient(hwnd)
			app.applyWidgetWindowShape(hwnd, id, w, h)
		}

		if id == "_picker" {
			app.layoutAddWebsiteEditors()
			invalidate(hwnd)
			return 0
		}
		if id != "" && id != "_picker" {
			_, h := getClient(hwnd)
			if state.IsWebID(id) {
				app.finishWidgetCompactResize(id, h)
				app.resizeEmbeddedWebView(id)
				app.notifyWebMoved(id)
			} else if app.finishWidgetCompactResize(id, h) {
				app.layoutEditor(id, hwnd)
			}
			invalidate(hwnd)
			start := app.sizingStartRect
			final := getRect(hwnd)
			resized := (final.Right-final.Left != start.Right-start.Left) || (final.Bottom-final.Top != start.Bottom-start.Top)
			if id == "gaming" && !resized && (start.Left != final.Left || start.Top != final.Top) {
				app.store.Mutate(func(c *state.Config) { v := c.Widgets[id]; v.GamePositionManual = true; c.Widgets[id] = v })
				app.dirty = true
			}
			// Resizing retains the panel and its wallpaper, even at a small
			// size. A title drop at an edge or the icon button is intentional.
			if !resized {
				app.dockOnTitleDrop(id, hwnd, start)
			}
			app.updateWidgetGeometry(id, hwnd)
		}
		return 0
	case WM_MOUSEWHEEL:
		if state.IsWebID(id) {
			return callDefault(hwnd, uint32(msg), wparam, lparam)
		}
		if app.guideBlocksPicker(hwnd) {
			return 0
		}
		if id == "news" {
			step := 1
			if int16(HIWORD(wparam)) > 0 {
				step = -step
			}
			_, height := getClient(hwnd)
			app.newsMu.Lock()
			count := len(app.newsSnapshot.Items)
			app.newsMu.Unlock()
			visible := newsVisibleRows(height)
			app.newsOffset = clamp(app.newsOffset+step, 0, max(0, count-visible))
			invalidate(hwnd)
			return 0
		}
		if id == "todo" {
			step := 1
			if int16(HIWORD(wparam)) > 0 {
				step = -step
			}
			_, height := getClient(hwnd)
			list := app.store.Snapshot().Todos
			visible := todoVisibleRows(height)
			app.todoOffset = clamp(app.todoOffset+step, 0, max(0, len(todoOrderedIndices(list, app.todoFilter))-visible))
			invalidate(hwnd)
			return 0
		}
		if id != "" && id != "_picker" {
			_, collapsed := app.dockStatus(id)
			if !collapsed {
				_, h := getClient(hwnd)
				w, _ := getClient(hwnd)
				docH := app.widgetDocumentHeight(id, w, h)
				if docH > h {
					step := 48
					if int16(HIWORD(wparam)) > 0 {
						step = -step
					}
					app.scrollOffsets[id] = clampScroll(app.scrollOffsets[id]+step, docH, h)
					if id == "weather" {
						app.layoutEditor(id, hwnd)
					}
					invalidate(hwnd)
				}
			}
			return 0
		}
		if id == "_picker" {
			if app.webAddOpen {
				return 0
			}
			w, h := getClient(hwnd)
			g := app.pickerUI(w, h)
			delta := max(32, int(76*g.Zoom))
			if int16(HIWORD(wparam)) > 0 {
				delta = -delta
			}
			pt := POINT{X: int32(int16(LOWORD(lparam))), Y: int32(int16(HIWORD(lparam)))}
			pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
			if int(pt.X) >= g.LeftX && int(pt.X) < g.LeftX+g.LeftW && int(pt.Y) >= g.PanelTop && int(pt.Y) < g.PanelBottom {
				app.pickerLeftScroll = g.clampLeftScroll(app.pickerLeftScroll + delta)
			} else if !g.GridHidden {
				app.pickerScroll = g.scroll(app.pickerScroll, delta)
			}
			invalidate(hwnd)
		}
		return 0
	case WM_COMMAND:
		if id == "_picker" && app.percentChanged(lparam, HIWORD(wparam)) {
			return 0
		}
		if HIWORD(wparam) == 0 && app.activateSelectorControl(hwnd, lparam) {
			return 0
		}
		if id == "note" && lparam == app.noteEdit && HIWORD(wparam) == 0x300 {
			app.noteDirty, app.notePending = true, true
			invalidate(hwnd)
		}
		if id == "focus" && lparam == app.focusTaskEdit && HIWORD(wparam) == 0x300 {
			app.focusTaskDirty = true
		}
		if id == "weather" && lparam == app.weatherEdit && HIWORD(wparam) == 0x300 {
			app.weatherQueryChanged()
		}
		if id == "stocks" && lparam == app.stockEdit && HIWORD(wparam) == 0x300 {
			app.stockQueryChanged()
		}
		if id == "crypto" && lparam == app.cryptoEdit && HIWORD(wparam) == 0x300 {
			if app.scrollOffsets != nil {
				app.scrollOffsets[id] = 0
			}
			invalidate(hwnd)
		}
		return 0
	case WM_USER + 25:
		pending := app.marketRepaint.Swap(0)
		if pending&1 != 0 {
			app.redrawWidgets("stocks")
		}
		if pending&2 != 0 {
			app.redrawWidgets("crypto")
		}
		return 0
	case WM_USER + 26:
		app.acceptFPS()
		return 0
	case WM_USER + 27:
		app.redrawWidgets("gaming", "system")
		return 0
	case WM_USER + 28:
		app.redrawWidgets("news")
		return 0
	case WM_USER + 29:
		app.redrawWidgets("weather")
		return 0
	case WM_USER + 30:
		app.redrawWidgets("cleaner", "workbench")
		return 0
	case WM_USER + 24:
		app.acceptQuiet()
		if d := app.handles["dnd"]; d != 0 {
			app.layoutEditor("dnd", d)
		}
		return 0
	case WM_USER + 22:
		for {
			select {
			case result := <-app.weatherSearchReady:
				if result.seq == app.weatherSearchSeq {
					app.weatherSuggestions = result.places
					invalidate(app.handles["weather"])
				}
			default:
				return 0
			}
		}
	case WM_TIMER:
		if app.titleDrag.hwnd == app.hwnd && app.hwnd != 0 {
			// While holding a real caption drag, defer cosmetic animation
			// and routine gaming readout. One normal refresh resumes them.
			if wparam == gamingReadoutTimer || wparam == gamingChartTimer || wparam == pageBeatTimer || wparam == studioIdleTimer || wparam == comicFXTimer || wparam == 3 {
				return 0
			}
		}
		if wparam == gamingChartTimer && hwnd == app.hwnd {
			app.tickGamingChart(time.Now())
			return 0
		}
		if wparam == gamingReadoutTimer && hwnd == app.hwnd {
			now := time.Now()
			app.tickGamingFPS(now)
			app.tickGameProcessCPU(now)
			return 0
		}
		if wparam == pageBeatTimer && hwnd == app.hwnd {
			tickPageBeat(hwnd)
			return 0
		}
		if wparam == studioIdleTimer {
			app.studioIdleTick(hwnd)
			return 0
		}
		if wparam == comicFXTimer {
			app.comicTick(hwnd)
			return 0
		}
		if hwnd == app.hwnd {
			if wparam == 2 {
				app.stepPickerZoom()
			} else if wparam == 3 {

				if cleaner := app.handles["cleaner"]; cleaner != 0 {
					app.cleanMu.Lock()
					busy := app.cleanBusy
					app.cleanMu.Unlock()
					frame := int(time.Now().UnixMilli()/180) % 8
					if busy && frame != app.cleanAnimFrame {
						app.cleanAnimFrame = frame
						invalidate(cleaner)
					}
				}
			} else if wparam == 1 {
				app.tick()
			}
		}
		return 0
	case mimiFrameMessage:
		if hwnd == app.hwnd && app.mimiClock.consume(wparam) {
			app.tickMimi(hwnd)
		}
		return 0
	case WM_USER + 21:
		app.finishWebLoaderInstall()
		return 0
	case WM_CTLCOLOREDIT, WM_CTLCOLORSTATIC:
		if lparam == app.noteEdit && app.noteEdit != 0 {
			background, foreground := notePaper(app.store.Snapshot().NoteColor)
			pSetTextColor.Call(wparam, foreground)
			pSetBkColor.Call(wparam, background)
			return noteBrush(app.store.Snapshot().NoteColor)
		}
		pSetTextColor.Call(wparam, ink)
		pSetBkMode.Call(wparam, TRANSPARENT)
		return editBackgroundBrush
	case WM_CLOSE:
		if id == "note" && aIsNoteReady() {
			if err := app.saveCurrentNote(); err != nil {
				message(hwnd, "筆記儲存失敗", err.Error())
				return 0
			}
		}
		if id == "focus" && app.focusTaskEdit != 0 {
			if err := app.saveCurrentFocusTask(); err != nil {
				message(hwnd, "專注任務儲存失敗", err.Error())
				return 0
			}
		}
		if id == "_picker" {
			app.closePickerWindow()
		} else {
			pDestroyWindow.Call(hwnd)
			if id == "gaming" && gamingOverlayOnly {
				pDestroyWindow.Call(app.hwnd)
			}
		}
		return 0
	case 0x0218: // WM_POWERBROADCAST
		if wparam == 0x0004 && app.workbench.wakeHandle != 0 && app.workbench.cancelWake() { // PBT_APMSUSPEND
			app.workbench.status = "wake-ended"
		}
	case WM_DESTROY:
		if (id == "workbench" || hwnd == app.hwnd) && app.workbench.wakeHandle != 0 && app.workbench.cancelWake() {
			app.workbench.status = "wake-ended"
		}
		app.discardDestroyedTitleDrag(hwnd)
		if m := app.comic[hwnd]; m != nil {
			m.studio.stop(hwnd)
			m.studio.free()
		}
		pKillTimer.Call(hwnd, comicFXTimer)
		delete(app.comic, hwnd)
		delete(app.selectorNative.controls, hwnd)
		if id == "_picker" || hwnd == app.hwnd {
			delete(app.windows, hwnd)
			app.selectCryptoStream("")
			app.releasePickerFrame()
			pKillTimer.Call(hwnd, 1)
			pKillTimer.Call(hwnd, gamingReadoutTimer)
			pKillTimer.Call(hwnd, gamingChartTimer)
			pKillTimer.Call(hwnd, 3)
			stopMimiFrameClock(&app.mimiClock)
			closePetDialogue()
			if app.mimiPet.h != 0 {
				pDestroyWindow.Call(app.mimiPet.h)
			}
			releaseMimiPortrait()
			app.closeReminder(time.Now(), false)
			pPostQuit.Call(0)
		} else if id != "" {
			delete(app.windows, hwnd)
			delete(app.handles, id)
			if id == "cleaner" {
				pKillTimer.Call(app.hwnd, 3)
			}
			if id == "gaming" {
				pKillTimer.Call(app.hwnd, gamingChartTimer)
				pKillTimer.Call(app.hwnd, gamingReadoutTimer)
				app.gameOptionsOpen = false
				app.cancelAutomaticBenchmark()
				app.gameBench.open = false
				app.closeFPSSetup()
				app.stopOwnedPresentMon()
				app.gameAutoCaptureAttemptPID, app.gameCaptureManualStopPID = 0, 0
				app.gameTargetPID, app.gameTargetHWND, app.gameTargetExe, app.gameTargetTitle = 0, 0, "", ""
				app.lastGameBackgroundScan = time.Time{}
				app.gameTelemetry.ownedFPS = fpsSampleInput{}
				app.rtssFPS = rtssFPSState{}
				if app.pmFPSWorker != nil {
					app.pmFPSWorker.cancel()
				}
			}
			if id == "note" {
				app.noteEdit = 0
			}
			if id == "focus" {
				app.focusTaskEdit = 0
				app.focusDurationEdits = [3]uintptr{}
			}
			if id == "todo" {
				app.todoEdit = 0
			}
			if id == "stocks" {
				app.stockEdit = 0
			}
			if id == "crypto" {
				app.selectCryptoStream("")
				app.cryptoEdit = 0
			}
			if id == "weather" {
				app.weatherEdit = 0
			}
			if id == "dnd" {
				app.quietEdit = 0
			}
			if id == "clock" {
				app.clockAlarmEdit = 0
			}
			if id == "calendar" {
				app.calendarEventEdit = 0
			}
			if id == "news" {
				app.newsEdit = 0
			}
			if state.IsWebID(id) {
				app.closeEmbeddedWebView(id)
			}
			delete(app.webEditors, id)
			delete(app.webNameEditors, id)
			if !app.exiting {
				_ = app.store.Update(func(c *state.Config) { w := c.Widgets[id]; w.Visible = false; c.Widgets[id] = w })
			}
			if app.mimiShouldExitWithLastWidget() {
				app.exitAllWidgetsAndApp()
				return 0
			}
			if !app.exiting && len(app.handles) == 0 && !app.mimiPet.showing {
				app.showPickerFront()
			}
			if !app.exiting {
				invalidate(app.hwnd)
			}
		}
		return 0
	}
	return callDefault(hwnd, uint32(msg), wparam, lparam)
}
func aIsNoteReady() bool { return app != nil && app.noteEdit != 0 }
func callDefault(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := pDefWndProc.Call(hwnd, uintptr(msg), w, l)
	return r
}
func (a *Application) hitTest(hwnd uintptr, id string, lparam uintptr) uintptr {
	rect := getRect(hwnd)
	x := int(int16(lparam&0xffff)) - int(rect.Left)
	y := int(int16((lparam>>16)&0xffff)) - int(rect.Top)
	w, h := getClient(hwnd)
	if x < 0 || y < 0 || x >= w || y >= h {
		return HTCLIENT
	}
	if id != "_picker" {
		if _, collapsed := a.dockStatus(id); collapsed {
			if !collapsedTabHit(studioStyle, x, y) {
				return signed(-1) // HTTRANSPARENT: gaps in a collapsed badge are desktop.
			}
			return HTCLIENT
		}
	}
	// Hit testing runs for every mouse movement while a window is dragged.
	// Read only this widget instead of JSON cloning the whole configuration.
	widget, _ := a.store.Widget(id)
	locked := id != "_picker" && widget.Locked
	if !locked {
		if hit := resizeHitCode(x, y, w, h, 9); hit != 0 {
			return uintptr(hit)
		}
	}
	if locked {
		return HTCLIENT
	}
	if id == "_picker" {
		if y < 48 && x < w-240 {
			return HTCAPTION
		}
		return HTCLIENT
	}
	headerW := w
	if a.widgetDocumentHeight(id, w, h) > h && a.widgetDocumentHeight(id, max(80, w-widgetScrollbarGutter), h) > h {
		headerW = max(80, w-widgetScrollbarGutter)
	}
	if id == "gaming" && widget.Compact && gamingIconButton(headerW).contains(x, y) {
		return HTCLIENT
	}
	if !widget.Compact && smallPanelButton(id, headerW, h).contains(x, y) {
		return HTCLIENT
	}
	if id == "stocks" && !widget.Compact && !smallPanel(id, w, h) && stockTabAt(headerW, x, y) != "" {
		return HTCLIENT
	}
	if y < 46 && x < headerW-130 {
		return HTCAPTION
	}
	return HTCLIENT
}
func (a *Application) updateWidgetGeometry(id string, hwnd uintptr) {
	// Commit one final rectangle after a physical drag. Writing a position on
	// every WM_MOVE caused needless contention with periodic config saves and
	// left transient off-screen coordinates in the persistent settings.
	if a.edge[id] != nil || a.sizingWindow == hwnd {
		return
	}
	r := getRect(hwnd)
	w, h := getClient(hwnd)
	if w < 150 || h < 100 {
		return
	}
	old, _ := a.store.Widget(id)
	// Preserve real geometry even on multi-monitor systems.
	if old.X == int(r.Left) && old.Y == int(r.Top) && old.Width == w && old.Height == h {
		return
	}
	old.X = int(r.Left)
	old.Y = int(r.Top)
	old.Width = w
	old.Height = h
	a.store.Mutate(func(c *state.Config) { c.Widgets[id] = old })
	a.dirty = true
}
func (a *Application) tick() {
	a.retractIdleDock(time.Now())
	a.tickQuiet()
	if a.focusRunning {
		remaining := time.Until(a.focusDeadline)
		if remaining <= 0 {
			n := a.focusCompletionNotice(time.Now(), a.store.Snapshot())
			a.advanceFocusPhase(true)
			a.offerReminder(n, n.at)
		} else {
			a.focusSeconds = int((remaining + time.Second - 1) / time.Second)
		}
	}
	now := time.Now()
	a.expireWorkbenchWake(now)
	cAlarm := a.store.Snapshot()
	a.tickReminders(now, cAlarm)
	alarmMinute, alarmDate := now.Format("15:04"), now.Format("2006-01-02")
	for id, hwnd := range a.handles {
		if id != "gaming" && widgetLayer(cAlarm.Widgets[id]) == "top" && !isPinned(hwnd) {
			applyLayer(hwnd, "top")
		}
	}
	a.repairDesktopBottomLayer(cAlarm)
	var due []int
	for i, alarm := range cAlarm.Alarms {
		if alarm.Enabled && alarm.Time == alarmMinute && alarm.LastDate != alarmDate {
			due = append(due, i)
		}
	}
	if len(due) > 0 {
		a.update(func(c *state.Config) {
			for _, i := range due {
				if i < len(c.Alarms) {
					c.Alarms[i].LastDate = alarmDate
				}
			}
		})
		a.offerReminder(reminderNotice{kind: timedAlarm, at: now, count: len(due)}, now)
	}
	if a.noteDirty && a.noteEdit != 0 {
		note := windowText(a.noteEdit)
		a.store.Mutate(func(c *state.Config) { c.NoteText = note })
		a.noteDirty = false
		a.dirty = true
	}
	if a.focusTaskDirty && a.focusTaskEdit != 0 {
		task := strings.TrimSpace(windowText(a.focusTaskEdit))
		a.store.Mutate(func(c *state.Config) { c.FocusTask = task })
		a.focusTaskDirty = false
		a.dirty = true
	}
	if a.dirty && a.sizingWindow == 0 && time.Since(a.lastSave) > 3*time.Second {
		if err := a.store.Save(); err != nil {
			a.noteSaveError = err.Error()
		} else {
			a.dirty = false
			a.noteSaveError = ""
			a.notePending = false
			a.lastSave = time.Now()
		}
		if hwnd := a.handles["note"]; hwnd != 0 {
			invalidate(hwnd)
		}
	}
	// Camera/game/device scans and cache refreshes are routine; scheduling
	// them on the next tick keeps window movement responsive. Clock/focus,
	// alarm and note bookkeeping above still execute during a long drag.
	if a.titleDrag.hwnd != 0 && a.titleDrag.hwnd == a.hwnd {
		return
	}
	a.syncGameFocus(cAlarm.DeskGameFocus)
	if !a.gameFocusActive && a.widgetExpanded("workbench") && !cAlarm.Widgets["workbench"].Compact && a.workbench.sample(now) {
		invalidate(a.handles["workbench"])
	}
	if a.handles["system"] != 0 || a.handles["gaming"] != 0 || a.handles["cleaner"] != 0 {
		a.readTelemetry()
	}
	if a.handles["gaming"] != 0 {
		a.refreshAudioVolume()
		if cfg, _ := a.store.Widget("gaming"); !cfg.Compact {
			a.refreshGamingAudioNames(false)
		}
	}
	if a.handles["gaming"] != 0 {
		a.sysMu.Lock()
		cpu, gpu, hasGPU := a.sys.CPU, a.sys.GPUUtil, a.sys.GPUUtilAvailable
		a.sysMu.Unlock()
		a.gameCPUHistory = append(a.gameCPUHistory, cpu)
		if hasGPU {
			a.gameGPUHistory = append(a.gameGPUHistory, gpu)
		} else {
			a.gameGPUHistory = append(a.gameGPUHistory, -1)
		}
		if len(a.gameCPUHistory) > 60 {
			a.gameCPUHistory = a.gameCPUHistory[len(a.gameCPUHistory)-60:]
			a.gameGPUHistory = a.gameGPUHistory[len(a.gameGPUHistory)-60:]
		}
	}
	a.pollFPSConsent()
	if a.handles["gaming"] != 0 {
		a.pollFPSSetup()
		a.beginFPSSetup(false)
		a.maybeOfferBundledFPS()
	}
	a.syncGameFocus(cAlarm.DeskGameFocus)
	a.refreshGamingFollow()
	a.stepGameBenchmark(now)
	if !a.gameFocusActive {
		a.autoTempCleanupIfDue()
	}
	if a.handles["gaming"] != 0 {
		a.refreshGameTelemetry()
		a.sampleGamingNetworkChart()
	}
	// Redraw only panels whose content changes each second. Repainting every
	// wallpaper-backed window during a drag caused regular visible stalls.
	for hwnd, id := range a.windows {
		if hwnd == a.sizingWindow {
			continue
		}
		if _, collapsed := a.dockStatus(id); collapsed {
			continue
		}
		switch id {
		case "crypto":
			if !a.gameFocusActive && cAlarm.CryptoChartRange == "1S" {
				invalidate(hwnd)
			}
		case "clock", "calendar", "focus", "gaming":
			invalidate(hwnd)
		case "system", "cleaner":
			if !a.gameFocusActive {
				invalidate(hwnd)
			}
		}
	}
	if a.gameFocusActive {
		return // Keep alarms, game measurements and explicit clicks; defer background work.
	}
	if a.handles["news"] != 0 && time.Since(a.lastNewsFetch) > 30*time.Minute {
		a.lastNewsFetch = time.Now()
		a.fetchNews(a.store.Snapshot().NewsQuery)
	}
	if a.handles["weather"] != 0 && time.Since(a.lastWeatherFetch) > 10*time.Minute {
		a.lastWeatherFetch = time.Now()
		a.fetchWeather(a.store.Snapshot().WeatherQuery)
	}
	if a.widgetExpanded("crypto") {
		if now.Sub(a.lastCryptoFetch) >= 5*time.Second {
			a.lastCryptoFetch = now
			a.fetchVisibleCrypto(cAlarm)
			a.fetchChart(cAlarm.SelectedCryptoSymbol, cAlarm.CryptoChartRange)
		}
	} else {
		a.lastCryptoFetch = time.Time{}
		a.selectCryptoStream("")
	}
	if a.widgetExpanded("stocks") {
		if now.Sub(a.lastStockTapeFetch) >= 6*time.Second {
			a.lastStockTapeFetch = now
			if cAlarm.StockChartRange == "1S" {
				a.fetchChart(stockDisplaySymbol(cAlarm), "1S")
			}
		}
		if now.Sub(a.lastFetch) >= 15*time.Second {
			a.lastFetch = now
			a.fetchVisibleStocks(cAlarm)
			a.fetchChart(stockDisplaySymbol(cAlarm), cAlarm.StockChartRange)
		}
	} else {
		a.lastStockTapeFetch = time.Time{}
		a.lastFetch = time.Time{}
	}
}

// The UI thread owns native handles and visibility; workers only post a message.
func (a *Application) widgetExpanded(id string) bool {
	_, collapsed := a.dockStatus(id)
	return a.handles[id] != 0 && !collapsed
}

func (a *Application) redrawWidgets(ids ...string) {
	for _, id := range ids {
		if hwnd := a.handles[id]; hwnd != a.sizingWindow && a.widgetExpanded(id) {
			invalidate(hwnd)
		}
	}
}

func (a *Application) requestMarketRedraw(symbol string) {
	var mask uint32 = 1
	if strings.HasSuffix(symbol, ":CRYPTO") {
		mask = 2
	}
	for {
		old := a.marketRepaint.Load()
		if old&mask != 0 {
			return
		}
		if a.marketRepaint.CompareAndSwap(old, old|mask) {
			if old == 0 {
				if ok, _, _ := pPostMessage.Call(a.hwnd, WM_USER+25, 0, 0); ok == 0 {
					a.marketRepaint.Store(0)
				}
			}
			return
		}
	}
}

func (a *Application) fetchVisibleStocks(c state.Config) {
	hwnd := a.handles["stocks"]
	w, h := getClient(hwnd)
	selected := stockDisplaySymbol(c)
	if smallPanel("stocks", w, h) || c.Widgets["stocks"].Compact {
		a.fetchQuote(selected)
		return
	}
	paintW, docH := stockBodySize(w, h, widgetScrollbarGutter)
	visible := max(1, stockDetailLayout(paintW, docH).visibleRows())
	for _, symbol := range marketPageSymbols(selected, stockWatchlist(c), a.stockPage, visible) {
		a.fetchQuote(symbol)
	}
}

func (a *Application) fetchVisibleCrypto(c state.Config) {
	w, h := getClient(a.handles["crypto"])
	if smallPanel("crypto", w, h) || c.Widgets["crypto"].Compact {
		a.fetchQuote(c.SelectedCryptoSymbol)
		return
	}
	for _, symbol := range marketPageSymbols(c.SelectedCryptoSymbol, splitSymbols(c.CryptoSymbols), a.cryptoPage, 2) {
		a.fetchQuote(symbol)
	}
}

func (a *Application) advanceFocusPhase(completed bool) {
	a.focusRunning = false
	a.focusPaused = false
	a.focusDeadline = time.Time{}
	if a.focusBreak {
		a.focusBreak = false
		a.focusPeriodSeconds = a.store.Snapshot().FocusMinutes * 60
	} else {
		a.focusBreak = true
		if completed {
			if a.mimiPet.showing {
				a.mimiPet.presence.completionUntil = time.Now().Add(60 * time.Second)
			}
			a.update(func(c *state.Config) { recordFocusFinish(c, time.Now(), a.focusPeriodSeconds) })
		}
		c := a.store.Snapshot()
		a.focusPeriodSeconds = focusBreakMinutes(c.FocusCompleted, c.BreakMinutes, c.FocusLongBreakMinutes, c.FocusLongBreakEvery) * 60
	}
	a.focusSeconds = a.focusPeriodSeconds
	if completed && a.store.Snapshot().FocusAutoStart {
		a.focusRunning = true
		a.focusDeadline = time.Now().Add(time.Duration(a.focusSeconds) * time.Second)
	}
}
func (a *Application) fetchNews(query string) {
	c := a.store.Snapshot()
	locale, region := c.Language, c.NewsRegion
	edition := news.ResolveEdition(locale, region)
	a.newsMu.Lock()
	a.newsRequest++
	request := a.newsRequest
	// Do not keep displaying a different region's headlines while this request runs.
	if a.newsSnapshot.Region != "" && a.newsSnapshot.Region != edition.Region {
		a.newsSnapshot = news.Snapshot{}
		a.newsHero = wallBitmap{}
	}
	a.newsMu.Unlock()
	a.lastNewsFetch = time.Now()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		result := news.FetchLocale(ctx, query, locale, region)
		hero := wallBitmap{}
		if len(result.HeroImage) > 0 {
			if pixels, err := imagePixels(result.HeroImage, false); err == nil {
				hero = pixels
			}
		}
		result.HeroImage = nil
		a.newsMu.Lock()
		if request != a.newsRequest {
			a.newsMu.Unlock()
			return
		}
		a.newsSnapshot = result
		a.newsHero = hero
		a.newsMu.Unlock()
		if a.hwnd != 0 {
			pPostMessage.Call(a.hwnd, WM_USER+28, 0, 0)
		}
	}()
}

func (a *Application) fetchWeather(city string) {
	c := a.store.Snapshot()
	a.lastWeatherFetch = time.Now()
	a.weatherMu.Lock()
	a.weatherRequest++
	request := a.weatherRequest
	if strings.TrimSpace(city) == "" {
		a.weather = weather.Snapshot{}
		a.weatherMu.Unlock()
		return
	}
	a.weatherMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var data weather.Snapshot
		if c.WeatherPlaceName == city && city != "" {
			data = weather.FetchPlace(ctx, weather.Place{Name: city, Label: c.WeatherPlaceLabel, Timezone: c.WeatherPlaceTimezone, Latitude: c.WeatherLatitude, Longitude: c.WeatherLongitude})
		} else {
			data = weather.FetchLocale(ctx, city, c.Language)
		}
		a.weatherMu.Lock()
		if request != a.weatherRequest {
			a.weatherMu.Unlock()
			return
		}
		if data.Err != nil && !a.weather.Updated.IsZero() {
			prior := a.weather
			prior.Err = data.Err
			a.weather = prior
		} else {
			a.weather = data
		}
		a.weatherMu.Unlock()
		pPostMessage.Call(a.hwnd, WM_USER+29, 0, 0)
	}()
}
func (a *Application) fetchQuote(symbol string) {
	if symbol == "" {
		return
	}
	a.quoteMu.Lock()
	if a.refreshing[symbol] {
		a.quoteMu.Unlock()
		return
	}
	a.refreshing[symbol] = true
	a.quoteMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 14*time.Second)
		defer cancel()
		q := market.Snapshot{}
		if strings.HasSuffix(symbol, ":CRYPTO") {
			q = market.FetchKraken(ctx, symbol)
		} else if strings.HasSuffix(symbol, ":TPE") || strings.HasSuffix(symbol, ":TWO") {
			// The exchange and chart supplier have independent failure modes.
			// Waiting for one to time out before starting the other made the
			// watchlist appear frozen for several seconds.
			results := make(chan market.Snapshot, 2)
			go func() { results <- market.FetchTWSE(ctx, symbol) }()
			go func() { results <- market.Fetch(ctx, symbol) }()
			first := <-results
			if first.Price > 0 && first.Err == nil {
				a.publishQuote(symbol, first)
			}
			q = preferredQuote(first, <-results)
		} else {
			q = market.Fetch(ctx, symbol)
		}
		a.publishQuote(symbol, q)
		a.quoteMu.Lock()
		delete(a.refreshing, symbol)
		a.quoteMu.Unlock()
	}()
}

func (a *Application) publishQuote(symbol string, q market.Snapshot) {
	a.quoteMu.Lock()
	previous := a.quote[symbol]
	if q.Price <= 0 && previous.Price > 0 {
		previous.Err = q.Err
		if previous.Err == nil {
			previous.Err = fmt.Errorf("報價來源暫不可用")
		}
		q = previous
	} else if previous.Price > 0 && previous.Updated.After(q.Updated) && !q.Updated.IsZero() {
		q = previous
	}
	a.quote[symbol] = q
	a.secondCharts.invalidate(symbol)
	a.liveTrace[symbol] = appendLiveQuote(a.liveTrace[symbol], q)
	a.quoteMu.Unlock()
	a.requestMarketRedraw(symbol)
}

func chartKey(symbol, rng string) string { return symbol + "|" + rng }
func (a *Application) fetchChart(symbol, rng string) {
	if strings.HasSuffix(symbol, ":CRYPTO") {
		active := ""
		if !a.gameFocusActive && a.widgetExpanded("crypto") {
			active = symbol
		}
		a.selectCryptoStream(active)
	}
	if symbol == "" {
		return
	}
	key := chartKey(symbol, rng)
	a.quoteMu.Lock()
	if a.chartPending[key] {
		a.quoteMu.Unlock()
		return
	}
	refreshEvery := 45 * time.Second
	if rng == "1D" || rng == "1S" {
		refreshEvery = 15 * time.Second
		if strings.HasSuffix(symbol, ":CRYPTO") {
			refreshEvery = 5 * time.Second
		}
	}
	if rng == "1S" && a.stockCharts[key].HasEquityTape() {
		refreshEvery = 5 * time.Second
	}
	if existing, ok := a.stockCharts[key]; ok && time.Since(existing.Fetched) < refreshEvery {
		a.quoteMu.Unlock()
		return
	}
	_, alreadyLoaded := a.stockCharts[key]
	a.chartPending[key] = true
	a.quoteMu.Unlock()
	go func() {
		equityTape := rng == "1S" && !strings.HasSuffix(symbol, ":CRYPTO") && symbol != "IX0001:TPE"
		cacheRoot := filepath.Dir(a.store.Path)
		if equityTape && !alreadyLoaded {
			if cached, ok := market.ReadEquityTape(cacheRoot, symbol); ok {
				a.quoteMu.Lock()
				a.stockCharts[key] = cached
				a.secondCharts.invalidate(symbol)
				a.quoteMu.Unlock()
				a.requestMarketRedraw(symbol)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		q := market.Snapshot{}
		if rng == "1S" {
			q = market.FetchSecondHistory(ctx, symbol)
		} else if strings.HasSuffix(symbol, ":CRYPTO") {
			q = market.FetchKrakenRange(ctx, symbol, rng)
		} else {
			q = market.FetchRange(ctx, symbol, rng)
		}
		a.quoteMu.Lock()
		q = market.MergeBookTrades(a.stockCharts[key], q)
		if rng == "1S" && strings.HasSuffix(symbol, ":CRYPTO") {
			q = market.MergeKrakenSecondHistory(a.stockCharts[key], q)
		}
		if previous := a.stockCharts[key]; equityTape && market.PreferSavedTape(previous, q) {
			previous.Cached, previous.Err, previous.Fetched = true, q.Err, time.Now()
			q = previous
		}
		if len(q.Prices) == 0 {
			if q.Err == nil {
				q.Err = fmt.Errorf("未取得歷史價格")
			}
			if previous := a.stockCharts[key]; len(previous.Prices) > 0 {
				previous.Err, previous.Fetched = q.Err, time.Now()
				q = previous
			}
		}
		a.stockCharts[key] = q
		if rng == "1S" {
			a.secondCharts.invalidate(symbol)
		}
		delete(a.chartPending, key)
		a.quoteMu.Unlock()
		a.requestMarketRedraw(symbol)
		if equityTape && q.HasEquityTape() {
			market.SaveEquityTape(cacheRoot, q)
		}
	}()
}
func (a *Application) getChart(symbol, rng string) market.Snapshot {
	a.quoteMu.Lock()
	defer a.quoteMu.Unlock()
	if rng == "1S" {
		return a.secondCharts.get(symbol, func() market.Snapshot {
			return liveQuoteSnapshot(a.currentQuoteLocked(symbol), a.stockCharts[chartKey(symbol, rng)], a.liveTrace[symbol])
		})
	}
	return a.stockCharts[chartKey(symbol, rng)]
}
func (a *Application) secondLegend(symbol string, chart market.Snapshot) string {
	a.quoteMu.Lock()
	defer a.quoteMu.Unlock()
	return secondHistoryLegend(chart, a.stockCharts[chartKey(symbol, "1S")])
}
func (a *Application) getQuote(symbol string) market.Snapshot {
	a.quoteMu.Lock()
	defer a.quoteMu.Unlock()
	return a.currentQuoteLocked(symbol)
}
func (a *Application) pickerUI(w, h int) pickerGeometry {
	c := a.store.Snapshot()
	pct := a.pickerDisplayScale
	if pct <= 0 {
		pct = float64(nearestPickerZoom(c.QuickPresetScale))
	}
	g := pickerLayout(w, h, pct, len(state.PickerOrder(c)))
	g.Theme = c.ComicTheme
	g.GridHidden = a.pickerGridHidden
	if a.guideAllowsSelection() && !g.GridHidden {
		g.GridBottom = max(g.GridTop+64, min(g.GridBottom, g.FooterY-guidePickerPracticeStrip-6))
		g.MaxScroll = max(0, g.ContentHeight-max(1, g.GridBottom-g.GridTop))
	}
	a.pickerScroll = g.scroll(a.pickerScroll, 0)
	a.pickerLeftScroll = g.clampLeftScroll(a.pickerLeftScroll)
	g.StartupEnabled = a.loginStartup.active()
	return g
}
func (a *Application) update(fn func(*state.Config)) {
	_ = a.store.Update(fn)
	invalidate(a.reminders.hwnd)
	invalidate(a.hwnd)
	for hwnd := range a.windows {
		invalidate(hwnd)
	}
}
func countSelected(c state.Config) int {
	n := 0
	for _, id := range state.PickerOrder(c) {
		if state.PickerWidgetSelected(c, id) {
			n++
		}
	}
	return n
}

func stockDisplaySymbol(c state.Config) string {
	if c.StockView == "indices" {
		return c.SelectedIndexSymbol
	}
	return c.SelectedStockSymbol
}

// Picker controls are placed by one shared geometry. Painting, wheel scrolling,
// and click hit testing use the same viewport and the same saved scroll offset.
func pickerButton(p *Canvas, g pickerGeometry, x, y, w, h int, label string, active bool) {
	if w < 14 || h < 12 {
		return
	}
	r := pickerRect{x, y, w, h}
	drawStudioButtonStyled(p, r, label, active, max(9, pickerS(g, 13)), p.comicInput(r), false, true)
}
func pickerDisabledButton(p *Canvas, g pickerGeometry, x, y, w, h int, label string) {
	p.rounded(x, y, w, h, pickerS(g, 7), cardAlt)
	drawPickerCompleteLabel(p, uiText(label), pickerRect{x + pickerS(g, 3), y, w - 2*pickerS(g, 3), h}, max(9, pickerS(g, 13)), 8, muted, true, true, DT_CENTER)
}

func (a *Application) paintPicker(p *Canvas) {
	w, h := p.W, p.H
	g := a.pickerUI(w, h)
	s := func(v int) int { return pickerS(g, v) }
	p.fill(0, 0, w, h, backdrop)
	p.rounded(0, 0, w, h, s(16), backdrop)
	// Shared background follows the image chooser and is composited behind
	// the opaque, readable controls. The photo alpha never fades text.
	c := a.store.Snapshot()
	pattern, path := studioWallpaper(c, "")
	syncPageBeat(a.hwnd, pattern == "pageflip" && !c.StudioStill)
	body := pickerRect{0, g.PanelTop, w, h - g.PanelTop}
	paintComposedWindowBackground(p, body, pattern, path, c.BackgroundAlpha(""), a.sizingWindow == a.hwnd)
	if pattern == "pageflip" && c.BackgroundAlpha("") > 0 && pageBeatPlaying() {
		drawPageBeat(p, body)
	}
	// Masthead: two-tier manga cover lettering and a printed neon rule.
	p.fill(0, 0, w, g.PanelTop, comicBase)
	accent := colorhex(c.AccentHex)
	p.fill(0, g.PanelTop-2, w, 2, mixComic(comicTrim, accent, 195))
	titleEnd := w - s(216)
	if sceneMastheadFits(w, s, themeSceneKey(c.ComicTheme)) {
		titleEnd = w - s(399)
	}
	drawSceneMasthead(p, w, s, themeSceneKey(c.ComicTheme))
	comicPanel(p, s(12), s(8), s(48), s(46), comicBlue, comicTrim)
	drawBrandIcon(p, s(17), s(11), s(35), s(35))
	p.text("Vantoryn Desk", s(65), s(7), max(s(24), titleEnd-s(65)), s(29), s(24), comicPaper, true, marketLeft|DT_END_ELLIPSIS)
	drawPickerCompleteLabel(p, uiText(studioThemeName(c.ComicTheme)), pickerRect{s(67), s(38), max(s(20), titleEnd-s(67)), s(15)}, max(8, s(10)), 8, comicMint, true, true, DT_LEFT)
	pickerButton(p, g, w-s(198), s(17), s(128), s(34), uiPick("主題與背景", "主题与背景", "Themes", "テーマと背景"), false)
	pickerButton(p, g, w-s(57), s(17), s(39), s(34), "×", false)
	// Original-style left column. ALL controls share one scrollable document.
	drawPickerRail(p, g, false)
	leftY := func(v int) int { return g.leftY(v, a.pickerLeftScroll) }
	prevMotionClip := p.motionClip
	p.motionClip = intersectComicRect(p.motionClip, pickerRect{g.LeftX, g.LeftContentTop, g.LeftW, g.LeftContentBottom - g.LeftContentTop})
	savedLeft, _, _ := pSaveDC.Call(p.HDC)
	if savedLeft != 0 {
		pIntersectClipRect.Call(p.HDC, signed(g.LeftX+2), signed(g.LeftContentTop), signed(g.LeftX+g.LeftW-2), signed(g.LeftContentBottom))
	}
	leftText := func(label string, x, y, width, height, size int, color uintptr, bold bool) {
		r := pickerRect{g.LeftX + s(x), leftY(y), width, s(height)}
		drawPickerCompleteLabel(p, uiText(label), r, max(8, s(size)), max(8, s(size-3)), color, bold, true, DT_LEFT)
	}
	leftText("已選擇", 15, 0, g.LeftW-s(26), 23, 13, muted, true)
	n := countSelected(c)
	// In Preview 16 the count occupied relative Y=29..73 while the first
	// mode row started at 55: the large numeral was covered by buttons.
	leftText(fmt.Sprintf("%d", n), 14, 25, s(58), 38, 29, ink, true)
	leftText("個小工具", 69, 27, g.LeftW-s(79), 33, 12, purple, true)
	for i, mode := range pickerModes {
		r := g.modeRect(i, a.pickerLeftScroll)
		if g.ModeExpanded || i == 0 {
			fx := p.comicInput(r)
			hot, down := fx.hot, fx.down
			frame := comicTrim
			if hot {
				frame = comicMint
			}
			if fx.release >= 0 {
				frame = comicPink
			}
			bg := cardAlt
			if down {
				bg = comicBlueHi
			}
			key := studioKeyKind(mode.Title)
			cap := pickerRect{r.X, r.Y, r.W - 3, r.H - 4}
			keyShell(p, studioStyle, key, pickerRect{r.X + 3, r.Y + 4, r.W - 3, r.H - 4}, comicInk)
			keyShell(p, studioStyle, key, cap, frame)
			keyShell(p, studioStyle, key, pickerRect{cap.X + 2, cap.Y + 2, cap.W - 4, cap.H - 4}, bg)
			glyph, titleBox, detailBox := pickerModeContent(g, r)
			if fx.hot || fx.release >= 0 {
				drawStudioCue(p, r, fx, bg, false)
			}
			if fx.down || fx.release >= 0 {
				drawActionFeedback(p, r, key, mode.Title, bg, studioKeyAccent(key), fx)
			}
			p.trackStudioLane(r, mode.Title, bg, fx, false)
			if glyph.W > 0 {
				drawStudioKeyGlyph(p, key, glyph.X, glyph.Y, glyph.W, studioKeyAccent(key))
			}
			drawPickerCompleteLabel(p, pickerModeTitle(i, r.W), titleBox, max(8, s(12)), 8, ink, true, true, DT_LEFT)
			drawPickerCompleteLabel(p, pickerModeDetail(i, r.W), detailBox, max(8, s(10)), 8, muted, false, true, DT_LEFT)
		} else {
			pickerButton(p, g, r.X, r.Y, r.W, r.H, pickerModeTitle(i, r.W), false)
		}
	}
	leftText("面板大小", 12, 153+g.modeSectionOffset(), g.LeftW-s(28), 18, 12, ink, true)
	for i, v := range pickerZoomPresets {
		r := g.presetRect(i, a.pickerLeftScroll)
		pickerRailButton(p, g, r, fmt.Sprintf("%d%%", v), "", false, c.QuickPresetScale == v)
	}
	startupMark := "□ "
	if g.StartupEnabled {
		startupMark = "✓ "
	}
	pickerRailButton(p, g, g.startupRect(a.pickerLeftScroll), startupMark+loginStartupLabel(), "", false, g.StartupEnabled)
	leftText(uiPick("捲軸滑條顏色", "滚动条颜色", "Scrollbar color", "スクロールバーの色"), 12, 282+g.modeSectionOffset(), g.LeftW-s(29), 18, 12, muted, false)
	for i, color := range pickerColors {
		r := g.studioSwatchRect(i, a.pickerLeftScroll)
		drawStudioSwatch(p, r, color.hex, strings.EqualFold(color.hex, scrollbarSelection(c)))
	}
	r := g.resetRect(a.pickerLeftScroll)
	pickerRailButton(p, g, r, "恢復原始外觀與佈局", "", false, false)
	if savedLeft != 0 {
		pRestoreDC.Call(p.HDC, signed(-1))
	}
	p.motionClip = prevMotionClip
	if g.LeftMaxScroll > 0 {
		trackY := g.LeftContentTop + s(5)
		trackH := g.LeftContentBottom - g.LeftContentTop - s(10)
		thumb := max(s(24), trackH*(g.LeftContentBottom-g.LeftContentTop)/max(1, g.LeftContentHeight))
		pos := (trackH - thumb) * a.pickerLeftScroll / g.LeftMaxScroll
		drawPickerRailTrack(p, g, trackY, trackH, pos, thumb, scrollbarThumb(c, purple))
	}

	// Only the card grid is toggled; both rails and the surrounding footer stay.
	if !g.GridHidden {
		// Center, one vertically scrollable grid, NO PAGES.
		wantedScale := a.pickerDisplayScale
		if wantedScale <= 0 {
			wantedScale = float64(c.QuickPresetScale)
		}
		countW := min(g.CenterW/2, s(172))
		drawPickerCompleteLabel(p, uiText(pickerScaleStatus(g.Zoom, wantedScale)), pickerRect{g.CenterX, g.PanelTop, g.CenterW - countW - s(5), s(27)}, s(17), max(9, s(11)), ink, true, true, DT_LEFT)
		drawPickerCompleteLabel(p, fmt.Sprintf(uiText("%d 個已選 · %d 個已開"), countSelected(c), len(a.handles)), pickerRect{g.CenterX + g.CenterW - countW - s(4), g.PanelTop, countW, s(27)}, max(9, s(12)), 8, muted, true, true, DT_RIGHT)
		p.motionClip = intersectComicRect(prevMotionClip, pickerRect{g.CenterX, g.GridTop, g.CenterW, g.GridBottom - g.GridTop})
		saved, _, _ := pSaveDC.Call(p.HDC)
		if saved != 0 {
			pIntersectClipRect.Call(p.HDC, signed(g.CenterX), signed(g.GridTop), signed(g.CenterX+g.CenterW), signed(g.GridBottom))
		}
		var iconBatch pickerIconBatch
		defer iconBatch.close()
		for idx, id := range state.PickerOrder(c) {
			x, y, cw, ch := g.at(idx, a.pickerScroll)
			if y+ch < g.GridTop || y >= g.GridBottom {
				continue
			}
			bg := cardAlt
			if state.PickerWidgetSelected(c, id) || id == "web_add" {
				bg = card
			}
			r := pickerRect{x, y, cw, ch}
			fx := p.comicInput(r)
			hot, down := fx.hot, fx.down
			frame := comicTrim
			if hot {
				frame = comicMint
				bg = comicBlue
			}
			if down {
				bg = comicBlueHi
			}
			if fx.release >= 0 {
				frame = comicPink
			}
			selected := state.PickerWidgetSelected(c, id) && id != "web_add"
			if selected {
				drawSelectedFrame(p, r, c.ComicTheme, bg, fx)
			} else {
				drawStudioCard(p, r, bg, frame, false, hot)
			}
			if id != "web_add" {
				if !c.StudioStill {
					drawSelectionGesture(p, r, c.ComicTheme, bg, fx)
				}
			} else {
				outer := p.tool
				p.tool = widgetDesign(id)
				animationRect := pickerRect{r.X + 4, r.Y + 4, r.W - 8, r.H - 8}
				p.trackStudioLane(animationRect, id, bg, fx, false)
				if fx.down || fx.release >= 0 {
					drawActionFeedback(p, animationRect, keyPlain, id, bg, toolAccent(p.tool), fx)
				}
				p.tool = outer
			}
			cells := pickerCardContent(g, r)
			if id != "web_add" {
				drawPickerSelection(p, r, cells.badge, c.ComicTheme, selected, bg)
				if a.handles[id] != 0 {
					_, collapsed := a.dockStatus(id)
					dotX, dotY := cells.icon.X+cells.icon.W+s(6), cells.icon.Y+cells.icon.H/2
					p.circle(dotX, dotY, max(2, s(2)), ternaryColor(collapsed, muted, teal))
				}
			}
			drawPickerToolIcon(p, &iconBatch, c, id, cells.icon, c.ComicTheme, hot, ink)
			title := pickerCardTitle(c, id)
			if !drawPickerCardLabel(p, title, cells.title, max(10, s(13)), max(8, s(9)), ink, true, true) {
				// User-defined website titles can be arbitrarily long.
				p.fitLabel(title, cells.title, max(10, s(13)), max(8, s(9)), ink, true, DT_LEFT)
			}
			detail := pickerCardDescription(c, id)
			if !drawPickerCardLabel(p, detail, cells.detail, max(9, s(11)), max(8, s(9)), muted, false, false) && state.IsWebID(id) {
				// An unusually long custom host remains visible in its own widget.
				drawPickerCardLabel(p, pickerWebsiteType(), cells.detail, max(9, s(11)), max(8, s(9)), muted, false, false)
			}
		}
		if saved != 0 {
			pRestoreDC.Call(p.HDC, signed(-1))
		}
		p.motionClip = prevMotionClip
		if g.MaxScroll > 0 {
			trackH := g.GridBottom - g.GridTop - s(12)
			x := g.CenterX + g.CenterW - s(5)
			p.rounded(x, g.GridTop+s(5), s(3), trackH, s(2), cardAlt)
			thumb := max(s(24), trackH*max(1, g.GridBottom-g.GridTop)/(max(1, g.ContentHeight)))
			thumb = min(trackH, thumb)
			pos := (trackH - thumb) * a.pickerScroll / g.MaxScroll
			p.rounded(x-s(1), g.GridTop+s(5)+pos, s(5), thumb, s(3), scrollbarThumb(c, purple))
		}

	}

	// The right rail is a live, offline assistant, not a fake wallpaper preview.
	drawPickerRail(p, g, true)
	title := pickerRect{g.RightX + s(9), g.PanelTop + s(8), g.RightW - 2*s(9), s(26)}
	drawPickerCompleteLabel(p, uiPick("咪咪桌面貓", "咪咪桌面猫", "Mimi the Cat", "ミミ"), title, max(11, s(15)), 8, comicPaper, true, true, DT_CENTER)
	drawStudioMimi(p, g.mimiCardRect(), a.mimiRig, a.mimiPet.showing)
	if r := g.studioPhotoRect(); r.W > 0 {
		drawPickerWallpaperPreview(p, g, r, pattern, path)
	}
	lang := g.languageButtonRect()
	pickerRailButton(p, g, lang, pickerLocaleLabel(), "", false, false)
	pickerRailButton(p, g, g.guideButtonRect(), guideButtonLabel(), "", false, false)
	pickerRailButton(p, g, g.fontSizeButtonRect(), interfaceFontLabel(c.UIFontPercent), "", false, false)

	// Footer controls: both click handling and drawing derive from geometry.
	pickerRailButton(p, g, g.selectRect(), "全選", "", false, false)
	pickerRailButton(p, g, g.clearRect(), "清除", "", false, false)
	shutdown := g.shutdownRect()
	pickerButton(p, g, shutdown.X, shutdown.Y, shutdown.W, shutdown.H, "關閉全部並結束", false)
	gridToggle := g.gridToggleRect()
	pickerButton(p, g, gridToggle.X, gridToggle.Y, gridToggle.W, gridToggle.H, pickerGridToggleLabel(g.GridHidden), g.GridHidden)
	slideLeft := g.OpacityX
	caption := g.opacityCaptionRect()
	valueRect := g.opacityValueRect()
	p.text("%", valueRect.X+valueRect.W, caption.Y, caption.X+caption.W-valueRect.X-valueRect.W, caption.H, s(11), muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	drawPickerCompleteLabel(p, uiText("圖片透明度"), pickerRect{caption.X, caption.Y, valueRect.X - caption.X, caption.H}, max(9, s(11)), 8, muted, false, true, DT_LEFT)
	p.rounded(slideLeft, g.OpacityY, g.OpacityW, s(5), s(3), cardAlt)
	p.rounded(slideLeft, g.OpacityY, g.OpacityW*c.GlobalOpacity/255, s(5), s(3), purple)
	p.circle(slideLeft+g.OpacityW*c.GlobalOpacity/255, g.OpacityY+s(2), s(6), ink)
	r = g.launchRect()
	pickerRailButton(p, g, r, fmt.Sprintf(uiPick("開啟已選 %d 個", "打开已选 %d 个", "Open %d", "%d 件を開く"), n), "", n == 0, true)
	if a.mimiOpen {
		if p.motion != nil {
			p.motion.zones = p.motion.zones[:0]
		}
		a.paintMimiAssistant(p)
		return
	}
	a.paintPickerFocus(p, g, len(state.PickerOrder(c)))
	if a.webAddOpen {
		if p.motion != nil {
			p.motion.zones = p.motion.zones[:0]
		}
		a.paintAddWebsiteOverlay(p)
	} else {
		a.paintGuideHighlight(p)
	}
}

func (a *Application) clickPicker(hwnd uintptr, x, y int, double bool) {
	if a.mimiOpen {
		a.clickMimiAssistant(x, y)
		return
	}
	if a.webAddOpen {
		a.clickAddWebsite(x, y)
		return
	}
	w, h := getClient(hwnd)
	g := a.pickerUI(w, h)
	s := func(v int) int { return pickerS(g, v) }
	if y >= s(17) && y < s(17)+s(34) {
		if x >= w-s(57) && x < w-s(57)+s(39) {
			pPostMessage.Call(hwnd, WM_CLOSE, 0, 0)
			return
		}
		if x >= w-s(198) && x < w-s(198)+s(128) {
			a.showStudioMenu(hwnd, pickerRect{w - s(198), s(17), s(128), s(34)})
			return
		}
	}
	if x >= g.RightX && x < g.RightX+g.RightW {
		if g.guideButtonRect().contains(x, y) {
			a.showMimiGuide()
			return
		}
		if r := g.languageButtonRect(); r.contains(x, y) {
			a.showLanguageChooser(hwnd, r)
			return
		}
		if r := g.fontSizeButtonRect(); r.contains(x, y) {
			a.showInterfaceFontMenu(hwnd, r)
			return
		}
		if r := studioPhotoButton(g.studioPhotoRect()); r.contains(x, y) {
			a.showStudioGallery(hwnd, r, true)
			return
		}
		if g.mimiCardRect().contains(x, y) {
			a.toggleMimiPet()
			return
		}
		if g.launchRect().contains(x, y) {
			if countSelected(a.store.Snapshot()) > 0 {
				a.launchSelected()
			}
			return
		}
	}
	if x >= g.LeftX && x < g.LeftX+g.LeftW && y >= g.LeftContentTop && y < g.LeftContentBottom {
		relative := y + a.pickerLeftScroll - g.LeftContentTop
		for i := range pickerModes {
			r := g.modeRect(i, a.pickerLeftScroll)
			if r.contains(x, y) {
				a.update(func(c *state.Config) {
					for k, v := range c.Widgets {
						if !state.IsWebID(k) && k != "dock" {
							v.Visible = false
							c.Widgets[k] = v
						}
					}
					for _, id := range pickerModes[i].Widgets {
						v := c.Widgets[id]
						v.Visible = true
						c.Widgets[id] = v
					}
				})
				return
			}
		}
		for i, v := range pickerZoomPresets {
			if g.presetRect(i, a.pickerLeftScroll).contains(x, y) {
				a.setPickerZoom(v)
				return
			}
		}
		if g.startupRect(a.pickerLeftScroll).contains(x, y) {
			a.toggleLoginStartup(hwnd)
			return
		}
		if relative >= s(302+g.modeSectionOffset()) && relative < s(324+g.modeSectionOffset()) {

			for i, color := range pickerColors {
				v := color.hex
				if g.studioSwatchRect(i, a.pickerLeftScroll).contains(x, y) {
					a.update(func(c *state.Config) { c.ScrollbarHex = v })
					return
				}
			}
		}
		if g.resetRect(a.pickerLeftScroll).contains(x, y) {
			a.update(func(c *state.Config) {
				d := state.Defaults()
				c.AccentHex, c.ScrollbarHex = d.AccentHex, d.ScrollbarHex
				c.ComicTheme, c.ComicBackdrop = "ink", "match"
				c.GlobalOpacity = 125
				for id, v := range d.Widgets {
					old := c.Widgets[id]
					v.Visible = old.Visible
					v.BackgroundPath = old.BackgroundPath
					v.X = old.X
					v.Y = old.Y
					c.Widgets[id] = v
				}
			})
			purple = colorhex("#8B5CF6")
			a.refreshStudioPalette("ink")
			a.setPickerZoom(100)
			return
		}

	}

	if x >= g.OpacityX && x <= g.OpacityX+g.OpacityW && y >= g.OpacityY-s(10) && y <= g.OpacityY+s(12) {
		a.adjustPickerSlider(2, x)
		return
	}
	if y >= g.FooterY && y < g.FooterY+s(35) {
		if g.shutdownRect().contains(x, y) {
			a.shutdownAllAndExit()
			return
		}
		if g.gridToggleRect().contains(x, y) {
			a.togglePickerGrid(hwnd)
			return
		}
		if g.selectRect().contains(x, y) {
			a.update(func(c *state.Config) {
				for id, v := range c.Widgets {
					v.Visible = true
					c.Widgets[id] = v
				}
			})
			return
		}
		if g.clearRect().contains(x, y) {
			a.update(func(c *state.Config) {
				for id, v := range c.Widgets {
					v.Visible = id == "dock"
					c.Widgets[id] = v
				}
			})
			return
		}
		// Transparency slider is hit-tested above the footer for narrow centers.
	}
	if !g.GridHidden && g.MaxScroll > 0 && x >= g.CenterX+g.CenterW-s(12) && x <= g.CenterX+g.CenterW && y >= g.GridTop && y < g.GridBottom {
		a.pickerScroll = g.scroll(0, (y-g.GridTop)*g.MaxScroll/max(1, g.GridBottom-g.GridTop))
		invalidate(hwnd)
		return
	}
	ids := state.PickerOrder(a.store.Snapshot())
	if idx := g.indexAt(x, y, a.pickerScroll, len(ids)); idx >= 0 {
		id := ids[idx]
		if id == "web_add" {
			a.openAddWebsiteUI()
			return
		}
		if id == "dock" {
			return // the native control center remains checked
		}
		a.update(func(c *state.Config) { cfg := c.Widgets[id]; cfg.Visible = !cfg.Visible; c.Widgets[id] = cfg })
		if double {
			a.showWidget(id)
		}
	}
}

func (a *Application) openPickerCard(x, y int) {
	if a.mimiOpen {
		return
	}
	w, h := getClient(a.hwnd)
	g := a.pickerUI(w, h)
	ids := state.PickerOrder(a.store.Snapshot())
	idx := g.indexAt(x, y, a.pickerScroll, len(ids))
	if idx < 0 {
		return
	}
	id := ids[idx]
	if id == "web_add" {
		a.openAddWebsiteUI()
		return
	}
	if !state.PickerWidgetSelected(a.store.Snapshot(), id) {
		a.update(func(c *state.Config) { v := c.Widgets[id]; v.Visible = true; c.Widgets[id] = v })
	}
	if a.guideAllowsSelection() {
		guide.openPracticeWidgets([]string{id})
		return
	}
	a.showWidget(id)
}

func (a *Application) launchSelected() {
	c := a.store.Snapshot()
	if a.guideAllowsSelection() && guide.openLivePickerSelection(c) {
		return
	}
	selected := 0
	for _, id := range state.PickerOrder(c) {
		if id != "web_add" && state.PickerWidgetSelected(c, id) {
			selected++
			a.showWidget(id)
		}
	}
	// Reopening the selector applies both sides of the selection. Closing via
	// WM_CLOSE also saves an open note before its native window disappears.
	for id, hwnd := range a.handles {
		if !state.PickerWidgetSelected(c, id) {
			pSendMessage.Call(hwnd, WM_CLOSE, 0, 0)
		}
	}
	if selected == 0 {
		message(a.hwnd, "Vantoryn Desk", "請先選擇至少一個工具")
	} else if !a.hidePickerToWidgets() {
		message(a.hwnd, "Vantoryn Desk", "沒有小工具成功開啟，選擇視窗會保留。")
	}
}

// Launching selected tools hides, but does not close, their selector. This
// handoff never creates a desktop cat; the summon button is independent.
func (a *Application) closePickerWindow() {
	// The picker owns the message loop, so hide rather than destroy it
	// while any widget (including the control center) is still open.
	if !a.exiting && !a.hidePickerToWidgets() {
		a.exitAllWidgetsAndApp()
	}
}

func (a *Application) hidePickerToWidgets() bool {
	if a.exiting || len(a.handles) == 0 {
		return false
	}
	a.mimiMarkWidgetHandoff()
	pShowWindow.Call(a.hwnd, SW_HIDE)
	pSetWindowPos.Call(a.hwnd, HWND_NOTOPMOST, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)
	return true
}
func (a *Application) showPickerFront() {
	a.mimiPet.widgetHandoff = false
	// A topmost controller or other widget must not cover the tool selector.
	a.revealPicker(true)
}
func (a *Application) shutdownAllAndExit() {
	// Close widget HWNDs synchronously so native edits can commit first.
	for _, hwnd := range a.handles {
		pSendMessage.Call(hwnd, WM_CLOSE, 0, 0)
	}
	if len(a.handles) > 0 {
		message(a.hwnd, "關閉全部", "有小工具尚未能儲存或關閉，請檢查後重試。")
		return
	}
	if err := a.store.Update(func(c *state.Config) {
		for id, v := range c.Widgets {
			v.Visible = false
			c.Widgets[id] = v
		}
	}); err != nil {
		message(a.hwnd, "關閉全部", fmt.Sprintf(uiText("設定儲存失敗：%s"), err.Error()))
		return
	}
	pDestroyWindow.Call(a.hwnd)
}
func (a *Application) showWidget(id string) {
	if id == "web_add" {
		return
	}
	if id == "market" {
		id = "stocks"
	}
	if wh := a.handles[id]; wh != 0 {
		showWidgetWithoutGameActivation(wh, id, SW_RESTORE)
		cfg, _ := a.store.Widget(id)
		mode := widgetLayer(cfg)
		if id != "gaming" || (mode == "top" && !isPinned(wh)) {
			applyLayer(wh, mode)
		}
		return
	}
	c := a.store.Snapshot()
	cfg, ok := c.Widgets[id]
	if !ok {
		return
	}
	sw, _, _ := pGetSystemMetrics.Call(SM_CXVIRTUALSCREEN)
	sh, _, _ := pGetSystemMetrics.Call(SM_CYVIRTUALSCREEN)
	sx, _, _ := pGetSystemMetrics.Call(SM_XVIRTUALSCREEN)
	sy, _, _ := pGetSystemMetrics.Call(SM_YVIRTUALSCREEN)
	left, top := int(int32(sx)), int(int32(sy))
	scrW, scrH := int(sw), int(sh)
	width, height := cfg.Width, cfg.Height

	if state.IsWebID(id) && !cfg.Compact && cfg.Width == 336 && cfg.Height == 270 && cfg.NormalWidth == 0 {
		size := state.WebsiteComfortSize(c.Website(id).URL)
		width, height = size[0], size[1]
	}
	if width > scrW-40 {
		width = scrW - 40
	}
	if height > scrH-65 {
		height = scrH - 65
	}
	if width < 230 {
		width = 230
	}
	minW, minH := widgetMinSize(id, cfg.Compact)
	width = max(width, min(int(minW), scrW-40))
	height = max(height, min(int(minH), scrH-65))
	if cfg.Compact {
		if id == "gaming" {
			height = state.GamingStripHeight
		} else {
			height = 112
		}
	} else if id != "dock" && height < 170 {
		height = 170
	}
	x, y := cfg.X, cfg.Y
	x, y = clampFloatingPosition(x, y, width, height, left, top, scrW, scrH)
	var workbenchArea RECT
	if id == "workbench" {
		r := RECT{int32(x), int32(y), int32(x + width), int32(y + height)}
		monitor, _, _ := workbenchMonitorFromRect.Call(uintptr(unsafe.Pointer(&r)), MONITOR_DEFAULTTONEAREST)
		workbenchArea = workAreaOnMonitor(monitor, a.hwnd)
		y = max(y, int(workbenchArea.Top))
	}
	if id != "gaming" && (cfg.EdgeDock == "left" || cfg.EdgeDock == "right" || cfg.EdgeDock == "top" || cfg.EdgeDock == "bottom") {
		oldX, oldY, oldW, oldH := x, y, width, height
		wa := workbenchArea
		if id != "workbench" {
			wa = workArea(a.hwnd)
		}
		savedX, savedY := cfg.EdgeX, cfg.EdgeY
		if savedX == 0 {
			savedX = x
		}
		if savedY == 0 {
			savedY = y
		}
		area := dockBounds{int(wa.Left), int(wa.Top), int(wa.Right), int(wa.Bottom)}
		width, height = edgeTabW, edgeTabH
		x, y = a.dockIconSlot(id, cfg.EdgeDock, area, savedX, savedY)
		a.edge[id] = &edgeState{side: cfg.EdgeDock, normalX: oldX, normalY: oldY, normalW: oldW, normalH: oldH}
	}
	// Independent tool windows keep their own z bands. A shared HWND
	// owner couples their topmost/bottom transitions and can hide them
	// as a group. WS_EX_TOOLWINDOW still keeps them off the taskbar.
	ex := uintptr(WS_EX_TOOLWINDOW)
	if !state.IsWebID(id) {
		ex |= WS_EX_LAYERED
	}
	if id == "gaming" {
		ex |= gameOverlayNoActivate
	}
	if widgetLayer(cfg) == "top" {
		ex |= WS_EX_TOPMOST
	}
	style := uintptr(WS_POPUP | WS_THICKFRAME | WS_SYSMENU | WS_CLIPCHILDREN)
	if id == "dock" {
		style &^= WS_CLIPCHILDREN
	}
	windowTitle := state.WidgetTitle(c, id)
	if !state.IsWebID(id) {
		windowTitle = uiText(windowTitle)
	}
	wh := makeWindow(nameClass, windowTitle, x, y, width, height, ex, style, 0)
	if wh == 0 {
		return
	}
	a.windows[wh] = id
	a.handles[id] = wh
	if id == "cleaner" {
		pSetTimer.Call(a.hwnd, 3, 180, 0)
	}
	if id == "gaming" {
		pSetTimer.Call(a.hwnd, gamingReadoutTimer, gamingFPSReadoutMS, 0)
		pSetTimer.Call(a.hwnd, gamingChartTimer, gamingFPSChartMS, 0)
		a.beginFPSSetup(false)
		if !cfg.Compact {
			a.refreshGamingAudioNames(true)
		}
	}
	a.applyWidgetWindowShape(wh, id, width, height)
	if !state.IsWebID(id) {
		// Layered style is retained for native window effects, but the opacity
		// slider controls ONLY the wallpaper drawn into this opaque surface.
		pSetLayered.Call(wh, 0, 255, LWA_ALPHA)
	}
	showWidgetWithoutGameActivation(wh, id, SW_SHOW)
	applyLayer(wh, widgetLayer(cfg))
	pUpdateWindow.Call(wh)
	a.layoutEditor(id, wh)
	if state.IsWebID(id) {
		a.startEmbeddedWebView(id)
	}
	if id == "stocks" {
		a.fetchVisibleStocks(c)
		a.fetchChart(stockDisplaySymbol(c), c.StockChartRange)
	}
	if id == "weather" {
		a.fetchWeather(c.WeatherQuery)
	}
	if id == "cleaner" {
		a.previewTempCleanup()
	}
	if id == "crypto" {
		a.fetchVisibleCrypto(c)
		a.fetchChart(c.SelectedCryptoSymbol, c.CryptoChartRange)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			_ = market.RefreshCryptoCatalog(ctx)
			a.requestMarketRedraw(":CRYPTO")
		}()
	}
	if id == "news" {
		a.fetchNews(c.NewsQuery)
		a.lastNewsFetch = time.Now()
	}
}
func windowText(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	n, _, _ := pSendMessage.Call(hwnd, 0x000E, 0, 0) // WM_GETTEXTLENGTH
	if n > 32768 {
		n = 32768
	}
	buf := make([]uint16, n+1)
	pSendMessage.Call(hwnd, 0x000D, n+1, uintptr(unsafe.Pointer(&buf[0]))) // WM_GETTEXT
	return syscall.UTF16ToString(buf)
}
func (a *Application) layoutEditor(id string, hwnd uintptr) {
	w, h := getClient(hwnd)
	if smallPanel(id, w, h) {
		a.setEditorVisibility(id, false)
		return
	}
	if id == "crypto" {
		a.setEditorVisibility(id, true)
	}
	if id == "dnd" || id == "stocks" || id == "weather" || id == "todo" || id == "note" || id == "focus" || id == "clock" || id == "calendar" || id == "news" || state.IsWebID(id) {
		if e := a.edge[id]; e != nil && !e.expanded {
			a.setEditorVisibility(id, false)
			return
		}
		if compactVisualMode(a.store.Snapshot().Widgets[id].Compact, h) {
			a.setEditorVisibility(id, false)
			return
		}
		a.setEditorVisibility(id, true)
	}
	if id == "dnd" {
		a.layoutQuietEdit(hwnd, w)
		return
	}
	defer a.refreshInterfaceEditorFont(id)
	if id == "calendar" {
		if a.calendarEventEdit == 0 {
			inst, _, _ := pGetModuleHandle.Call(0)
			a.calendarEventEdit = makeChildEdit(hwnd, 69, h-45, max(80, w-196), 29, false, inst, "日期標註")
			if a.calendarEventEdit != 0 {
				pSetWindowText.Call(a.calendarEventEdit, uintptr(unsafe.Pointer(str(a.calendarEventName()))))
			}
		} else {
			moveChildEdit(a.calendarEventEdit, 69, h-45, max(80, w-196), 29)
		}
	} else if id == "clock" {
		editX, _, _, _, _ := clockControlBounds(w)
		if a.clockAlarmEdit == 0 {
			inst, _, _ := pGetModuleHandle.Call(0)
			a.clockAlarmEdit = makeChildEdit(hwnd, editX, h-56, 84, 34, false, inst, "鬧鐘時間")
			if a.clockAlarmEdit != 0 {
				pSetWindowText.Call(a.clockAlarmEdit, uintptr(unsafe.Pointer(str(a.store.Snapshot().AlarmTime))))
			}
		} else {
			moveChildEdit(a.clockAlarmEdit, editX, h-56, 84, 34)
		}
	} else if id == "focus" {
		g := focusLayoutFor(w, h)
		r := g.taskEdit
		if a.focusTaskEdit == 0 {
			inst, _, _ := pGetModuleHandle.Call(0)
			a.focusTaskEdit = makeChildEdit(hwnd, r.X, r.Y, r.W, r.H, false, inst, "目前任務")
			if a.focusTaskEdit != 0 {
				task := a.store.Snapshot().FocusTask
				if task == "" {
					for _, todo := range a.store.Snapshot().Todos {
						if !todo.Done {
							task = todo.Title
							break
						}
					}
				}
				pSetWindowText.Call(a.focusTaskEdit, uintptr(unsafe.Pointer(str(task))))
			}
		} else {
			moveChildEdit(a.focusTaskEdit, r.X, r.Y, r.W, r.H)
		}
		values := [3]int{a.store.Snapshot().FocusMinutes, a.store.Snapshot().BreakMinutes, a.store.Snapshot().FocusLongBreakMinutes}
		for i := range a.focusDurationEdits {
			r := g.edits[i]
			if a.focusDurationEdits[i] == 0 {
				inst, _, _ := pGetModuleHandle.Call(0)
				a.focusDurationEdits[i] = makeAlignedEdit(hwnd, r.X, r.Y, r.W, r.H, false, 1, inst, [...]string{"工作分鐘", "短休分鐘", "長休分鐘"}[i])
				if a.focusDurationEdits[i] != 0 {
					pSetWindowText.Call(a.focusDurationEdits[i], uintptr(unsafe.Pointer(str(fmt.Sprint(values[i])))))
				}
			} else {
				moveChildEdit(a.focusDurationEdits[i], r.X, r.Y, r.W, r.H)
			}
		}
	} else if id == "note" {
		r := noteToolbarLayout(w, h).editor
		if a.noteEdit == 0 {
			inst, _, _ := pGetModuleHandle.Call(0)
			a.noteEdit = makeChildEdit(hwnd, r.X, r.Y, r.W, r.H, true, inst, "筆記內容")
			if a.noteEdit != 0 {
				pSetWindowText.Call(a.noteEdit, uintptr(unsafe.Pointer(str(a.store.Config.NoteText))))
				pPostMessage.Call(a.noteEdit, WM_SETFONT, getFont(a.store.Snapshot().NoteFontSize, false), 1)
			}
		} else {
			queuePanelBounds(a.noteEdit, r.X, r.Y, max(1, r.W), max(1, r.H))
		}
	} else if id == "stocks" {
		paintW, _ := stockBodySize(w, h, widgetScrollbarGutter)
		r := stockTools(paintW).edit
		if a.stockEdit == 0 {
			inst, _, _ := pGetModuleHandle.Call(0)
			a.stockEdit = makeChildEdit(hwnd, r.X, r.Y, r.W, r.H, false, inst, "搜尋名稱或代號")
			if a.stockEdit != 0 {
				pSendMessage.Call(a.stockEdit, 0x1501, 1, uintptr(unsafe.Pointer(str(uiText("搜尋名稱或代號"))))) // EM_SETCUEBANNER
			}
		} else {
			moveChildEdit(a.stockEdit, r.X, r.Y, r.W, r.H)
		}
		if a.stockEdit != 0 {
			pShowWindow.Call(a.stockEdit, SW_SHOW)
		}
	} else if id == "crypto" {
		paintW := w
		if cryptoDocumentHeight(w, h) > h {
			paintW = max(80, w-widgetScrollbarGutter)
		}
		r := cryptoEditorLayout(paintW, h)
		if a.cryptoEdit == 0 {
			inst, _, _ := pGetModuleHandle.Call(0)
			a.cryptoEdit = makeChildEdit(hwnd, r.X, r.Y, r.W, r.H, false, inst, "搜尋加密貨幣")
			if a.cryptoEdit != 0 {
			}
		} else {
			moveChildEdit(a.cryptoEdit, r.X, r.Y, r.W, r.H)
		}
	} else if id == "weather" {
		paintW := w
		if a.widgetDocumentHeight(id, w, h) > h && a.widgetDocumentHeight(id, max(80, w-widgetScrollbarGutter), h) > h {
			paintW = max(80, w-widgetScrollbarGutter)
		}
		if a.weatherEdit == 0 {
			inst, _, _ := pGetModuleHandle.Call(0)
			a.weatherEdit = makeChildEdit(hwnd, 21, 84, max(50, paintW-137), 25, false, inst, "搜尋天氣地點")
			if a.weatherEdit != 0 {
				pSetWindowText.Call(a.weatherEdit, uintptr(unsafe.Pointer(str(a.store.Config.WeatherQuery))))
				a.weatherSuggestions = nil
			}
		} else {
			moveChildEdit(a.weatherEdit, 21, 84, max(50, paintW-137), 25)
		}
	} else if id == "news" {
		if a.newsEdit == 0 {
			inst, _, _ := pGetModuleHandle.Call(0)
			a.newsEdit = makeChildEdit(hwnd, 19, 82, max(65, w-137), 28, false, inst, "搜尋新聞")
			if a.newsEdit != 0 {
				pSetWindowText.Call(a.newsEdit, uintptr(unsafe.Pointer(str(newsQueryDisplay(a.store.Snapshot().NewsQuery)))))
			}
		} else {
			moveChildEdit(a.newsEdit, 19, 82, max(65, w-137), 28)
		}
	} else if state.IsWebID(id) {
		a.resizeEmbeddedWebView(id)
	} else if id == "todo" {
		if a.todoEdit == 0 {
			inst, _, _ := pGetModuleHandle.Call(0)
			a.todoEdit = makeChildEdit(hwnd, 14, h-55, w-120, 32, false, inst, "新增待辦事項")
			if a.todoEdit != 0 {
			}
		} else {
			moveChildEdit(a.todoEdit, 14, h-55, max(90, w-120), 32)
		}
	}
}
func (a *Application) weatherQueryChanged() {
	if a.weatherSearchCancel != nil {
		a.weatherSearchCancel()
	}
	a.weatherSearchSeq++
	query := strings.TrimSpace(windowText(a.weatherEdit))
	if query == a.store.Snapshot().WeatherQuery {
		a.weatherSuggestions = nil
		invalidate(a.handles["weather"])
		return
	}
	locale := a.store.Snapshot().Language
	a.weatherSuggestions = weather.LocalPlacesLocale(query, locale)
	invalidate(a.handles["weather"])
	if len([]rune(query)) < 2 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.weatherSearchCancel = cancel
	seq := a.weatherSearchSeq
	go func() {
		timer := time.NewTimer(250 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		places, err := weather.SearchPlacesLocale(ctx, query, locale)
		if err != nil || ctx.Err() != nil {
			return
		}
		select {
		case a.weatherSearchReady <- weatherSearchResult{seq, places}:
			pPostMessage.Call(a.hwnd, WM_USER+22, 0, 0)
		default:
		}
	}()
}
func (a *Application) chooseWeatherSuggestion(index int) {
	if index < 0 || index >= len(a.weatherSuggestions) {
		return
	}
	place := a.weatherSuggestions[index]
	if a.weatherSearchCancel != nil {
		a.weatherSearchCancel()
	}
	a.weatherSearchSeq++
	pSetWindowText.Call(a.weatherEdit, uintptr(unsafe.Pointer(str(place.Name))))
	a.weatherSuggestions = nil
	a.weatherMu.Lock()
	a.weather.Err = nil
	a.weatherMu.Unlock()
	a.update(func(c *state.Config) {
		c.WeatherQuery = place.Name
		c.WeatherPlaceName = place.Name
		c.WeatherPlaceLabel = place.Label
		c.WeatherPlaceTimezone = place.Timezone
		c.WeatherLatitude = place.Latitude
		c.WeatherLongitude = place.Longitude
	})
	a.fetchWeather(place.Name)
}
func makeChildEdit(parent uintptr, x, y, w, h int, multiline bool, inst uintptr, name string) uintptr {
	return makeAlignedEdit(parent, x, y, w, h, multiline, 0, inst, name)
}
func makeAlignedEdit(parent uintptr, x, y, w, h int, multiline bool, alignment, inst uintptr, name string) uintptr {
	style := uintptr(WS_VISIBLE|WS_CHILD|ES_AUTOHSCROLL) | alignment
	if multiline {
		style = WS_VISIBLE | WS_CHILD | WS_VSCROLL | ES_MULTILINE | ES_AUTOVSCROLL | ES_WANTRETURN
	} else {
		y, h = centerEditTextBox(y, h)
	}
	r, _, _ := pCreateWindow.Call(0, uintptr(unsafe.Pointer(str("EDIT"))), 0, style, signed(x), signed(y), uintptr(w), uintptr(h), parent, 0, inst, 0)
	if r != 0 {
		nameAccessibleWindow(r, uiText(name))
	}
	return r
}
func centerEditTextBox(y, h int) (int, int) {
	if h <= 22 {
		return y, h
	}
	return y + (h-22)/2, 22
}
func moveChildEdit(hwnd uintptr, x, y, w, h int) {
	y, h = centerEditTextBox(y, h)
	queuePanelBounds(hwnd, x, y, w, h)
}
func (a *Application) setEditorVisibility(id string, show bool) {
	var hwnd uintptr
	switch id {
	case "dnd":
		hwnd = a.quietEdit
	case "note":
		hwnd = a.noteEdit
	case "focus":
		hwnd = a.focusTaskEdit
	case "clock":
		hwnd = a.clockAlarmEdit
	case "calendar":
		hwnd = a.calendarEventEdit
	case "todo":
		hwnd = a.todoEdit
	case "stocks":
		hwnd = a.stockEdit
	case "crypto":
		hwnd = a.cryptoEdit
	case "weather":
		hwnd = a.weatherEdit
	case "news":
		hwnd = a.newsEdit
	}
	if state.IsWebID(id) {
		if edit := a.webEditors[id]; edit != 0 {
			if show {
				pShowWindow.Call(edit, SW_SHOW)
			} else {
				pShowWindow.Call(edit, SW_HIDE)
			}
		}
		// WebView2 is a child controller, not a floating overlay. Toggle it
		// with the parent window's compact and edge-dock state.
		if v := a.webViews[id]; v != nil && v.controller != 0 {
			if !show {
				v.setHostVisible(false)
			} else {
				a.resizeEmbeddedWebView(id)
			}
		}
		return
	}
	if hwnd == 0 {
		return
	}
	cmd := uintptr(SW_HIDE)
	if show {
		cmd = SW_SHOW
	}
	pShowWindow.Call(hwnd, cmd)
	if id == "focus" {
		for _, field := range a.focusDurationEdits {
			if field != 0 {
				pShowWindow.Call(field, cmd)
			}
		}
	}
}

// News and weather have independent native windows and independent editors.
func (a *Application) widgetDocumentHeight(id string, w, h int) int {
	if smallPanel(id, w, h) {
		return h
	}
	if cfg, ok := a.store.Widget(id); ok && cfg.Compact {
		return h
	}
	if id == "gaming" && h < 650 {
		return h
	}
	if id == "weather" {
		return weatherDocumentHeight(w, h)
	}
	if id == "stocks" {
		return stockPanelDocumentHeight(w, h)
	}
	if id == "crypto" {
		return cryptoDocumentHeight(w, h)
	}
	if id == "dock" {
		return max(h, makeDockGeometry(w).DocHeight)
	}
	return virtualWidgetHeight(id, h)
}

func (a *Application) widgetPopup(hwnd uintptr, id string) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	items := []struct {
		command uintptr
		label   string
	}{{1001, "鎖定 / 解鎖視窗"}, {1002, "切換視窗層級"}, {1003, "切換精簡模式"}, {1004, "重新開啟選擇器"}, {1005, "關閉此工具"}, {1006, "更換此工具背景"}, {1007, "移除工具獨立背景"}, {1008, "讓已收合工具回原位"}}
	if id == "gaming" {
		items = append(items, struct {
			command uintptr
			label   string
		}{1010, "開始／停止真實 FPS 擷取"}, struct {
			command uintptr
			label   string
		}{1011, uiPick("啟用內附 FPS 元件", "启用内置 FPS 组件", "Enable bundled FPS", "同梱の FPS を有効にする")}, struct {
			command uintptr
			label   string
		}{1022, uiPick("FPS 量測設定", "FPS 测量设置", "FPS capture settings", "FPS 計測設定")})
	}
	if !state.IsWebID(id) {
		items = append(items, struct {
			command uintptr
			label   string
		}{1012, "圖片透明度 -10%"}, struct {
			command uintptr
			label   string
		}{1013, "圖片透明度 +10%"})
	}
	layerLabels := []string{"視窗層級：最上層", "視窗層級：跟隨目前程式", "視窗層級：最下層"}
	if id == "gaming" {
		layerLabels[1] = uiPick("視窗層級：跟隨遊戲", "窗口层级：跟随游戏", "Window layer: Follow game", "ウィンドウ：ゲームに追従")
	}
	for i, label := range layerLabels {
		pAppendMenu.Call(menu, layerMenuFlags(widgetLayer(a.store.Snapshot().Widgets[id]), i), uintptr(1016+i), uintptr(unsafe.Pointer(str(uiText(label)))))
	}
	if _, ok := state.WidgetDefaultSize[id]; (ok || state.IsWebID(id)) && !a.store.Snapshot().Widgets[id].Compact {
		pAppendMenu.Call(menu, MF_STRING, 1021, uintptr(unsafe.Pointer(str(uiText("套用建議尺寸")))))
	}
	for _, item := range items {
		pAppendMenu.Call(menu, MF_STRING, item.command, uintptr(unsafe.Pointer(str(uiText(item.label)))))
	}
	if state.IsWebID(id) {
		pAppendMenu.Call(menu, MF_STRING, 1014, uintptr(unsafe.Pointer(str(uiText("重新載入網頁")))))
		if state.WebNumber(id) > 0 {
			pAppendMenu.Call(menu, MF_STRING, 1015, uintptr(unsafe.Pointer(str(uiText("刪除此網站")))))
		}
	}
	if id == "clock" || id == "focus" {
		pAppendMenu.Call(menu, MF_STRING, 1019, uintptr(unsafe.Pointer(str(uiPick("提醒音效設定", "提醒音效设置", "Reminder sound settings", "通知音の設定")))))
		pAppendMenu.Call(menu, MF_STRING, 1020, uintptr(unsafe.Pointer(str(uiText("恢復預設提醒音")))))
	}
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	sel := themedPopup(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, pt, hwnd, id)
	pDestroyMenu.Call(menu)
	switch sel {
	case 1022:
		if id == "gaming" {
			if cfg, _ := a.store.Widget(id); cfg.Compact {
				a.setGamingStrip(false, "")
			}
			a.gameOptionsOpen = true
			invalidate(hwnd)
		}
	case 1021:
		if state.IsWebID(id) {
			a.openComfortWebsite(hwnd, id)
			return
		}
		size := state.WidgetDefaultSize[id]
		a.setPanelSize(hwnd, id, size)
	case 1001:
		a.toggleWidget(id, "lock")
	case 1002:
		a.toggleWidget(id, "top")
	case 1016:
		a.setWidgetLayer(id, "top")
	case 1017:
		a.setWidgetLayer(id, "follow")
	case 1018:
		a.setWidgetLayer(id, "bottom")
	case 1003:
		a.toggleWidget(id, "compact")
	case 1004:
		a.showPickerFront()
	case 1005:
		pDestroyWindow.Call(hwnd)
	case 1006:
		a.setBackground(id)
	case 1007:
		a.update(func(c *state.Config) { v := c.Widgets[id]; v.BackgroundPath = ""; c.Widgets[id] = v })
	case 1008:
		a.undockWidget(id)
	case 1010:
		if id == "gaming" {
			a.togglePresentMon()
		}
	case 1011:
		if id == "gaming" {
			a.offerFPSProvider(hwnd)
		}
	case 1012:
		a.changeWidgetOpacity(id, -26)
	case 1013:
		a.changeWidgetOpacity(id, 26)
	case 1014:
		if state.IsWebID(id) {
			a.reloadEmbeddedWebView(id)
		}
	case 1015:
		if state.WebNumber(id) > 0 {
			caption := str("刪除網站")
			prompt := str("確定刪除這個網站小工具及其儲存網址？")
			answer, _, _ := pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(prompt)), uintptr(unsafe.Pointer(caption)), MB_YESNO|MB_ICONWARNING)
			if answer == IDYES {
				a.removeWebsite(id)
			}
		}
	case 1019:
		if id == "clock" {
			a.reminderSoundMenu(timedAlarm, hwnd)
		} else if id == "focus" {
			a.reminderSoundMenu(focusReminderKind(a.focusBreak), hwnd)
		}
	case 1020:
		if id == "clock" || id == "focus" {
			a.update(func(c *state.Config) {
				if id == "clock" {
					c.AlarmSoundPath = ""
				} else {
					c.FocusSoundPath = ""
				}
			})
		}
	}
}
func (a *Application) toggleWidget(id, action string) {
	hwnd := a.handles[id]
	if action == "top" {
		a.chooseLayer(hwnd, id)
		return
	}
	if action == "compact" {
		if id == "gaming" {
			cfg, _ := a.store.Widget(id)
			a.setGamingStrip(!cfg.Compact, "")
			return
		}
		if ed := a.edge[id]; ed != nil {
			if ed.expanded {
				a.collapseDock(id)
			} else {
				a.expandDock(id)
			}
			return
		}
		r := getRect(hwnd)
		wa := workArea(hwnd)
		side := nearestEdgeForCompact(dockBounds{int(wa.Left), int(wa.Top), int(wa.Right), int(wa.Bottom)}, int(r.Left), int(r.Top), int(r.Right-r.Left), int(r.Bottom-r.Top))
		a.dockWidget(id, side)
		return
	}
	a.update(func(c *state.Config) {
		cfg := c.Widgets[id]
		switch action {
		case "lock":
			cfg.Locked = !cfg.Locked
		}
		c.Widgets[id] = cfg
	})
}
func (a *Application) openGamingReport() {
	a.gameReportOpen = !a.gameReportOpen
	if hwnd := a.handles["gaming"]; hwnd != 0 {
		invalidate(hwnd)
	}
}
func (a *Application) setWidgetLayer(id, mode string) {
	if mode != "top" && mode != "follow" && mode != "bottom" {
		return
	}
	if !applyLayer(a.handles[id], mode) {
		message(a.handles[id], "視窗層級", "Windows 未套用所選層級。")
		return
	}
	a.update(func(c *state.Config) {
		v := c.Widgets[id]
		v.LayerMode = mode
		v.AlwaysOnTop = mode == "top"
		if id == "gaming" {
			v.GameLayerExplicit = true
			if mode == "follow" {
				v.GamePositionManual = false
			}
		}
		c.Widgets[id] = v
	})
	if id == "gaming" {
		a.refreshGamingFollow()
	}
	invalidate(a.handles[id])
}

// Mode buttons immediately apply their selection to real native windows.
// Custom website visibility and the control center's own window are preserved.
// The owner-approved control center has only three actions.
func (a *Application) expandAllSelectedWidgets() {
	c := a.store.Snapshot()
	for _, id := range state.PickerOrder(c) {
		if id == "dock" || id == "web_add" || !c.Widgets[id].Visible {
			continue
		}
		if wh := a.handles[id]; wh != 0 {
			if edge := a.edge[id]; edge != nil {
				if !edge.expanded {
					a.expandDock(id)
				}
			}
			cfg := a.store.Snapshot().Widgets[id]
			if cfg.Compact {
				desired := cfg.NormalHeight
				if desired < 175 {
					desired = state.WidgetDefaultSize[id][1]
				}
				width := cfg.NormalWidth
				minWidth, _ := widgetMinSize(id, false)
				if width < int(minWidth) {
					width = state.WidgetDefaultSize[id][0]
				}
				a.store.Mutate(func(c *state.Config) {
					v := c.Widgets[id]
					v.Compact = false
					v.Width = width
					v.Height = desired
					c.Widgets[id] = v
				})
				a.dirty = true
				r := getRect(wh)
				queuePanelBounds(wh, int(r.Left), int(r.Top), width, desired)
			}
			showWidgetWithoutGameActivation(wh, id, SW_RESTORE)
			a.layoutEditor(id, wh)
			invalidate(wh)
		} else {
			a.showWidget(id)
		}
	}
}

// A deliberate "close everything and quit" does not erase the user's saved
// selection. Window destruction callbacks must not reopen the picker.
func (a *Application) exitAllWidgetsAndApp() {
	if a.exiting {
		return
	}
	if a.noteEdit != 0 {
		if err := a.saveCurrentNote(); err != nil {
			message(a.handles["note"], "筆記儲存失敗", err.Error())
			return
		}
	}
	if a.focusTaskEdit != 0 {
		if err := a.saveCurrentFocusTask(); err != nil {
			message(a.handles["focus"], "專注任務儲存失敗", err.Error())
			return
		}
	}
	if err := a.store.Save(); err != nil {
		message(a.hwnd, "設定儲存失敗", err.Error())
		return
	}
	a.exiting = true
	targets := make([]uintptr, 0, len(a.handles))
	for _, h := range a.handles {
		if h != 0 {
			targets = append(targets, h)
		}
	}
	for _, h := range targets {
		pDestroyWindow.Call(h)
	}
	if a.hwnd != 0 {
		pDestroyWindow.Call(a.hwnd)
	}
}

func (a *Application) saveCurrentNote() error {
	if a.noteEdit == 0 {
		return nil
	}
	note := windowText(a.noteEdit)
	if err := a.store.Update(func(c *state.Config) { c.NoteText = note }); err != nil {
		a.noteSaveError = err.Error()
		return err
	}
	a.noteDirty, a.notePending = false, false
	a.noteSaveError = ""
	a.dirty = false
	a.lastSave = time.Now()
	return nil
}

func (a *Application) saveCurrentFocusTask() error {
	if a.focusTaskEdit == 0 {
		return nil
	}
	task := strings.TrimSpace(windowText(a.focusTaskEdit))
	if err := a.store.Update(func(c *state.Config) { c.FocusTask = task }); err != nil {
		return err
	}
	a.focusTaskDirty = false
	return nil
}

func (a *Application) addTodoDraft() {
	if a.todoEdit == 0 {
		return
	}
	draft := strings.TrimSpace(windowText(a.todoEdit))
	if draft == "" {
		return
	}
	a.update(func(c *state.Config) { c.Todos = append(c.Todos, state.Todo{Title: draft}) })
	a.todoFilter, a.todoOffset = 0, 0
	pSetWindowText.Call(a.todoEdit, uintptr(unsafe.Pointer(str(""))))
}

func (a *Application) clickWidget(hwnd uintptr, id string, x, y int, double bool) {
	if _, collapsed := a.dockStatus(id); collapsed {
		if !collapsedTabHit(studioStyle, x, y) {
			return
		}
		a.expandDock(id)
		if id == "gaming" {
			delete(a.edge, id)
			a.updateWidgetGeometry(id, hwnd)
		}
		return
	}
	w, h := getClient(hwnd)
	if id == "gaming" && a.store.Snapshot().Widgets[id].Compact && gamingIconButton(w).contains(x, y) {
		a.collapseGamingToIcon()
		return
	}
	// Scrollable widgets draw their header in a narrower virtual canvas.
	// Hit testing must use that same width or × / compact / lock target the
	// empty gutter instead of the visible buttons.
	headerW := w
	if a.widgetDocumentHeight(id, w, h) > h && a.widgetDocumentHeight(id, max(80, w-widgetScrollbarGutter), h) > h {
		headerW = max(80, w-widgetScrollbarGutter)
	}
	if (pickerRect{headerW - 47, 14, 30, 27}).contains(x, y) {
		pPostMessage.Call(hwnd, WM_CLOSE, 0, 0)
		return
	}
	if (pickerRect{headerW - 83, 14, 30, 27}).contains(x, y) {
		a.toggleWidget(id, "compact")
		return
	}
	if (pickerRect{headerW - 119, 14, 30, 27}).contains(x, y) {
		a.toggleWidget(id, "top")
		return
	}
	if state.IsWebID(id) && webComfortRect(w).contains(x, y) {
		a.openComfortWebsite(hwnd, id)
		return
	}
	if !a.store.Snapshot().Widgets[id].Compact && smallPanelButton(id, headerW, h).contains(x, y) {
		if id == "gaming" {
			a.setGamingStrip(true, "")
			return
		}
		size := state.WidgetDefaultSize[id]
		if id == "stocks" && stockUseDetailSize(w, h) {
			size = state.WidgetDetailSize[id]
		}
		if id == "system" && systemPanelIsSmall(w, h) {
			size = [2]int{446, 370}
		}
		a.setPanelSize(hwnd, id, size)
		return
	}
	if !a.store.Snapshot().Widgets[id].Compact && smallPanel(id, w, h) {
		a.clickSmallPanel(hwnd, id, w, h, x, y)
		return
	}
	if view := stockTabAt(headerW, x, y); id == "stocks" && !a.store.Snapshot().Widgets[id].Compact && view != "" {
		a.update(func(c *state.Config) { c.StockView = view })
		pSetWindowText.Call(a.stockEdit, uintptr(unsafe.Pointer(str(""))))
		a.stockPage = 0
		if a.scrollOffsets != nil {
			a.scrollOffsets[id] = 0
		}
		a.layoutEditor(id, hwnd)
		c := a.store.Snapshot()
		a.fetchVisibleStocks(c)
		a.fetchChart(stockDisplaySymbol(c), c.StockChartRange)
		return
	}
	// All overflowing widgets use the same independent scrollbar gutter.
	if a.scrollGutterHit(id, hwnd, x, y) {
		a.scrollWidgetAt(id, hwnd, y)
		return
	}
	w = headerW // body actions share the same width as the painted document
	if id == "dock" && compactVisualMode(a.store.Snapshot().Widgets[id].Compact, h) && y >= 66 && y <= 96 {
		a.showPickerFront()
		return
	}
	if id != "todo" && a.widgetDocumentHeight(id, w, h) > h && y >= widgetScrollStart(id) {
		y += a.scrollOffsets[id]
		h = a.widgetDocumentHeight(id, w, h)
	}
	c := a.store.Snapshot()
	if state.IsWebID(id) {
		v := a.webViews[id]
		bodyTop := 65
		if v != nil && (v.controller == 0 || v.errorText != "") && y >= bodyTop && y < h-8 {
			if missingWebLoader(v) || strings.Contains(v.errorText, "元件安裝失敗") {
				a.installWebLoaderInteractive(hwnd)
			} else {
				a.reloadEmbeddedWebView(id)
			}
		}
		return
	}
	switch id {
	case "dock":
		g := makeDockGeometry(w)
		kind, index := dockHit(g, x, y)
		if kind == "action" {
			switch index {
			case 0:
				a.showPickerFront()
			case 1:
				a.expandAllSelectedWidgets()
			case 2:
				a.exitAllWidgetsAndApp()
			}
			return
		}

	case "clock":
		if y >= 158 && y < 184 && x >= w-91 {
			maxPage := max(0, (len(c.Alarms)-1)/clockPageSize(h))
			if x < w-58 {
				a.clockAlarmPage = max(0, a.clockAlarmPage-1)
			} else {
				a.clockAlarmPage = min(maxPage, a.clockAlarmPage+1)
			}
			invalidate(hwnd)
			return
		}
		if y >= 187 && y < 187+clockPageSize(h)*34 {
			row := (y - 187) / 34
			index := a.clockAlarmPage*clockPageSize(h) + row
			if index < len(c.Alarms) {
				if x >= w-48 {
					a.changeAlarm(index, true)
				} else if x >= w-103 {
					a.changeAlarm(index, false)
				}
			}
			return
		}
		if y >= h-91 && y < h-64 && x >= w-105 && x < w-23 {
			a.reminderSoundMenu(timedAlarm, hwnd)
			return
		}
		if y >= h-56 && y < h-22 {
			_, saveX, saveW, toggleX, toggleW := clockControlBounds(w)
			if x >= toggleX && x < toggleX+toggleW {
				a.update(func(c *state.Config) {
					for i := range c.Alarms {
						c.Alarms[i].Enabled = false
					}
					c.AlarmEnabled = false
				})
				return
			}
			if x >= saveX && x < saveX+saveW {
				a.addAlarm()
			}
			return
		}
	case "note":
		if a.clickNoteToolbar(x, y, w, h) {
			invalidate(hwnd)
			return
		}
	case "focus":
		g := focusLayoutFor(w, h)
		if g.preset.contains(x, y) {
			a.chooseFocusPreset(hwnd)
			return
		}
		if g.sound.contains(x, y) {
			a.reminderSoundMenu(focusReminderKind(a.focusBreak), hwnd)
			return
		}
		for i, r := range g.options {
			if !r.contains(x, y) {
				continue
			}
			if i == 0 {
				a.update(func(c *state.Config) { c.FocusLongBreakEvery = nextDuration(c.FocusLongBreakEvery, []int{2, 3, 4, 6}) })
			} else if i == 1 {
				a.update(func(c *state.Config) { c.FocusAutoStart = !c.FocusAutoStart })
			} else {
				a.applyFocusDurations()
			}
			return
		}
		for i, r := range g.actions {
			if !r.contains(x, y) {
				continue
			}
			switch i {
			case 0:
				a.toggleFocusTimer()
			case 1:
				a.focusRunning = false
				a.focusPaused = false
				a.focusDeadline = time.Time{}
				a.focusSeconds = a.focusPeriodSeconds
			case 2:
				a.advanceFocusPhase(false)
			}
			invalidate(hwnd)
			return
		}
	case "todo":
		if todoUndoRect(w).contains(x, y) && a.todoUndo.valid {
			u := a.todoUndo
			a.todoUndo = todoDeletion{}
			a.update(func(c *state.Config) { c.Todos = restoreDeletedTodo(c.Todos, u) })
			a.todoFilter, a.todoOffset = 0, 0
			return
		}
		if y > h-60 && x > w-102 {
			a.addTodoDraft()
			return
		}
		if y >= 118 && y < 150 {
			for i := 0; i < 4; i++ {
				if todoTabRect(w, i).contains(x, y) {
					a.todoFilter, a.todoOffset = i, 0
					invalidate(hwnd)
					return
				}
			}
		}
		indices := todoOrderedIndices(c.Todos, a.todoFilter)
		visible := todoVisibleRows(h)
		if len(indices) > visible && y >= h-97 && y < h-68 {
			if x < 70 {
				a.todoOffset = max(0, a.todoOffset-visible)
			} else if x > w-70 {
				a.todoOffset = min(len(indices)-visible, a.todoOffset+visible)
			}
			invalidate(hwnd)
			return
		}
		if x >= 15 && x <= w-15 && y >= 157 && y < 157+visible*44 {
			position := a.todoOffset + (y-157)/44
			if position >= 0 && position < len(indices) {
				idx := indices[position]
				r := todoRowLayout(w, 157+(y-157)/44*44)
				switch {
				case r.remove.contains(x, y):
					a.todoUndo = todoDeletion{c.Todos[idx], idx, true}
					a.update(func(c *state.Config) { c.Todos = append(c.Todos[:idx], c.Todos[idx+1:]...) })
				case r.priority.contains(x, y):
					a.update(func(c *state.Config) { c.Todos[idx].Priority = !c.Todos[idx].Priority })
				case r.toggle.contains(x, y):
					a.update(func(c *state.Config) { c.Todos[idx].Done = !c.Todos[idx].Done })
				}
			}
		}
	case "stocks":
		a.clickStockPanel(hwnd, w, h, x, y, c)
	case "gaming":
		if c.Widgets[id].Compact {
			cards := gamingStatsRects(w)
			if cards[0].contains(x, y) {
				showFPSCaptureHelp(hwnd)
			} else if cards[1].contains(x, y) {
				showCompactTCPHelp(hwnd)
			}
			return // The volume drag and title-bar expand button handle their own events.
		}
		g := gamingCompactRects(w, h)
		if a.gameOptionsOpen {
			a.clickGameOptions(hwnd, w, x, y)
			return
		}
		if a.gameReportOpen {
			if a.clickGameBenchmark(hwnd, w, h, x, y) {
				return
			}
			if y >= 67 && y < 100 && x >= w-110 {
				a.gameReportOpen = false
				invalidate(hwnd)
				return
			}
			if g.Report.contains(x, y) {
				a.gameOptionsOpen = true
				invalidate(hwnd)
			} else if g.Start.contains(x, y) {
				if a.gameTelemetry.history.visible {
					a.gameTelemetry.history.visible = false
					invalidate(hwnd)
				} else {
					a.clickGameCaptureAction(hwnd)
				}
			}
			return
		}
		switch {
		case g.Auto.contains(x, y):
			a.update(func(c *state.Config) { c.GameAutoTarget = !c.GameAutoTarget })
			if c.GameAutoTarget {
				a.stopGamingCapture()
			} else {
				a.gameAutoCaptureAttemptPID, a.gameCaptureManualStopPID = 0, 0
				a.lastGameBackgroundScan = time.Time{}
				a.autoDetectGameTarget()
			}
		case g.Target.contains(x, y):
			if a.chooseGameTarget(hwnd) {
				a.startSelectedGameFPS(hwnd)
			}
		case g.Ping.contains(x, y):
			a.refreshGameTCPFromPanel(hwnd)
		case g.Start.contains(x, y):
			label, _ := a.gameCaptureButton()
			if label == "FPS 設定指引" {
				a.gameOptionsOpen = true
				invalidate(hwnd)
			} else {
				a.clickGameCaptureAction(hwnd)
			}
		case g.Report.contains(x, y):
			a.openGamingReport()
		case g.Volume.contains(x, y) && x >= g.Volume.X+74:
			a.adjustAudioVolume(x, g.Volume)
		case g.Output.contains(x, y):
			a.showAudioDeviceMenu(hwnd, false)
		case g.Input.contains(x, y):
			a.showAudioDeviceMenu(hwnd, true)
		}
		return
	case "workbench":
		if !c.Widgets[id].Compact {
			a.clickWorkbench(hwnd, w, x, y, c)
		}
		return
	case "cleaner":
		g := makeCleanerGeometry(w, h)
		if g.Summary.contains(x, y) {
			a.previewCleanerCandidates(hwnd)
			return
		}
		if g.Scan.contains(x, y) {
			a.previewTempCleanup()
			return
		}
		if g.Confirm.contains(x, y) {
			a.confirmTempCleanup(hwnd)
			return
		}
		if g.Automatic.contains(x, y) {
			a.toggleAutoTempCleanup(hwnd)
			return
		}
	case "market":
		if y >= 75 && y < 190 && x >= w-110 {
			a.fetchQuote("IX0001:TPE")
			return
		}
	case "crypto":
		if cryptoUsesOriginalDetail(w, h) {
			a.clickCryptoLegacyDetail(hwnd, w, h, x, y, c)
		} else {
			a.clickCryptoPanel(hwnd, cryptoPanelLayout(w, h), x, y, c)
		}
	case "calendar":
		if y >= h-45 && y < h-16 {
			if x >= w-123 && x < w-68 {
				a.saveCalendarEvent(false)
			}
			if x >= w-63 && x < w-18 {
				a.saveCalendarEvent(true)
			}
			return
		}
		if detailCalendarTodayRect(w).contains(x, y) {
			a.calendarGoToday(time.Now())
			invalidate(hwnd)
			return
		}
		if (pickerRect{17, 73, 34, 31}).contains(x, y) || (pickerRect{w - 51, 73, 34, 31}).contains(x, y) {
			delta := -1
			if x > w/2 {
				delta = 1
			}
			a.calendarMoveMonth(delta)
			invalidate(hwnd)
		} else if day := calendarDayAt(x, y, w, h, a.calendarYear, a.calendarMonth); day != 0 {
			a.calendarSelectedDay = day
			a.syncCalendarEventEditor()
		}
	case "system":
		if w < 430 || h < 350 {
			rowH := (h - 74 - 4*4) / 5
			if y >= 66+4*(rowH+4) && y < 66+4*(rowH+4)+rowH {
				a.showSystemDriveMenu(hwnd)
			}
		} else {
			gap := 8
			rowH := (h - 77 - 3*gap) / 4
			if x >= 13 && x < 13+(w-34-gap)/2 && y >= 66+2*(rowH+gap) && y < 66+2*(rowH+gap)+rowH {
				a.showSystemDriveMenu(hwnd)
			}
		}
		return
	case "dnd":
		a.clickQuiet(w, x, y)
	case "weather":
		if count := min(6, len(a.weatherSuggestions)); count > 0 && y >= 121 && y < 121+count*33 && x >= 21 && x < w-21 && (y-121)%33 < 30 {
			a.chooseWeatherSuggestion((y - 121) / 33)
			return
		}
		if y >= 80 && y <= 115 && x >= w-107 {
			city := strings.TrimSpace(windowText(a.weatherEdit))
			if city == "" {
				message(hwnd, "天氣地點", "請輸入城市或地點名稱")
				return
			}
			a.update(func(c *state.Config) {
				if c.WeatherPlaceName != city {
					c.WeatherPlaceName = ""
					c.WeatherPlaceLabel = ""
					c.WeatherPlaceTimezone = ""
					c.WeatherLatitude = 0
					c.WeatherLongitude = 0
				}
				c.WeatherQuery = city
			})
			a.fetchWeather(city)
			return
		}
		// Forecast controls remain in this widget; news is no longer embedded.
	case "news":
		for i, query := range newsPresetQueries {
			if newsTopicRect(w, i).contains(x, y) {
				a.update(func(c *state.Config) { c.NewsQuery = query })
				if a.newsEdit != 0 {
					pSetWindowText.Call(a.newsEdit, uintptr(unsafe.Pointer(str(newsQueryDisplay(query)))))
				}
				a.newsOffset = 0
				a.fetchNews(query)
				invalidate(hwnd)
				return
			}
		}
		for i, region := range newsRegionCodes {
			if newsRegionRect(w, i).contains(x, y) {
				if region == "*" {
					region = chooseExtraNewsRegion(hwnd, POINT{int32(x), int32(y)}, c.NewsRegion)
					if region == "" {
						return
					}
				}
				query := newsQueryFromEdit(windowText(a.newsEdit), c.NewsQuery)
				a.update(func(c *state.Config) { c.NewsRegion = region; c.NewsQuery = query })
				a.newsOffset = 0
				a.fetchNews(query)
				invalidate(hwnd)
				return
			}
		}
		if y >= 78 && y <= 116 && x >= w-107 {
			query := newsQueryFromEdit(windowText(a.newsEdit), c.NewsQuery)
			a.update(func(c *state.Config) { c.NewsQuery = query })
			a.newsOffset = 0
			a.fetchNews(query)
			invalidate(hwnd)
			return
		}
		if y >= h-39 && y < h-12 {
			a.newsMu.Lock()
			count := len(a.newsSnapshot.Items)
			a.newsMu.Unlock()
			rows := newsVisibleRows(h)
			if count > rows {
				if x < 69 {
					a.newsOffset = max(0, a.newsOffset-rows)
				} else if x >= w-69 {
					a.newsOffset = min(count-rows, a.newsOffset+rows)
				}
				invalidate(hwnd)
			}
			return
		}
		if y >= newsListTop && y < h-newsFooter {
			a.newsMu.Lock()
			items := append([]news.Item(nil), a.newsSnapshot.Items...)
			a.newsMu.Unlock()
			rows := newsVisibleRows(h)
			idx := a.newsOffset + newsRowAt(y, h)
			if newsRowAt(y, h) >= 0 && idx >= 0 && idx < len(items) && idx < a.newsOffset+rows {
				goToURL(items[idx].URL)
			}
		}
	}
	invalidate(hwnd)
	_ = double
}
func splitSymbols(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Picker zoom presets change both the window and ALL controls inside.
func pickerDimensions(percent int) (int, int) {
	pct := nearestPickerZoom(percent)
	return 900 * pct / 100, 510 * pct / 100
}

func interpolateInt(a, b int, t float64) int { return a + int(math.Round(float64(b-a)*t)) }

func (a *Application) setPickerZoom(percent int) {
	percent = nearestPickerZoom(percent)
	if a.hwnd == 0 {
		return
	}
	currentRect := getRect(a.hwnd)
	wa := workArea(a.hwnd)
	width, height := pickerDimensions(percent)
	width = clamp(width, 660, max(660, int(wa.Right-wa.Left)-12))
	height = clamp(height, 400, max(400, int(wa.Bottom-wa.Top)-12))
	sameSize := width == int(currentRect.Right-currentRect.Left) && height == int(currentRect.Bottom-currentRect.Top)
	if nearestPickerZoom(int(a.pickerDisplayScale)) == percent && sameSize {
		return
	}
	// Preset changes are one native resize and one repaint. Repeated 16 ms
	// window-region changes stalled dragging on lower powered desktops.
	a.pickerZoomMoving = false
	a.releasePickerFrame()
	pKillTimer.Call(a.hwnd, 2)
	a.pickerDisplayScale = float64(percent)
	x := clamp(int(currentRect.Left)+(int(currentRect.Right-currentRect.Left)-width)/2, int(wa.Left), int(wa.Right)-width)
	y := clamp(int(currentRect.Top)+(int(currentRect.Bottom-currentRect.Top)-height)/2, int(wa.Top), int(wa.Bottom)-height)
	a.store.Mutate(func(c *state.Config) { c.QuickPresetScale = percent })
	a.dirty = true
	if sameSize {
		// A monitor can clamp two different presets to the same native size.
		// The scale still changes, so refresh child coordinates on this path.
		a.layoutAddWebsiteEditors()
		a.layoutMimiAssistant()
		invalidate(a.hwnd)
	} else {
		// WM_SIZE owns new bounds, clipping, child layout and the queued paint.
		queuePanelBounds(a.hwnd, x, y, width, height)
	}
}

func (a *Application) stepPickerZoom() {
	if !a.pickerZoomMoving {
		pKillTimer.Call(a.hwnd, 2)
		return
	}
	fraction := float64(time.Since(a.pickerZoomStarted)) / float64(230*time.Millisecond)
	if fraction >= 1 {
		fraction = 1
	}
	t := easeOutCubic(fraction)
	a.pickerDisplayScale = a.pickerZoomFrom + (a.pickerZoomTo-a.pickerZoomFrom)*t
	from, target := a.pickerStartRect, a.pickerEndRect
	x := interpolateInt(int(from.Left), int(target.Left), t)
	y := interpolateInt(int(from.Top), int(target.Top), t)
	w := interpolateInt(int(from.Right-from.Left), int(target.Right-target.Left), t)
	h := interpolateInt(int(from.Bottom-from.Top), int(target.Bottom-target.Top), t)
	// Fast SetWindowPos avoids repeated non-client/layout redraw; only the
	// frozen bitmap is stretched during the transition.
	pSetWindowPos.Call(a.hwnd, 0, signed(x), signed(y), uintptr(w), uintptr(h), SWP_NOZORDER|SWP_NOACTIVATE|SWP_NOREDRAW)
	if fraction >= 1 {
		a.pickerZoomMoving = false
		a.pickerDisplayScale = a.pickerZoomTo
		a.releasePickerFrame()
		setRounded(a.hwnd, w, h)
		a.layoutAddWebsiteEditors()
		pKillTimer.Call(a.hwnd, 2)
		invalidate(a.hwnd)
		if next := a.pickerQueuedPercent; next != 0 {
			a.pickerQueuedPercent = 0
			if next != int(a.pickerZoomTo) {
				pUpdateWindow.Call(a.hwnd)
				a.setPickerZoom(next)
			}
		}
	}
	invalidate(a.hwnd)
}
func validWebsiteURL(s string) bool {
	if len(s) > 2048 || strings.ContainsAny(s, " \n\r\t") {
		return false
	}
	return (strings.HasPrefix(s, "https://") && len(s) > 8) || (strings.HasPrefix(s, "http://") && len(s) > 7)
}

// Individual alpha adjustment is independent of other windows and saved.
// The transparency controls affect wallpaper pixels, NOT text or controls.
func (a *Application) changeWidgetOpacity(id string, delta int) {
	a.update(func(c *state.Config) {
		w := c.Widgets[id]
		w.Opacity = clamp(w.Opacity+delta, 0, 255)
		c.Widgets[id] = w
	})
}

func (a *Application) adjustPickerSlider(mode, x int) {
	if mode != 2 {
		return
	}
	w, h := getClient(a.hwnd)
	g := a.pickerUI(w, h)
	value := clamp((x-g.OpacityX)*255/max(1, g.OpacityW), 0, 255)
	a.update(func(c *state.Config) { c.GlobalOpacity = value })
}

func somePickerButtonPadding(g pickerGeometry) int { return max(9, int(12*g.Zoom)) }

func (a *Application) clickMarketFooter(crypto bool, w, h, x, y int, symbol, current string) {
	controls := marketFooter(crypto, w, h)
	if controls.refresh.contains(x, y) {
		a.fetchQuote(symbol)
		a.fetchChart(symbol, current)
		return
	}
	if next, ok := controls.selectRange(x, y, current); ok {
		a.update(func(c *state.Config) {
			if crypto {
				c.CryptoChartRange = next
			} else {
				c.StockChartRange = next
			}
		})
		a.fetchChart(symbol, next)
	}
}

func (a *Application) toggleFocusTimer() {
	if a.focusRunning {
		remaining := time.Until(a.focusDeadline)
		a.focusSeconds = max(0, int((remaining+time.Second-1)/time.Second))
		a.focusRunning = false
		a.focusPaused = a.focusSeconds > 0
		a.focusDeadline = time.Time{}
	} else {
		a.focusPaused = false
		a.focusRunning = true
		a.focusDeadline = time.Now().Add(time.Duration(a.focusSeconds) * time.Second)
	}
}
