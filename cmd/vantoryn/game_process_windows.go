//go:build windows

package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type gameProcessMemoryCounters struct {
	cb, pageFaultCount                                               uint32
	peakWorkingSet, workingSet, quotaPeakPagedPool, quotaPagedPool   uintptr
	quotaPeakNonPagedPool, quotaNonPagedPool, pagefile, peakPagefile uintptr
}

var gameGetProcessTimes = kernel32.NewProc("GetProcessTimes")
var gameGetProcessMemory = kernel32.NewProc("K32GetProcessMemoryInfo")
var gameActiveProcessorCount = kernel32.NewProc("GetActiveProcessorCount")

func readGameProcess(pid uint32, now time.Time) gameProcessReading {
	return readGameProcessDetails(pid, now, false, true).gameProcessReading
}

func readGameProcessDetails(pid uint32, now time.Time, image, memory bool) gameCPUProcess {
	if pid == 0 {
		return gameCPUProcess{}
	}
	const processQueryLimitedInformation = 0x1000
	handle, _, _ := openProcess.Call(processQueryLimitedInformation, 0, uintptr(pid))
	if handle == 0 {
		return gameCPUProcess{}
	}
	defer closeHandle.Call(handle)
	var created, exit, kernel, user FILETIME
	if now.IsZero() {
		now = time.Now()
	}
	if ok, _, _ := gameGetProcessTimes.Call(handle, uintptr(unsafe.Pointer(&created)), uintptr(unsafe.Pointer(&exit)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); ok == 0 || toUint64(created) == 0 {
		return gameCPUProcess{}
	}
	var exitCode uint32
	if ok, _, _ := getExitCodeProcess.Call(handle, uintptr(unsafe.Pointer(&exitCode))); ok == 0 || exitCode != 259 {
		return gameCPUProcess{}
	}
	out := gameCPUProcess{gameProcessReading: gameProcessReading{pid: pid, at: now, created: toUint64(created), ticks: toUint64(kernel) + toUint64(user)}}
	if image {
		var buf [1024]uint16
		n := uint32(len(buf))
		if ok, _, _ := queryFullProcessImageName.Call(handle, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); ok != 0 && n > 0 && n <= uint32(len(buf)) {
			out.image = syscall.UTF16ToString(buf[:n])
		}
	}
	if memory && gameGetProcessMemory.Find() == nil {
		mem := gameProcessMemoryCounters{cb: uint32(unsafe.Sizeof(gameProcessMemoryCounters{}))}
		if ok, _, _ := gameGetProcessMemory.Call(handle, uintptr(unsafe.Pointer(&mem)), uintptr(mem.cb)); ok != 0 {
			out.memoryValid, out.workingSet = true, uint64(mem.workingSet)
		}
	}
	return out
}

func sampleGameCPU(target gameCPUTarget) gameCPUObservation {
	out := gameCPUObservation{target: target}
	if target.hwnd != 0 && fpsWindowPID(target.hwnd) != target.windowPID {
		out.at = time.Now()
		return out
	}
	root := readGameProcessDetails(target.windowPID, time.Time{}, target.exe != "" || target.browser, true)
	if root.pid == 0 || (target.exe != "" && !strings.EqualFold(gameCPUImageName(root.image), target.exe)) {
		out.at = time.Now()
		return out
	}
	if target.browser {
		out.members = readBrowserCPUFamily(root)
	} else {
		out.members = map[uint32]gameProcessReading{root.pid: root.gameProcessReading}
	}
	// A compositor-selected target must still be in the verified browser
	// family; otherwise a stale capture PID must not label the new process.
	if _, ok := out.members[target.pid]; !ok {
		out.members = nil
	}
	out.at = time.Now()
	return out
}

func readBrowserCPUFamily(root gameCPUProcess) map[uint32]gameProcessReading {
	snap, err := syscall.CreateToolhelp32Snapshot(2, 0) // TH32CS_SNAPPROCESS
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(snap)
	row := syscall.ProcessEntry32{Size: uint32(unsafe.Sizeof(syscall.ProcessEntry32{}))}
	candidates := map[uint32]gameCPUProcess{root.pid: root}
	exe := gameCPUImageName(root.image)
	for e := syscall.Process32First(snap, &row); e == nil; e = syscall.Process32Next(snap, &row) {
		if row.ProcessID == 0 || row.ProcessID == root.pid || !strings.EqualFold(syscall.UTF16ToString(row.ExeFile[:]), exe) {
			continue
		}
		child := readGameProcessDetails(row.ProcessID, time.Time{}, true, false)
		if child.pid != 0 {
			child.parent = row.ParentProcessID
			candidates[child.pid] = child
		}
	}
	return gameCPUBrowserFamily(root.pid, candidates)
}

type gameCPUMeter struct {
	target            gameCPUTarget
	generation        uint64
	pendingGeneration uint64
	started           time.Time
	pending           chan gameCPUObservation
	last              gameCPUObservation
	reading           gameProcessReading
}

func gameLogicalCPUCount() int {
	if gameActiveProcessorCount.Find() == nil {
		if n, _, _ := gameActiveProcessorCount.Call(0xffff); n > 0 {
			return int(n)
		}
	}
	return runtime.NumCPU()
}

func (a *Application) tickGameProcessCPU(now time.Time) {
	meter := &a.gameTelemetry.process
	widget := a.handles["gaming"]
	var target gameCPUTarget
	if pid := a.gameTargetPID; widget != 0 && pid != 0 {
		if cfg, ok := a.store.Widget("gaming"); ok && !cfg.Compact && a.fpsTargetInCurrentScope() {
			hwnd, exe := a.gameTargetHWND, a.gameTargetExe
			target = gameCPUScope(pid, fpsWindowPID(hwnd), hwnd, exe, chromiumFPSExecutable(exe), renderProcessGameTitle(exe) != "")
		}
	}
	if meter.target != target {
		meter.generation++
		meter.target, meter.started = target, time.Time{}
		meter.last, meter.reading = gameCPUObservation{}, gameProcessReading{}
	}
	if meter.pending != nil {
		select {
		case observation := <-meter.pending:
			meter.pending = nil
			if meter.pendingGeneration == meter.generation && target == observation.target {
				meter.reading = observation.readingFrom(meter.last, gameLogicalCPUCount())
				meter.last = observation
				if target.pid != 0 && a.sizingWindow != widget {
					invalidate(widget)
				}
			}
		default:
			return
		}
	}
	if target.pid == 0 || now.Sub(meter.started) < gameCPUInterval {
		return
	}
	meter.started = now
	ch := make(chan gameCPUObservation, 1)
	meter.pending = ch
	meter.pendingGeneration = meter.generation
	go func() { ch <- sampleGameCPU(target) }()
}

func (a *Application) gameProcessLabels() (label, cpu, memory string) {
	label, cpu, memory = uiText("遊戲 CPU"), "—", "RAM —"
	browser := chromiumFPSExecutable(a.gameTargetExe)
	if browser {
		label = uiPick("瀏覽器 CPU", "浏览器 CPU", "Browser CPU", "ブラウザー CPU")
		memory = uiPick("主程序 RAM —", "主进程 RAM —", "Main process RAM —", "メインプロセス RAM —")
	}
	meter := &a.gameTelemetry.process
	p := meter.reading
	if p.pid == 0 || meter.target.pid != a.gameTargetPID || meter.target.hwnd != a.gameTargetHWND ||
		meter.target.exe != a.gameTargetExe || !a.fpsTargetInCurrentScope() || time.Since(meter.last.at) > gameCPUExpiry {
		return label, cpu, memory
	}
	if p.cpuValid {
		switch {
		case p.cpu > 0 && p.cpu < 0.1:
			cpu = "<0.1%"
		default:
			cpu = fmt.Sprintf("%.1f%%", p.cpu)
		}
	}
	if p.memoryValid {
		ram := fmt.Sprintf("RAM %.0f MiB", float64(p.workingSet)/1048576)
		if browser {
			ram = uiPick("主程序 ", "主进程 ", "Main process ", "メインプロセス ") + ram
		}
		memory = ram
	}
	return label, cpu, memory
}
