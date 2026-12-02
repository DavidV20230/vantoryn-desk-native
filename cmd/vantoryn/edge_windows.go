//go:build windows

package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"time"
	"unsafe"
)

type edgeState struct {
	side                               string
	expanded, busy                     bool
	normalX, normalY, normalW, normalH int
	outsideSince                       time.Time
}

const (
	WM_EXITSIZEMOVE          = 0x0232
	WM_MOUSELEAVE            = 0x02A3
	TME_LEAVE                = 0x00000002
	MONITOR_DEFAULTTONEAREST = 2
	edgeTabW                 = 38
	edgeTabH                 = 38
)

type monitorInfo struct {
	Size          uint32
	Monitor, Work RECT
	Flags         uint32
}
type trackMouseEvent struct {
	Size      uint32
	Flags     uint32
	Hwnd      uintptr
	HoverTime uint32
}

var pMonitorFromWindow = user32.NewProc("MonitorFromWindow")
var pGetMonitorInfo = user32.NewProc("GetMonitorInfoW")
var workbenchMonitorFromPoint = user32.NewProc("MonitorFromPoint")
var workbenchMonitorFromRect = user32.NewProc("MonitorFromRect")

func workAreaOnMonitor(monitor, fallbackWindow uintptr) RECT {
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if monitor != 0 {
		if ok, _, _ := pGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
			return info.Work
		}
	}
	return workArea(fallbackWindow)
}

func workbenchTitleTop(hwnd uintptr, pt POINT) int32 {
	// POINT is passed by value (two 32-bit coordinates) on Windows x64.
	arg := uintptr(uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32)
	monitor, _, _ := workbenchMonitorFromPoint.Call(arg, MONITOR_DEFAULTTONEAREST)
	return workAreaOnMonitor(monitor, hwnd).Top
}

var pTrackMouse = user32.NewProc("TrackMouseEvent")

func workArea(hwnd uintptr) RECT {
	monitor, _, _ := pMonitorFromWindow.Call(hwnd, MONITOR_DEFAULTTONEAREST)
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if monitor != 0 {
		ok, _, _ := pGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
		if ok != 0 {
			return info.Work
		}
	}
	sx, _, _ := pGetSystemMetrics.Call(SM_XVIRTUALSCREEN)
	sy, _, _ := pGetSystemMetrics.Call(SM_YVIRTUALSCREEN)
	sw, _, _ := pGetSystemMetrics.Call(SM_CXVIRTUALSCREEN)
	sh, _, _ := pGetSystemMetrics.Call(SM_CYVIRTUALSCREEN)
	return RECT{int32(int(sx)), int32(int(sy)), int32(int(sx) + int(sw)), int32(int(sy) + int(sh))}
}
func (a *Application) setGamingStrip(compact bool, side string) {
	const id = "gaming"
	hwnd := a.handles[id]
	if hwnd == 0 {
		return
	}
	cfg, _ := a.store.Widget(id)
	delete(a.edge, id)
	a.scrollOffsets[id] = 0
	r, wa := getRect(hwnd), workArea(hwnd)
	x, y := int(r.Left), int(r.Top)
	width, height := int(r.Right-r.Left), int(r.Bottom-r.Top)
	if compact {
		if !cfg.Compact {
			cfg.NormalWidth, cfg.NormalHeight = width, height
			width = 350
		}
		height = state.GamingStripHeight
		a.gameReportOpen = false
		a.gameOptionsOpen = false
	} else {
		width, height = cfg.NormalWidth, cfg.NormalHeight
		if width < 360 || height < 420 {
			width, height = max(width, 400), max(height, 440)
		}
	}
	area := dockBounds{int(wa.Left), int(wa.Top), int(wa.Right), int(wa.Bottom)}
	x, y = dockExpandedPosition(side, area, x, y, width, height)
	cfg.X, cfg.Y, cfg.Width, cfg.Height = x, y, width, height
	cfg.Compact, cfg.EdgeDock = compact, ""
	// Audio names already have a cache, warmed on widget creation and refreshed
	// by the ordinary detail tick. Never wait for device COM calls before sizing.
	a.store.Mutate(func(c *state.Config) { c.Widgets[id] = cfg })
	a.dirty = true
	queuePanelBounds(hwnd, x, y, width, height)
	showWidgetWithoutGameActivation(hwnd, id, SW_SHOW)
	invalidate(hwnd)
}

func (a *Application) dockWidget(id, side string) {
	hwnd := a.handles[id]
	if hwnd == 0 {
		return
	}
	if id == "gaming" {
		a.setGamingStrip(true, side)
		return
	}
	wr := getRect(hwnd)
	x, y, w, h := int(wr.Left), int(wr.Top), int(wr.Right-wr.Left), int(wr.Bottom-wr.Top)
	if ed := a.edge[id]; ed != nil {
		if ed.expanded {
			x = ed.normalX
			y = ed.normalY
			w = ed.normalW
			h = ed.normalH
		} else {
			return
		}
	}
	if w <= edgeTabW || h <= edgeTabH {
		return
	}
	ed := &edgeState{side: side, normalX: x, normalY: y, normalW: w, normalH: h}
	a.edge[id] = ed
	// Like title position, persist the completed icon layout on the normal
	// debounced store tick, rather than holding the mouse action behind disk I/O.
	a.store.Mutate(func(c *state.Config) {
		v := c.Widgets[id]
		v.EdgeDock = side
		v.EdgeX = x
		v.EdgeY = y
		v.X = x
		v.Y = y
		v.Width = w
		v.Height = h
		c.Widgets[id] = v
	})
	a.dirty = true
	a.collapseDock(id)
}
func (a *Application) retractIdleDock(now time.Time) {
	ed := a.edge["dock"]
	if ed == nil || !ed.expanded || ed.busy {
		return
	}
	hwnd := a.handles["dock"]
	cfg, _ := a.store.Widget("dock")
	var pt POINT
	ok, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	r := getRect(hwnd)
	if ok == 0 || a.sizingWindow == hwnd || cfg.Locked || a.dockKeyboardActive ||
		(pt.X >= r.Left && pt.X < r.Right && pt.Y >= r.Top && pt.Y < r.Bottom) {
		ed.outsideSince = time.Time{}
		return
	}
	if ed.outsideSince.IsZero() {
		ed.outsideSince = now
	} else if now.Sub(ed.outsideSince) >= 1500*time.Millisecond {
		a.collapseDock("dock")
	}
}

func (a *Application) dockIconSlot(id, side string, area dockBounds, x, y int) (int, int) {
	occupied := make([]dockBounds, 0, len(a.edge))
	for other, ed := range a.edge {
		if other == id || ed.expanded || a.handles[other] == 0 {
			continue
		}
		r := getRect(a.handles[other])
		occupied = append(occupied, dockBounds{int(r.Left), int(r.Top), int(r.Right), int(r.Bottom)})
	}
	return dockTabOpenSlot(side, area, x, y, edgeTabW, edgeTabH, occupied)
}

func (a *Application) collapseDock(id string) {
	hwnd := a.handles[id]
	ed := a.edge[id]
	if hwnd == 0 || ed == nil || ed.busy {
		return
	}
	r := workArea(hwnd)
	area := dockBounds{int(r.Left), int(r.Top), int(r.Right), int(r.Bottom)}
	ed.busy = true
	a.setEditorVisibility(id, false)
	ed.expanded = false
	x, y := a.dockIconSlot(id, ed.side, area, ed.normalX, ed.normalY)
	queuePanelBounds(hwnd, x, y, edgeTabW, edgeTabH)
	ed.busy = false
	invalidate(hwnd)
}
func (a *Application) expandDock(id string) {
	hwnd := a.handles[id]
	ed := a.edge[id]
	if hwnd == 0 || ed == nil || ed.expanded || ed.busy {
		return
	}
	r := workArea(hwnd)
	area := dockBounds{int(r.Left), int(r.Top), int(r.Right), int(r.Bottom)}
	ed.busy = true
	ed.expanded = true
	ed.outsideSince = time.Time{}
	x, y := dockExpandedPosition(ed.side, area, ed.normalX, ed.normalY, ed.normalW, ed.normalH)
	queuePanelBounds(hwnd, x, y, ed.normalW, ed.normalH)
	ed.busy = false
	invalidate(hwnd)
}
func (a *Application) undockWidget(id string) {
	hwnd := a.handles[id]
	ed := a.edge[id]
	if hwnd == 0 || ed == nil {
		return
	}
	delete(a.edge, id)
	a.store.Mutate(func(c *state.Config) {
		v := c.Widgets[id]
		v.EdgeDock = ""
		v.X = ed.normalX
		v.Y = ed.normalY
		c.Widgets[id] = v
	})
	a.dirty = true
	queuePanelBounds(hwnd, ed.normalX, ed.normalY, ed.normalW, ed.normalH)
	invalidate(hwnd)
}
func (a *Application) dockOnTitleDrop(id string, hwnd uintptr, start RECT) {
	a.dockOnTitleDropWithIntent(id, hwnd, start, false)
}

func (a *Application) dockOnTitleDropWithIntent(id string, hwnd uintptr, start RECT, requestedUp bool) {
	cfg, _ := a.store.Widget(id)
	w, h := getClient(hwnd)
	end, wa := getRect(hwnd), workArea(hwnd)
	area := dockBounds{int(wa.Left), int(wa.Top), int(wa.Right), int(wa.Bottom)}
	placement := dockBounds{int(end.Left), int(end.Top), int(end.Right), int(end.Bottom)}
	side, align := widgetTitleDrop(id, cfg.Compact, cfg.AutoEdgeCollapse, area, int(start.Left), int(start.Top), placement, w, h)
	if side == "" && id == "workbench" && cfg.AutoEdgeCollapse && requestedUp && end.Top == wa.Top {
		// A Workbench already flush with the screen cannot physically move
		// up, but an upward title drag is still an intentional top drop.
		side = "top"
	}
	if side == "" {
		return
	}
	if align {
		if end.Top != wa.Top {
			// Move only; do not resize, activate, or change the saved layer.
			pSetWindowPos.Call(hwnd, 0, signed(int(end.Left)), signed(int(wa.Top)), 0, 0, SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE)
		}
		return
	}
	if id == "gaming" {
		a.collapseGamingToIconAt(side)
	} else {
		a.dockWidget(id, side)
	}
}

func (a *Application) checkDockOnDrag(id string) {
	hwnd := a.handles[id]
	if hwnd == 0 {
		return
	}
	c := a.store.Snapshot().Widgets[id]
	wr := getRect(hwnd)
	r := workArea(hwnd)
	area := dockBounds{int(r.Left), int(r.Top), int(r.Right), int(r.Bottom)}
	x, y, w, h := int(wr.Left), int(wr.Top), int(wr.Right-wr.Left), int(wr.Bottom-wr.Top)
	ed := a.edge[id]
	if ed != nil {
		side := nearestDockSide(area, x, y, w, h, 20)
		// The OS has already moved this HWND to the user's drop point. Never
		// restore the old pre-drag rectangle when undocking or re-docking.
		if side == "" {
			delete(a.edge, id)
			a.store.Mutate(func(c *state.Config) {
				v := c.Widgets[id]
				v.EdgeDock = ""
				v.X, v.Y, v.Width, v.Height = x, y, w, h
				c.Widgets[id] = v
			})
			a.dirty = true
			a.layoutEditor(id, hwnd)
			invalidate(hwnd)
			return
		}
		ed.side = side
		ed.normalX, ed.normalY, ed.normalW, ed.normalH = x, y, w, h
		a.store.Mutate(func(c *state.Config) {
			v := c.Widgets[id]
			v.EdgeDock, v.EdgeX, v.EdgeY = side, x, y
			v.X, v.Y, v.Width, v.Height = x, y, w, h
			c.Widgets[id] = v
		})
		a.dirty = true
		a.collapseDock(id)
		return
	}
	if !c.AutoEdgeCollapse {
		return
	}
	if side := nearestDockSide(area, x, y, w, h, 12); side != "" {
		a.dockWidget(id, side)
	}
}
func (a *Application) dockStatus(id string) (string, bool) {
	ed := a.edge[id]
	if ed == nil {
		return "", false
	}
	return ed.side, !ed.expanded
}

func (a *Application) collapseGamingToIcon() { a.collapseGamingToIconAt("") }

func (a *Application) collapseGamingToIconAt(side string) {
	const id = "gaming"
	hwnd := a.handles[id]
	if hwnd == 0 || a.edge[id] != nil {
		return
	}
	r, wa := getRect(hwnd), workArea(hwnd)
	x, y := int(r.Left), int(r.Top)
	width, height := int(r.Right-r.Left), int(r.Bottom-r.Top)
	area := dockBounds{int(wa.Left), int(wa.Top), int(wa.Right), int(wa.Bottom)}
	if side == "" {
		side = nearestEdgeForCompact(area, x, y, width, height)
	}
	a.edge[id] = &edgeState{side: side, normalX: x, normalY: y, normalW: width, normalH: height, expanded: true}
	a.collapseDock(id)
}
