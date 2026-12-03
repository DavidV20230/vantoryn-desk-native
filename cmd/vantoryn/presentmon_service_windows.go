//go:build windows && amd64

package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// PresentMon SDK v2.6: api 3.4, 64-bit. These are the public C ABI and
// metric IDs for swap-chain address (1), present QPC (77), and PID (92).
const pmServiceSource = "PresentMon Service"
const pmServiceBatch = 1024

type pmServiceElement struct {
	Metric, Stat, Device, Index uint32
	Offset, Size                uint64
}
type pmServiceFrame struct{ chain, qpc uint64 }
type pmServiceResult struct {
	data                            fpsSnapshot
	epoch, frameQPC                 uint64
	benchNow, benchFreq, benchChain uint64
	benchQPC                        []uint64
}
type pmServiceWorker struct {
	generation        uint64
	pid               uint32
	hwnd              uintptr
	cancel            context.CancelFunc
	events            chan pmServiceResult
	done              chan struct{}
	result            error // written before done is closed; consume only after done
	resume            chan uint64
	epoch             uint64
	pendingFrame      uint64
	pendingAt         time.Time
	benchmarkSampling atomic.Bool
}

var pmSCM = gameSystemDLL("advapi32.dll").NewProc("OpenSCManagerW")
var pmServiceOpen = gameSystemDLL("advapi32.dll").NewProc("OpenServiceW")
var pmServiceClose = gameSystemDLL("advapi32.dll").NewProc("CloseServiceHandle")
var pmServiceStatus = gameSystemDLL("advapi32.dll").NewProc("QueryServiceStatus")
var pmProgramFiles = gameSystemDLL("shell32.dll").NewProc("SHGetFolderPathW")
var pmLoadDll = kernel32.NewProc("LoadLibraryExW")
var pmQPC = kernel32.NewProc("QueryPerformanceCounter")
var pmQPF = kernel32.NewProc("QueryPerformanceFrequency")

func pmRunServiceExists() bool {
	h, _, _ := pmSCM.Call(0, 0, 1)
	if h == 0 {
		return false
	}
	defer pmServiceClose.Call(h)
	s, _, _ := pmServiceOpen.Call(h, uintptr(unsafe.Pointer(str("PresentMonSharedService"))), 4)
	if s == 0 {
		return false
	}
	defer pmServiceClose.Call(s)
	var status [7]uint32
	ok, _, _ := pmServiceStatus.Call(s, uintptr(unsafe.Pointer(&status[0])))
	return ok != 0 && status[1] == 4
}

func pmServiceDLL() *syscall.DLL {
	if !pmRunServiceExists() {
		return nil
	}
	var path [260]uint16
	result, _, _ := pmProgramFiles.Call(0, 0x26, 0, 0, uintptr(unsafe.Pointer(&path[0])))
	if result != 0 {
		return nil
	}
	root := syscall.UTF16ToString(path[:])
	if !filepath.IsAbs(root) || strings.HasPrefix(root, "\\\\") {
		return nil
	}
	for _, dir := range []string{"PresentMonSharedService", "PresentMon"} {
		name := filepath.Join(root, "Intel", dir, "PresentMonAPI2.dll")
		resolved, e := filepath.EvalSymlinks(name)
		if e != nil || !strings.EqualFold(resolved, name) {
			continue
		}
		f, e := os.Stat(resolved)
		if e != nil || !f.Mode().IsRegular() {
			continue
		}
		// Only the protected vendor install. No PATH, current-directory or
		// user download DLL lookup, no redistribution, no service control.
		h, _, _ := pmLoadDll.Call(uintptr(unsafe.Pointer(str(resolved))), 0, 0x900)
		if h != 0 {
			return &syscall.DLL{Name: resolved, Handle: syscall.Handle(h)}
		}
	}
	return nil
}

type pmServiceCalls struct {
	version, open, close, start, stop, reg, free, consume *syscall.Proc
}

func resolvePMServiceAPI(d *syscall.DLL) (a pmServiceCalls, ok bool) {
	for name, dest := range map[string]**syscall.Proc{
		"pmGetApiVersion": &a.version, "pmOpenSession": &a.open, "pmCloseSession": &a.close,
		"pmStartTrackingProcess": &a.start, "pmStopTrackingProcess": &a.stop,
		"pmRegisterFrameQuery": &a.reg, "pmFreeFrameQuery": &a.free, "pmConsumeFrames": &a.consume,
	} {
		v, e := d.FindProc(name)
		if e != nil {
			return a, false
		}
		*dest = v
	}
	return a, true
}
func serviceFPSFrames(buf []byte, stride, count int, elm []pmServiceElement, pid uint32) []pmServiceFrame {
	if len(elm) != 3 || stride < 20 || stride > 256 || count < 0 || count > len(buf)/stride {
		return nil
	}
	if elm[0].Size != 8 || elm[1].Size != 8 || elm[2].Size != 4 {
		return nil
	}
	for _, v := range elm {
		if v.Offset > uint64(stride)-v.Size {
			return nil
		}
	}
	f := make([]pmServiceFrame, 0, count)
	for i := 0; i < count; i++ {
		b := buf[i*stride : (i+1)*stride]
		if binary.LittleEndian.Uint32(b[elm[2].Offset:]) != pid {
			continue
		}
		x := pmServiceFrame{binary.LittleEndian.Uint64(b[elm[0].Offset:]), binary.LittleEndian.Uint64(b[elm[1].Offset:])}
		if x.chain != 0 && x.qpc != 0 {
			f = append(f, x)
		}
	}
	return f
}

type serviceFPSFilter struct {
	chain, challenger uint64
	challengeTicks    int
	lastFrameQPC      uint64
}

func serviceFrameTimes(qpc []uint64, freq uint64) (float64, float64) {
	if len(qpc) < 2 || freq == 0 {
		return 0, 0
	}
	var buffer [8192]float64
	ms := buffer[:0]
	for i := 1; i < len(qpc); i++ {
		if qpc[i] > qpc[i-1] {
			ms = append(ms, 1000*float64(qpc[i]-qpc[i-1])/float64(freq))
		}
	}
	if len(ms) < 20 {
		return 0, 0
	}
	sort.Float64s(ms)
	n := (len(ms) + 99) / 100
	var slow float64
	for _, t := range ms[len(ms)-n:] {
		slow += t
	}
	p95 := ms[(95*len(ms)+99)/100-1]
	if len(ms) < 100 {
		return 0, p95
	}
	return 1000 * float64(n) / slow, p95
}

// For the report only: real recent frame durations from the selected stream.
func serviceRecentFrameTimes(frames []pmServiceFrame, chain, now, freq uint64) (float64, float64) {
	if chain == 0 || freq == 0 {
		return 0, 0
	}
	var buf [8192]uint64
	q := buf[:0]
	for _, f := range frames {
		if f.chain == chain && f.qpc <= now && now-f.qpc <= 4*freq {
			q = append(q, f.qpc)
		}
	}
	sort.Slice(q, func(i, j int) bool { return q[i] < q[j] })
	return serviceFrameTimes(q, freq)
}

func serviceFPSStats(f []pmServiceFrame, now, freq uint64, wall time.Time) fpsSnapshot {
	var steady serviceFPSFilter
	return steady.measure(f, now, freq, wall)
}

// Select one stable stream for the target PID. Transient menu/auxiliary
// swapchains must not cause a jump between unrelated frame cadences.
func (filt *serviceFPSFilter) measure(f []pmServiceFrame, now, freq uint64, wall time.Time) fpsSnapshot {
	if freq == 0 {
		return fpsSnapshot{}
	}
	chains := map[uint64][]uint64{}
	for _, v := range f {
		if v.chain != 0 && v.qpc <= now && now-v.qpc <= freq+freq/4 {
			chains[v.chain] = append(chains[v.chain], v.qpc)
		}
	}
	samples := map[uint64]fpsSnapshot{}
	ends := map[uint64]uint64{}
	var best uint64
	for key, s := range chains {
		sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
		j := 0
		for _, v := range s {
			if j == 0 || s[j-1] != v {
				s[j] = v
				j++
			}
		}
		s = s[:j]
		if j < 3 || now-s[j-1] > freq/2 || s[j-1]-s[0] < freq/5 {
			continue
		}
		fps := gamingRecentPresentFPS(s, freq)
		if math.IsNaN(fps) || fps <= 0 || fps > 2500 {
			continue
		}
		ends[key] = s[j-1]
		age := time.Duration(float64(now-ends[key]) * float64(time.Second) / float64(freq))
		snap := fpsSnapshot{FPS: fps, Frames: j, Updated: wall.Add(-age), Active: true, Source: pmServiceSource}
		samples[key] = snap
		if best == 0 || j > samples[best].Frames || (j == samples[best].Frames && key < best) {
			best = key
		}
	}
	if best == 0 {
		filt.lastFrameQPC = 0
		return fpsSnapshot{}
	}
	previous := filt.chain
	keep := samples[previous]
	if !keep.Active {
		filt.chain, filt.challenger, filt.challengeTicks = best, 0, 0
	} else if best != previous && samples[best].Frames*4 >= keep.Frames*5 {
		if filt.challenger != best {
			filt.challenger, filt.challengeTicks = best, 1
		} else {
			filt.challengeTicks++
		}
		if filt.challengeTicks >= 6 {
			filt.chain, filt.challenger, filt.challengeTicks = best, 0, 0
		}
	} else {
		filt.challenger, filt.challengeTicks = 0, 0
	}
	chosen := samples[filt.chain]
	chosen.Low1FPS, chosen.P95FrameMs = serviceRecentFrameTimes(f, filt.chain, now, freq)
	filt.lastFrameQPC = ends[filt.chain]
	return chosen
}

func pmonFPSWorker(ctx context.Context, pid uint32, events chan pmServiceResult, resume ...<-chan uint64) error {
	var reset <-chan uint64
	if len(resume) > 0 {
		reset = resume[0]
	}
	return pmonFPSWorkerWithBenchmark(ctx, pid, events, reset, nil)
}

func pmonFPSWorkerWithBenchmark(ctx context.Context, pid uint32, events chan pmServiceResult, reset <-chan uint64, benchmark *atomic.Bool) error {
	var epoch uint64
	dll := pmServiceDLL()
	if dll == nil {
		return fmt.Errorf("service API DLL not available")
	}
	defer dll.Release()
	api, ok := resolvePMServiceAPI(dll)
	if !ok {
		return fmt.Errorf("service API exports not available")
	}
	var version [64]byte
	if code, _, _ := api.version.Call(uintptr(unsafe.Pointer(&version[0]))); code != 0 || binary.LittleEndian.Uint16(version[:]) != 3 || binary.LittleEndian.Uint16(version[2:]) < 4 {
		return fmt.Errorf("API version %d.%d (status %d)", binary.LittleEndian.Uint16(version[:]), binary.LittleEndian.Uint16(version[2:]), code)
	}
	var session, query uintptr
	if code, _, _ := api.open.Call(uintptr(unsafe.Pointer(&session))); code != 0 || session == 0 {
		return fmt.Errorf("open session status %d", code)
	}
	defer api.close.Call(session)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if code, _, _ := api.start.Call(session, uintptr(pid)); code != 0 {
		return fmt.Errorf("start tracking status %d", code)
	}
	defer api.stop.Call(session, uintptr(pid))
	elements := []pmServiceElement{{Metric: 1}, {Metric: 77}, {Metric: 92}}
	var stride uint32
	if code, _, _ := api.reg.Call(session, uintptr(unsafe.Pointer(&query)), uintptr(unsafe.Pointer(&elements[0])), uintptr(len(elements)), uintptr(unsafe.Pointer(&stride))); code != 0 || query == 0 {
		return fmt.Errorf("register frame query status %d", code)
	}
	defer api.free.Call(query)
	if stride < 20 || stride > 256 {
		return fmt.Errorf("invalid stride %d", stride)
	}
	var freq uint64
	if ok, _, _ := pmQPF.Call(uintptr(unsafe.Pointer(&freq))); ok == 0 || freq == 0 {
		return fmt.Errorf("QPC frequency unavailable")
	}
	buf := make([]byte, int(stride)*pmServiceBatch)
	recent := make([]pmServiceFrame, 0, 4096)
	var filter serviceFPSFilter
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			select {
			case raw := <-reset:
				epoch = raw
				filter = serviceFPSFilter{}
				recent = recent[:0]
			default:
			}
			count := uint32(pmServiceBatch)
			code, _, _ := api.consume.Call(query, uintptr(pid), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&count)))
			runtime.KeepAlive(buf)
			if code != 0 || count > pmServiceBatch {
				return fmt.Errorf("consume status %d/%d", code, count)
			}
			recent = append(recent, serviceFPSFrames(buf, int(stride), int(count), elements, pid)...)
			var qpc uint64
			if ok, _, _ := pmQPC.Call(uintptr(unsafe.Pointer(&qpc))); ok == 0 {
				return fmt.Errorf("QPC clock unavailable")
			}
			n := 0
			for _, v := range recent {
				if v.qpc >= epoch && qpc >= v.qpc && qpc-v.qpc <= 4*freq {
					recent[n] = v
					n++
				}
			}
			recent = recent[:n]
			if n > 8192 {
				recent = recent[n-8192:]
			}
			data := filter.measure(recent, qpc, freq, time.Now())
			update := pmServiceResult{data: data, epoch: epoch, frameQPC: filter.lastFrameQPC}
			if benchmark != nil && benchmark.Load() && filter.chain != 0 {
				update.benchNow, update.benchFreq, update.benchChain = qpc, freq, filter.chain
				for _, f := range recent {
					if f.chain == filter.chain && f.qpc <= qpc && qpc-f.qpc <= 4*freq {
						update.benchQPC = append(update.benchQPC, f.qpc)
					}
				}
				sort.Slice(update.benchQPC, func(i, j int) bool { return update.benchQPC[i] < update.benchQPC[j] })
			}
			// A poll with no new presents is not a new FPS measurement.
			// Freshness on the UI thread expires the last real sample.
			if update.data.Active || len(update.benchQPC) > 0 {
				publishLatestServiceFPS(events, update)
			}
		}
	}
}

func publishLatestServiceFPS(events chan pmServiceResult, update pmServiceResult) {
	// Keep the newest sample even when rendering or a startup probe briefly
	// pauses the UI. Never queue an old empty sample ahead of real frames.
	select {
	case events <- update:
		return
	default:
	}
	select {
	case <-events:
	default:
	}
	select {
	case events <- update:
	default:
	}
}

func (a *Application) stepPMService() {
	hwnd, pid := a.handles["gaming"], a.gameTargetPID
	if pid == a.gameCaptureManualStopPID || (pid != 0 && !a.store.GameFPSFollowsDisplay() && !a.gameTargetAvailable()) {
		pid = 0
	}
	now := time.Now()
	if s := a.pmFPSWorker; s != nil {
		current := s.hwnd == hwnd && s.pid == pid && s.generation == a.fpsGeneration && pid != 0
		if !current {
			a.pmFPS = fpsSnapshot{}
			if s.cancel != nil {
				s.cancel()
			}
		}
		select {
		case <-s.done:
			if current && s.result != nil && s.result != context.Canceled {
				a.pmRetry.fail(pid, s.generation, now)
			}
			a.pmFPSWorker = nil
			a.pmFPS = fpsSnapshot{}
		default:
		}
		if a.pmFPSWorker != nil {
			select {
			case v := <-s.events:
				if current {
					a.acceptStableServiceFPS(s, v, now)
					if validFPSAt(a.pmFPS, now, serviceFPSHold) {
						a.pmRetry = fpsServiceRetry{}
					}
					a.observeGameBenchmark(s, v, now)
				}
			default:
			}
			return
		}
	}
	if hwnd == 0 || pid == 0 {
		return
	}
	if !a.pmLastTry.IsZero() && a.pmRetry.wait(pid, a.fpsGeneration, now) {
		return
	}
	a.pmLastTry, a.pmLastTryPID = now, pid
	ctx, cancel := context.WithCancel(context.Background())
	s := &pmServiceWorker{pid: pid, hwnd: hwnd, generation: a.fpsGeneration, cancel: cancel, events: make(chan pmServiceResult, 1), done: make(chan struct{}), resume: make(chan uint64, 1)}
	a.pmFPSWorker = s
	go func() {
		defer close(s.done)
		defer cancel()
		s.result = pmonFPSWorkerWithBenchmark(ctx, pid, s.events, s.resume, &s.benchmarkSampling)
	}()
}
func (a *Application) livePMServiceFPS() fpsSnapshot {
	s, v := a.pmFPSWorker, a.pmFPS
	if s == nil || s.generation != a.fpsGeneration || s.pid != a.gameTargetPID || s.hwnd != a.handles["gaming"] || !v.Active || time.Since(v.Updated) > serviceFPSHold {
		return fpsSnapshot{}
	}
	return v
}

// A one-off target does not need the CLI's separate ETW permission prompt
// when an installed service can consume its frame events.
func (a *Application) startSelectedGameFPS(hwnd uintptr) {
	if pmRunServiceExists() {
		a.pmLastTry = time.Time{}
		a.pmRetry = fpsServiceRetry{}
		a.stepPMService()
		invalidate(hwnd)
		return
	}
	if a.fpsActivationNeeded() {
		a.offerFPSProvider(hwnd)
		return
	}
	a.startPresentMon(true)
}

// Preserve the last frame-backed reading across one brief gap, but never
// carry it to a different process, closed window, or foreground resume.
// A short transport stall is not a source change. Keep the last measured
// sample for this PID with its real timestamp, never refresh it synthetically.
const serviceFPSHold = 1600 * time.Millisecond

func (a *Application) acceptStableServiceFPS(s *pmServiceWorker, v pmServiceResult, now time.Time) {
	if v.epoch != s.epoch {
		return
	}
	if !validFPSAt(v.data, now, serviceFPSHold) || v.frameQPC == 0 {
		if now.Sub(s.pendingAt) > 900*time.Millisecond {
			s.pendingFrame = 0
		}
		return
	}
	if a.pmFPS.Active && now.Sub(a.pmFPS.Updated) <= serviceFPSHold {
		if v.data.Updated.After(a.pmFPS.Updated) {
			a.pmFPS = v.data
		}
		return
	}
	// One window with twelve distinct post-boundary frames already proves recovery.
	if v.data.Frames >= 12 {
		a.pmFPS = v.data
		s.pendingFrame = 0
		return
	}
	if s.pendingFrame == 0 || now.Sub(s.pendingAt) > 900*time.Millisecond {
		s.pendingFrame, s.pendingAt = v.frameQPC, now
		return
	}
	if v.frameQPC > s.pendingFrame {
		a.pmFPS = v.data
		s.pendingFrame = 0
	}
}

func (a *Application) observeFPSForeground() {
	if a.store != nil && a.store.GameFPSFollowsDisplay() {
		// Focus crossing displays must not reset an ongoing same-display capture.
		return
	}
	var owner uint32
	hwnd, _, _ := getForegroundWindow.Call()
	if hwnd != 0 {
		getWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&owner)))
	}
	if owner == uint32(os.Getpid()) {
		return
	} // don't reset for our settings popups
	// Chrome's visible window and genuine Present events can be in two
	// processes of that browser. Foreground transitions still refer to the
	// HWND whose compositor we selected.
	if hwnd != 0 && hwnd == a.gameTargetHWND && chromiumFPSExecutable(a.gameTargetExe) {
		owner = a.gameTargetPID
	}
	a.noteFPSForeground(owner, time.Now())
}
func (a *Application) noteFPSForeground(owner uint32, now time.Time) {
	pid := a.gameTargetPID
	active := pid != 0 && owner == pid
	if pid != a.fpsFocusPID {
		a.fpsFocusPID, a.fpsHadForeground, a.fpsResumedAt = pid, active, time.Time{}
		return
	}
	wasForeground := a.fpsHadForeground
	a.fpsHadForeground = active
	if !active || wasForeground || validFPSAt(a.pmFPS, now, serviceFPSHold) || validFPSAt(a.performanceFPS, now, liveCSVFPSHold) ||
		validFPSAt(a.liveRTSSFPS(), now, liveRTSSFPSHold) {
		return
	}
	a.fpsResumedAt, a.gameTargetSince = now, now
	a.pmFPS = fpsSnapshot{}
	if s := a.pmFPSWorker; s != nil && s.pid == pid && s.resume != nil {
		var frameFloor uint64
		if ok, _, _ := pmQPC.Call(uintptr(unsafe.Pointer(&frameFloor))); ok != 0 {
			s.epoch, s.pendingFrame = frameFloor, 0
			select {
			case <-s.resume:
			default:
			}
			select {
			case s.resume <- frameFloor:
			default:
			}
		}
	}
}
