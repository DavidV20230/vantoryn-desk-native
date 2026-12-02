//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	WS_POPUP           = 0x80000000
	WS_VISIBLE         = 0x10000000
	WS_THICKFRAME      = 0x00040000
	WS_SYSMENU         = 0x00080000
	WS_CLIPCHILDREN    = 0x02000000
	WS_CHILD           = 0x40000000
	WS_VSCROLL         = 0x00200000
	WS_EX_TOPMOST      = 0x00000008
	WS_EX_LAYERED      = 0x00080000
	WS_EX_TOOLWINDOW   = 0x00000080
	ES_MULTILINE       = 0x0004
	ES_AUTOVSCROLL     = 0x0040
	ES_WANTRETURN      = 0x1000
	ES_AUTOHSCROLL     = 0x0080
	WM_CREATE          = 1
	WM_DESTROY         = 2
	WM_MOVE            = 3
	WM_SIZE            = 5
	WM_CLOSE           = 16
	WM_SETFOCUS        = 7
	WM_KILLFOCUS       = 8
	WM_KEYDOWN         = 256
	WM_ERASEBKGND      = 20
	WM_PAINT           = 15
	WM_GETMINMAXINFO   = 36
	WM_NCCALCSIZE      = 131
	WM_NCHITTEST       = 132
	WM_COMMAND         = 273
	WM_TIMER           = 275
	WM_LBUTTONDOWN     = 513
	WM_LBUTTONUP       = 514
	WM_LBUTTONDBLCLK   = 515
	WM_MOUSEMOVE       = 512
	WM_RBUTTONUP       = 517
	WM_MOUSEWHEEL      = 522
	WM_ENTERSIZEMOVE   = 0x0231
	WM_CTLCOLOREDIT    = 307
	WM_CTLCOLORSTATIC  = 312
	WM_USER            = 1024
	WM_SETFONT         = 48
	WM_GETTEXT         = 13
	WM_GETTEXTLENGTH   = 14
	CS_HREDRAW         = 2
	CS_VREDRAW         = 1
	CS_DBLCLKS         = 8
	IDC_ARROW          = 32512
	SW_SHOW            = 5
	SW_HIDE            = 0
	SW_RESTORE         = 9
	HTCLIENT           = 1
	HTCAPTION          = 2
	HTLEFT             = 10
	HTRIGHT            = 11
	HTTOP              = 12
	HTTOPLEFT          = 13
	HTTOPRIGHT         = 14
	HTBOTTOM           = 15
	HTBOTTOMLEFT       = 16
	HTBOTTOMRIGHT      = 17
	DT_LEFT            = 0x0
	DT_CENTER          = 1
	DT_RIGHT           = 2
	DT_VCENTER         = 4
	DT_SINGLELINE      = 0x20
	DT_END_ELLIPSIS    = 0x8000
	DT_NOPREFIX        = 0x800
	TRANSPARENT        = 1
	PS_SOLID           = 0
	SRCCOPY            = 0x00CC0020
	LWA_ALPHA          = 2
	GWL_EXSTYLE        = -20
	SM_CXSCREEN        = 0
	SM_CYSCREEN        = 1
	SM_XVIRTUALSCREEN  = 76
	SM_YVIRTUALSCREEN  = 77
	SM_CXVIRTUALSCREEN = 78
	SM_CYVIRTUALSCREEN = 79
	VK_ESCAPE          = 27
	SWP_NOMOVE         = 2
	SWP_NOSIZE         = 1
	SWP_NOZORDER       = 4
	SWP_NOREDRAW       = 8
	SWP_NOACTIVATE     = 16
	SWP_SHOWWINDOW     = 0x0040
	HWND_TOPMOST       = ^uintptr(0)
	HWND_NOTOPMOST     = ^uintptr(1)
	HWND_BOTTOM        = uintptr(1)
	MF_STRING          = 0x0
	MB_YESNO           = 0x0004
	MB_ICONWARNING     = 0x0030
	MB_DEFBUTTON2      = 0x0100
	IDYES              = 6
	TPM_LEFTALIGN      = 0
	TPM_RETURNCMD      = 0x100
	TPM_RIGHTBUTTON    = 0x2
)

type RECT struct{ Left, Top, Right, Bottom int32 }
type POINT struct{ X, Y int32 }
type PAINTSTRUCT struct {
	Hdc         uintptr
	Erase       int32
	RcPaint     RECT
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}
type MSG struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             POINT
	LPrivate       uint32
}
type WNDCLASSEXW struct {
	Size                          uint32
	Style                         uint32
	Proc                          uintptr
	ClsExtra                      int32
	WndExtra                      int32
	Instance, Icon, Cursor, Brush uintptr
	MenuName, ClassName           *uint16
	IconSmall                     uintptr
}
type MINMAXINFO struct{ Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize POINT }
type FILETIME struct{ Low, High uint32 }
type MEMORYSTATUSEX struct {
	Length                                                                                               uint32
	MemoryLoad                                                                                           uint32
	TotalPhys, AvailPhys, TotalPageFile, AvailPageFile, TotalVirtual, AvailVirtual, AvailExtendedVirtual uint64
}

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	gdi32                   = syscall.NewLazyDLL("gdi32.dll")
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	shell32                 = syscall.NewLazyDLL("shell32.dll")
	pRegisterClass          = user32.NewProc("RegisterClassExW")
	pCreateWindow           = user32.NewProc("CreateWindowExW")
	pDefWndProc             = user32.NewProc("DefWindowProcW")
	pDestroyWindow          = user32.NewProc("DestroyWindow")
	pShowWindow             = user32.NewProc("ShowWindow")
	pSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	pUpdateWindow           = user32.NewProc("UpdateWindow")
	pGetMessage             = user32.NewProc("GetMessageW")
	pTranslateMessage       = user32.NewProc("TranslateMessage")
	pDispatchMessage        = user32.NewProc("DispatchMessageW")
	pPostQuit               = user32.NewProc("PostQuitMessage")
	pPostMessage            = user32.NewProc("PostMessageW")
	pBeginPaint             = user32.NewProc("BeginPaint")
	pEndPaint               = user32.NewProc("EndPaint")
	pGetClientRect          = user32.NewProc("GetClientRect")
	pGetDC                  = user32.NewProc("GetDC")
	pReleaseDC              = user32.NewProc("ReleaseDC")
	pGetWindowRect          = user32.NewProc("GetWindowRect")
	pFillRect               = user32.NewProc("FillRect")
	pInvalidateRect         = user32.NewProc("InvalidateRect")
	pSetTimer               = user32.NewProc("SetTimer")
	pKillTimer              = user32.NewProc("KillTimer")
	pSetWindowPos           = user32.NewProc("SetWindowPos")
	pMoveWindow             = user32.NewProc("MoveWindow")
	pLoadCursor             = user32.NewProc("LoadCursorW")
	pSetWindowText          = user32.NewProc("SetWindowTextW")
	pGetWindowText          = user32.NewProc("GetWindowTextW")
	pGetWindowTextLength    = user32.NewProc("GetWindowTextLengthW")
	pSetFocus               = user32.NewProc("SetFocus")
	pGetKeyState            = user32.NewProc("GetKeyState")
	pSetCapture             = user32.NewProc("SetCapture")
	pReleaseCapture         = user32.NewProc("ReleaseCapture")
	pSetWindowRgn           = user32.NewProc("SetWindowRgn")
	pSetLayered             = user32.NewProc("SetLayeredWindowAttributes")
	pGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	pGetCursorPos           = user32.NewProc("GetCursorPos")
	pScreenToClient         = user32.NewProc("ScreenToClient")
	pMessageBox             = user32.NewProc("MessageBoxW")
	pSendMessage            = user32.NewProc("SendMessageW")
	pMessageBeep            = user32.NewProc("MessageBeep")
	pSetProcessDPIAware     = user32.NewProc("SetProcessDPIAware")
	pCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	pAppendMenu             = user32.NewProc("AppendMenuW")
	pTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	pDestroyMenu            = user32.NewProc("DestroyMenu")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pSaveDC                 = gdi32.NewProc("SaveDC")
	pRestoreDC              = gdi32.NewProc("RestoreDC")
	pIntersectClipRect      = gdi32.NewProc("IntersectClipRect")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pRectangle              = gdi32.NewProc("Rectangle")
	pEllipse                = gdi32.NewProc("Ellipse")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pLineTo                 = gdi32.NewProc("LineTo")
	pPolyline               = gdi32.NewProc("Polyline")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkColor             = gdi32.NewProc("SetBkColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pCreateFont             = gdi32.NewProc("CreateFontW")
	pTextOut                = gdi32.NewProc("TextOutW")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pStretchBlt             = gdi32.NewProc("StretchBlt")
	pSetStretchBltMode      = gdi32.NewProc("SetStretchBltMode")
	pStretchDIBits          = gdi32.NewProc("StretchDIBits")
	pCreateRoundRectRgn     = gdi32.NewProc("CreateRoundRectRgn")
	pCreateRectRgn          = gdi32.NewProc("CreateRectRgn")
	pDrawText               = user32.NewProc("DrawTextW")
	pGetModuleHandle        = kernel32.NewProc("GetModuleHandleW")
	pGlobalMemoryStatusEx   = kernel32.NewProc("GlobalMemoryStatusEx")
	pGetSystemTimes         = kernel32.NewProc("GetSystemTimes")
	pGetDiskFreeSpaceEx     = kernel32.NewProc("GetDiskFreeSpaceExW")
	pShellExecute           = shell32.NewProc("ShellExecuteW")
)

func str(s string) *uint16 { return syscall.StringToUTF16Ptr(s) }
func signed(i int) uintptr { return uintptr(int64(i)) }
func LOWORD(v uintptr) int { return int(int16(v & 0xffff)) }
func HIWORD(v uintptr) int { return int(int16((v >> 16) & 0xffff)) }
func getClient(hwnd uintptr) (int, int) {
	var r RECT
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}
func getRect(hwnd uintptr) RECT {
	var r RECT
	pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}
func invalidate(hwnd uintptr) {
	if hwnd != 0 {
		pInvalidateRect.Call(hwnd, 0, 0)
	}
}
func message(hwnd uintptr, title, msg string) {
	title, msg = uiText(title), uiText(msg)
	pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(str(msg))), uintptr(unsafe.Pointer(str(title))), 0)
}
func goToURL(raw string) {
	if len(raw) > 2048 {
		return
	}
	if len(raw) < 8 {
		return
	}
	if raw[:7] != "http://" && raw[:8] != "https://" {
		return
	}
	pShellExecute.Call(0, uintptr(unsafe.Pointer(str("open"))), uintptr(unsafe.Pointer(str(raw))), 0, 0, uintptr(SW_SHOW))
}
func winClass(class string, proc uintptr) error {
	inst, _, _ := pGetModuleHandle.Call(0)
	cursor, _, _ := pLoadCursor.Call(0, uintptr(IDC_ARROW))
	wc := WNDCLASSEXW{Size: uint32(unsafe.Sizeof(WNDCLASSEXW{})), Style: CS_HREDRAW | CS_VREDRAW | CS_DBLCLKS, Proc: proc, Instance: inst, Cursor: cursor, ClassName: str(class)}
	r, _, err := pRegisterClass.Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		return fmt.Errorf("RegisterClassExW %s: %v", class, err)
	}
	return nil
}
func makeWindow(class, title string, x, y, w, h int, ex, style, owner uintptr) uintptr {
	inst, _, _ := pGetModuleHandle.Call(0)
	r, _, _ := pCreateWindow.Call(ex, uintptr(unsafe.Pointer(str(class))), uintptr(unsafe.Pointer(str(title))), style, signed(x), signed(y), uintptr(w), uintptr(h), owner, 0, inst, 0)
	return r
}
func setRounded(hwnd uintptr, w, h int) {
	var rgn uintptr
	if w <= 10 || h <= 10 || (w <= 40 && h <= 40) {
		rgn, _, _ = pCreateRectRgn.Call(0, 0, uintptr(w), uintptr(h))
	} else {
		rgn, _, _ = pCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), 34, 34)
	}
	if rgn != 0 {
		pSetWindowRgn.Call(hwnd, rgn, 1)
	}
}
func dRGB(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }
func colorhex(s string) uintptr {
	var r, g, b uint8
	if len(s) == 7 {
		_, _ = fmt.Sscanf(s, "#%02X%02X%02X", &r, &g, &b)
	}
	if r == 0 && g == 0 && b == 0 {
		return dRGB(139, 92, 246)
	}
	return dRGB(r, g, b)
}
