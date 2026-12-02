//go:build windows

package main

import (
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var (
	selectorCommon       = syscall.NewLazyDLL("comctl32.dll")
	pSetSelectorSubclass = selectorCommon.NewProc("SetWindowSubclass")
	pDefSelectorSubclass = selectorCommon.NewProc("DefSubclassProc")
	pInitSelectorClasses = selectorCommon.NewProc("InitCommonControlsEx")
	pValidateSelector    = user32.NewProc("ValidateRect")
	pSelectorParent      = user32.NewProc("GetParent")
	user32GetFocus       = user32.NewProc("GetFocus")
	pSelectorEnable      = user32.NewProc("EnableWindow")
	pExcludeClipRect     = gdi32.NewProc("ExcludeClipRect")
	selectorProcPtr      uintptr
)

var nameCleanupPtr uintptr

func init() {
	selectorProcPtr = syscall.NewCallback(selectorControlProc)
	nameCleanupPtr = syscall.NewCallback(accessibleNameProc)
}

func accessibleNameProc(h, msg, wp, lp, subID, data uintptr) uintptr {
	if msg == 0x82 {
		nameAccessibleWindow(h, "")
	} // WM_NCDESTROY
	result, _, _ := pDefSelectorSubclass.Call(h, msg, wp, lp)
	return result
}

const (
	bmSetCheck = 0x00f1
	// Standard Win32 trackbar messages.
	tbmSetPos   = WM_USER + 5
	tbmSetRange = WM_USER + 6
)

type selectorChild struct {
	hwnd uintptr
	spec selectorControl
}
type selectorWindows struct {
	controls map[uintptr]map[string]*selectorChild
	nextID   uintptr
	syncing  bool
}

func nameAccessibleWindow(hwnd uintptr, name string) {
	// IAccPropServices::SetHwndPropStr annotates the control without
	// changing the user's editable text (or the trackbar's numeric value).
	cls := webGUID{0xb5f8350b, 0x0548, 0x48b1, [8]byte{0xa6, 0xee, 0x88, 0xbd, 0x00, 0xb4, 0xa5, 0xe7}}
	iid := webGUID{0x6e26e776, 0x04f0, 0x495d, [8]byte{0x80, 0xe4, 0x33, 0x30, 0x35, 0x2e, 0x31, 0x69}}
	prop := webGUID{0x608d3df8, 0x8128, 0x4aa7, [8]byte{0xa4, 0x28, 0xf5, 0x5e, 0x49, 0x26, 0x72, 0x91}}
	var service uintptr
	hr, _, _ := audioCoCreate.Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&service)))
	if !webFailed(hr) && service != 0 {
		if name == "" {
			comWebCall(service, 9, hwnd, 0xfffffffc, 0, uintptr(unsafe.Pointer(&prop)), 1) // ClearHwndProps
		} else if !webFailed(comWebCall(service, 7, hwnd, 0xfffffffc, 0, uintptr(unsafe.Pointer(&prop)), uintptr(unsafe.Pointer(str(name))))) {
			pSetSelectorSubclass.Call(hwnd, nameCleanupPtr, 2, 0)
		}
		comWebCall(service, 2)
	}
}

func (a *Application) selectorSpecs(parent uintptr, id string) []selectorControl {
	w, h := getClient(parent)
	if id == "_picker" {
		if a.mimiOpen {
			return a.mimiControls(w, h)
		}
		if a.webAddOpen {
			return a.addWebsiteRect().formControls(a.webAddIcon)
		}
		g := a.pickerUI(w, h)
		return pickerControls(a.store.Snapshot(), g, a.pickerLeftScroll, a.pickerScroll, a.mimiPet.showing)
	}
	if _, collapsed := a.dockStatus(id); collapsed {
		return []selectorControl{{key: "expand", name: "展開控制中心", rect: pickerRect{0, 0, w, h}, focus: -1}}
	}
	cfg, _ := a.store.Widget("dock")
	layer := map[string]string{"top": "置頂", "bottom": "最下層", "follow": "跟隨前景"}[cfg.LayerMode]
	if layer == "" {
		layer = "一般"
	}
	if a.widgetDocumentHeight(id, w, h) > h && a.widgetDocumentHeight(id, max(80, w-widgetScrollbarGutter), h) > h {
		w = max(80, w-widgetScrollbarGutter)
	}
	header := []selectorControl{
		{key: "layer", name: "切換視窗層級，目前" + layer, rect: pickerRect{w - 119, 14, 30, 27}, focus: -1},
		{key: "compact", name: "切換精簡顯示", rect: pickerRect{w - 83, 14, 30, 27}, focus: -1},
		{key: "close", name: "關閉控制中心", rect: pickerRect{w - 47, 14, 30, 27}, focus: -1},
	}
	if compactVisualMode(cfg.Compact, h) {
		return append(header, selectorControl{key: "dock-0", name: dockActionLabels[0], rect: pickerRect{14, 66, w - 28, 30}})
	}
	for i, r := range makeDockGeometry(w).Actions {
		rect := pickerRect(r)
		rect.Y -= a.scrollOffsets[id]
		header = append(header, selectorControl{key: fmt.Sprintf("dock-%d", i), name: dockActionLabels[i], rect: clipSelectorRow(rect, widgetScrollStart(id), h), focus: i})
	}
	return header
}

func (a *Application) syncSelectorControls(parent uintptr, id string) {
	n := &a.selectorNative
	if n.syncing {
		return
	}
	n.syncing = true
	defer func() { n.syncing = false }()
	if n.controls == nil {
		n.controls = make(map[uintptr]map[string]*selectorChild)
		init := [2]uint32{8, 4} // ICC_BAR_CLASSES
		pInitSelectorClasses.Call(uintptr(unsafe.Pointer(&init)))
	}
	children := n.controls[parent]
	if children == nil {
		children = make(map[string]*selectorChild)
		n.controls[parent] = children
	}
	active := make(map[string]bool)
	for _, spec := range a.selectorSpecs(parent, id) {
		spec.name = uiText(spec.name)
		if spec.rect.W <= 0 || spec.rect.H <= 0 {
			continue
		}
		active[spec.key] = true
		child := children[spec.key]
		if child == nil {
			class, style := "BUTTON", uintptr(WS_CHILD|0x10000)
			switch spec.role {
			case selectorCheck:
				style |= 2 // BS_CHECKBOX; the application owns the check state.
			case selectorText:
				class = "STATIC"
				style = WS_CHILD | 0x80 // SS_NOPREFIX
			case selectorPercent:
				class = "EDIT"
				style |= 0x2000 | 1 // ES_NUMBER | ES_CENTER
			case selectorSlider:
				class = "msctls_trackbar32"
			}
			inst, _, _ := pGetModuleHandle.Call(0)
			r := spec.rect
			ex := uintptr(0x20)
			initialText := spec.name
			if spec.role == selectorPercent {
				ex = 0
				initialText = strconv.Itoa(spec.value)
			}
			n.nextID++
			h, _, _ := pCreateWindow.Call(ex, uintptr(unsafe.Pointer(str(class))), uintptr(unsafe.Pointer(str(initialText))), style, signed(r.X), signed(r.Y), signed(r.W), signed(r.H), parent, n.nextID, inst, 0)
			if h == 0 {
				continue
			}
			ok, _, _ := pSetSelectorSubclass.Call(h, selectorProcPtr, 1, 0)
			if ok == 0 {
				pDestroyWindow.Call(h)
				continue
			}
			if spec.role != selectorPercent && !clipSelectorProxyPaint(h) {
				// Keep the custom card usable if its invisible accessibility proxy fails.
				pDestroyWindow.Call(h)
				continue
			}
			child = &selectorChild{hwnd: h}
			children[spec.key] = child
			if spec.role == selectorPercent {
				pSendMessage.Call(h, 0xc5, 3, 0)
				nameAccessibleWindow(h, spec.name)
			}
			if spec.role == selectorSlider {
				pSendMessage.Call(h, tbmSetRange, 0, 100<<16)
				nameAccessibleWindow(h, spec.name)
			}
		}
		old := child.spec
		child.spec = spec
		h := child.hwnd
		if old.rect != spec.rect {
			r := spec.rect
			pSetWindowPos.Call(h, 0, signed(r.X), signed(r.Y), uintptr(r.W), uintptr(r.H), 0x005c) // SHOWWINDOW, NOACTIVATE, NOREDRAW, NOZORDER
		}
		if spec.role == selectorPercent {
			shown, _, _ := guideWindowVisible.Call(h)
			show := !a.guideBlocksPicker(parent)
			if (shown != 0) != show {
				pShowWindow.Call(h, uintptr(guideInt(show, 4 /* SW_SHOWNOACTIVATE */, SW_HIDE)))
			}
			if old.rect.H != spec.rect.H {
				pSendMessage.Call(h, WM_SETFONT, getFont(max(9, spec.rect.H-5), false), 1)
			}
			if old.value != spec.value && windowText(h) != strconv.Itoa(spec.value) {
				pSetWindowText.Call(h, uintptr(unsafe.Pointer(str(strconv.Itoa(spec.value)))))
			}
			if old.rect != spec.rect {
				invalidate(h)
			}
		}
		if old.key != "" && old.name != spec.name {
			if spec.role == selectorPercent || spec.role == selectorSlider {
				nameAccessibleWindow(h, spec.name)
			} else {
				pSetWindowText.Call(h, uintptr(unsafe.Pointer(str(spec.name))))
			}
		}
		if old.disabled != spec.disabled {
			pSelectorEnable.Call(h, flag(!spec.disabled))
		}
		if spec.role == selectorCheck && (old.key == "" || old.checked != spec.checked) {
			pSendMessage.Call(h, bmSetCheck, flag(spec.checked), 0)
		}
		if spec.role == selectorSlider && (old.key == "" || old.value != spec.value) {
			pSendMessage.Call(h, tbmSetPos, 0, uintptr(spec.value))
		}
	}
	for key, child := range children {
		if !active[key] {
			if id == "_picker" && a.pickerGridHidden && strings.HasPrefix(key, "widget-") && !a.mimiOpen && !a.webAddOpen {
				// Hide only native input overlays. Reuse the same handles when the list returns.
				pShowWindow.Call(child.hwnd, SW_HIDE)
				child.spec.rect = pickerRect{}
				continue
			}
			delete(children, key)
			pDestroyWindow.Call(child.hwnd)
		}
	}
}

// The picker and dock supply their own pixels. Clip direct native button
// redraws as well as WM_PAINT without losing the HWND, role or checked state.
// A real editor is not a proxy and must retain its native rendering.
func clipSelectorProxyPaint(hwnd uintptr) bool {
	rgn, _, _ := pCreateRectRgn.Call(0, 0, 0, 0)
	if rgn == 0 {
		return false
	}
	if ok, _, _ := pSetWindowRgn.Call(hwnd, rgn, 0); ok == 0 {
		pDeleteObject.Call(rgn)
		return false
	}
	return true // Windows now owns the region.
}

func flag(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

func (a *Application) selectorByHandle(parent, h uintptr) *selectorChild {
	for _, child := range a.selectorNative.controls[parent] {
		if child.hwnd == h {
			return child
		}
	}
	return nil
}

func (a *Application) activateSelectorControl(parent, child uintptr) bool {
	if a.guideBlocksPicker(parent) {
		return true
	}
	if child == 0 || a.selectorNative.syncing || len(a.selectorNative.controls[parent]) == 0 {
		return false
	}
	c := a.selectorByHandle(parent, child)
	if c == nil || (c.spec.role == selectorText || c.spec.role == selectorPercent) {
		return false
	}
	// Recompute on delivery: a delayed invocation must not operate on a different
	// card after a reflow, form transition or website deletion.
	id := a.windows[parent]
	for _, spec := range a.selectorSpecs(parent, id) {
		spec.name = uiText(spec.name)
		if spec.key != c.spec.key || spec.disabled || spec.rect.H <= 0 {
			continue
		}
		r := spec.rect
		if id == "_picker" {
			a.clickPicker(parent, r.X+r.W/2, r.Y+r.H/2, false)
		} else {
			a.clickWidget(parent, id, r.X+r.W/2, r.Y+r.H/2, false)
		}
		if a.windows[parent] == id && !a.exiting {
			a.syncSelectorControls(parent, id)
		}
		break
	}
	return true
}

func selectorControlProc(hwnd, msg, wp, lp, subID, data uintptr) uintptr {
	// Windows supplies the patterns, state and focus for these native controls.
	// The existing GDI canvas paints the same rectangles and retains its drag,
	// double-click and context-menu behavior.
	parent, _, _ := pSelectorParent.Call(hwnd)
	var c *selectorChild
	if app != nil {
		c = app.selectorByHandle(parent, hwnd)
	}
	if c == nil || c.spec.role != selectorPercent {
		switch msg {
		case WM_NCHITTEST:
			return signed(-1) // HTTRANSPARENT
		case WM_ERASEBKGND:
			return 1
		case WM_PAINT:
			pValidateSelector.Call(hwnd, 0)
			return 0
		case 0x317, 0x318:
			return 0 // WM_PRINT / WM_PRINTCLIENT
		}
	}
	if c != nil && !app.selectorNative.syncing {
		id := app.windows[parent]
		switch msg {
		case WM_SETFOCUS:
			if id == "_picker" && !app.webAddOpen {
				app.pickerKeyboardIndex = c.spec.focus
				app.pickerKeyboardActive = true
			}
			if id == "dock" {
				app.dockKeyboardIndex = c.spec.focus
				app.dockKeyboardActive = c.spec.focus >= 0
			}
			invalidate(parent)
		case WM_KEYDOWN:
			if c.spec.role == selectorPercent && wp == vkEnter {
				app.normalizePercent(c)
				pSetFocus.Call(parent)
				return 0
			}
			if !app.webAddOpen && (wp == vkTab || wp == VK_ESCAPE || wp == vkEnter || wp == vkSpace || (id == "_picker" && c.spec.role == selectorSlider)) {
				if id == "_picker" && app.pickerKey(parent, wp) {
					return 0
				}
				if id == "dock" && wp != vkTab && (wp == vkEnter || wp == vkSpace) {
					app.activateSelectorControl(parent, hwnd)
					return 0
				}
				if id == "dock" && app.dockKey(parent, wp) {
					return 0
				}
			}
		case tbmSetPos:
			if c.spec.role == selectorSlider {
				v := clamp(int(lp), 0, 100)
				if c.spec.value != v {
					app.update(func(cfg *state.Config) { cfg.GlobalOpacity = (v*255 + 50) / 100 })
					c.spec.value = v
				}
			}
		}
	}
	result, _, _ := pDefSelectorSubclass.Call(hwnd, msg, wp, lp)
	return result
}

func (a *Application) normalizePercent(c *selectorChild) {
	// Invalid or empty drafts revert on leaving the field.
	text := strconv.Itoa(c.spec.value)
	if windowText(c.hwnd) != text {
		pSetWindowText.Call(c.hwnd, uintptr(unsafe.Pointer(str(text))))
	}
}
func (a *Application) percentChanged(child uintptr, notification int) bool {
	c := a.selectorNative.controls[a.hwnd]["percent-0"]
	if c == nil || c.hwnd != child || a.selectorNative.syncing {
		return false
	}
	switch notification {
	case 0x300: // EN_CHANGE
		n, err := strconv.Atoi(windowText(child))
		if err == nil && n >= 0 && n <= 100 && n != c.spec.value {
			c.spec.value = n
			a.update(func(cfg *state.Config) { cfg.GlobalOpacity = (n*255 + 50) / 100 })
		}
	case 0x200:
		a.normalizePercent(c) // EN_KILLFOCUS
	}
	return true
}
func (a *Application) focusSelectorIndex(hwnd uintptr, index int) {
	a.syncSelectorControls(hwnd, a.windows[hwnd])
	for _, child := range a.selectorNative.controls[hwnd] {
		if child.spec.focus == index && !child.spec.disabled {
			pSetFocus.Call(child.hwnd)
			break
		}
	}
}

func (a *Application) selectorFormKey(focused, key uintptr) bool {
	if !a.webAddOpen {
		return false
	}
	order := []uintptr{a.webAddNameEdit, a.webAddURLEdit}
	for _, s := range a.addWebsiteRect().formControls(a.webAddIcon) {
		if c := a.selectorNative.controls[a.hwnd][s.key]; c != nil {
			order = append(order, c.hwnd)
		}
	}
	for i, h := range order {
		if h != focused {
			continue
		}
		if key == vkTab {
			shift, _, _ := pGetKeyState.Call(vkShift)
			d := 1
			if int16(shift) < 0 {
				d = -1
			}
			pSetFocus.Call(order[(i+d+len(order))%len(order)])
			return true
		}
		if key == VK_ESCAPE && !todoIMEComposing(focused) {
			a.closeAddWebsiteUI()
			return true
		}
		if (key == vkEnter || key == vkSpace) && i >= 2 {
			return a.activateSelectorControl(a.hwnd, h)
		}
	}
	return false
}
