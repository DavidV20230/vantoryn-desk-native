//go:build windows

package main

import (
	"net"
	"time"
	"unsafe"
)

type systemMetrics struct {
	CPU                                          float64
	MemoryTotalGB, MemoryUsedGB, DiskUsedPercent float64
	DiskTotalGB, DiskFreeGB                      float64
	NetworkMs                                    int64
	NetworkAt                                    time.Time
	GPUUsedGB, GPUUtil                           float64
	GPUMemoryAvailable, GPUUtilAvailable         bool
	Controller                                   controllerInfo
}

var oldIdle, oldKernel, oldUser uint64
var lastNetCheck time.Time

func toUint64(f FILETIME) uint64 { return uint64(f.High)<<32 | uint64(f.Low) }
func (a *Application) readTelemetry() {
	var idle, kernel, user FILETIME
	if result, _, _ := pGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); result != 0 {
		i, k, u := toUint64(idle), toUint64(kernel), toUint64(user)
		if oldKernel > 0 && k >= oldKernel && u >= oldUser && i >= oldIdle {
			total := (k - oldKernel) + (u - oldUser)
			if total > 0 {
				use := float64(total-(i-oldIdle)) / float64(total) * 100
				if use < 0 {
					use = 0
				}
				if use > 100 {
					use = 100
				}
				a.sysMu.Lock()
				a.sys.CPU = use
				a.sysMu.Unlock()
			}
		}
		oldIdle, oldKernel, oldUser = i, k, u
	}
	mem := MEMORYSTATUSEX{Length: uint32(unsafe.Sizeof(MEMORYSTATUSEX{}))}
	if result, _, _ := pGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&mem))); result != 0 && mem.TotalPhys > 0 {
		a.sysMu.Lock()
		a.sys.MemoryTotalGB = float64(mem.TotalPhys) / (1024 * 1024 * 1024)
		a.sys.MemoryUsedGB = float64(mem.TotalPhys-mem.AvailPhys) / (1024 * 1024 * 1024)
		a.sysMu.Unlock()
	}
	var avail, total, free uint64
	drive := a.store.Snapshot().SystemDrive
	if drive == "" {
		drive = "C:"
	}
	if result, _, _ := pGetDiskFreeSpaceEx.Call(uintptr(unsafe.Pointer(str(drive+"\\"))), uintptr(unsafe.Pointer(&avail)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&free))); result != 0 && total > 0 {
		a.sysMu.Lock()
		a.sys.DiskUsedPercent = float64(total-free) / float64(total) * 100
		a.sys.DiskTotalGB = float64(total) / (1024 * 1024 * 1024)
		a.sys.DiskFreeGB = float64(free) / (1024 * 1024 * 1024)
		a.sysMu.Unlock()
	} else {
		a.sysMu.Lock()
		a.sys.DiskUsedPercent, a.sys.DiskTotalGB, a.sys.DiskFreeGB = 0, 0, 0
		a.sysMu.Unlock()
	}
	a.sysMu.Lock()
	gpuPDH.sample(&a.sys)
	a.sysMu.Unlock()
	if time.Since(lastNetCheck) > 20*time.Second {
		lastNetCheck = time.Now()
		go func() {
			t := time.Now()
			conn, e := net.DialTimeout("tcp", "1.1.1.1:443", 2600*time.Millisecond)
			ms := int64(0)
			if e == nil {
				ms = time.Since(t).Milliseconds()
				conn.Close()
			}
			a.sysMu.Lock()
			a.sys.NetworkMs = ms
			a.sys.NetworkAt = time.Now()
			a.sysMu.Unlock()
			pPostMessage.Call(a.hwnd, WM_USER+27, 0, 0)
		}()
	}
}

func (a *Application) refreshController() {
	if a.handles["controller"] == 0 {
		return
	}
	if !a.sys.Controller.Connected && time.Since(a.controllerLastProbe) < 250*time.Millisecond {
		return
	}
	a.controllerLastProbe = time.Now()
	current := readController(a.store.ControllerAxes())
	if !current.Connected || current.Name != a.sys.Controller.Name || current.Index != a.sys.Controller.Index || current.RightAxisSource != a.sys.Controller.RightAxisSource {
		a.controllerCheck = controllerCheck{}
	}
	a.controllerCheck.observe([4]int16{current.LX, current.LY, current.RX, current.RY}, current.RawButtons)
	a.sysMu.Lock()
	changed := a.sys.Controller != current
	if changed {
		a.sys.Controller = current
	}
	a.sysMu.Unlock()
	sticks := [4]float64{float64(current.LX), float64(current.LY), float64(current.RX), float64(current.RY)}
	animating := false
	for i, target := range sticks {
		before := a.controllerStickDisplay[i]
		if !current.Connected {
			target = 0
		}
		a.controllerStickDisplay[i] = before + (target-before)*0.78
		if delta := a.controllerStickDisplay[i] - target; delta > 40 || delta < -40 {
			animating = true
		}
	}
	if changed {
		a.controllerLastChange = time.Now()
	}
	if changed || animating {
		invalidate(a.handles["controller"])
	}
}
