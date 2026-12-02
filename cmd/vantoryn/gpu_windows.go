//go:build windows

package main

import (
	"math"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// The English-counter API localizes non-wildcard names. Read the wildcard
// counter array at each sample so a newly launched process is immediately
// included without reinitializing the query or dropping rate-counter history.
var pdh = syscall.NewLazyDLL("pdh.dll")
var pPdhOpen = pdh.NewProc("PdhOpenQueryW")
var pPdhClose = pdh.NewProc("PdhCloseQuery")
var pPdhAdd = pdh.NewProc("PdhAddEnglishCounterW")
var pPdhCollect = pdh.NewProc("PdhCollectQueryData")
var pPdhArray = pdh.NewProc("PdhGetFormattedCounterArrayW")

const (
	pdhDouble   = 0x200
	pdhLarge    = 0x400
	pdhMoreData = 0x800007d2
	pdhMaxArray = 4 << 20
)

type pdhValue struct {
	Status uint32
	Pad    uint32
	Raw    uint64
}
type pdhArrayItem struct {
	name  uintptr
	value pdhValue
}
type gpuSampler struct {
	query, mem, util uintptr
	attempt          time.Time
	buffer           []uint64 // aligned storage, shared by sequential reads
}

var gpuPDH gpuSampler

func (g *gpuSampler) close() {
	if g.query != 0 {
		pPdhClose.Call(g.query)
		g.query, g.mem, g.util = 0, 0, 0
	}
	g.buffer = nil
}

func (g *gpuSampler) init() {
	g.attempt = time.Now()
	for _, proc := range []*syscall.LazyProc{pPdhOpen, pPdhAdd, pPdhClose, pPdhCollect, pPdhArray} {
		if proc.Find() != nil {
			return
		}
	}
	var query uintptr
	r, _, _ := pPdhOpen.Call(0, 0, uintptr(unsafe.Pointer(&query)))
	if r != 0 || query == 0 {
		return
	}
	g.query = query
	add := func(path string) uintptr {
		var handle uintptr
		ret, _, _ := pPdhAdd.Call(query, uintptr(unsafe.Pointer(str(path))), 0, uintptr(unsafe.Pointer(&handle)))
		if ret != 0 {
			return 0
		}
		return handle
	}
	g.mem = add(`\GPU Adapter Memory(*)\Dedicated Usage`)
	g.util = add(`\GPU Engine(*)\Utilization Percentage`)
	if g.mem == 0 && g.util == 0 {
		g.close()
	}
}

func pdhArrayName(buf []uint64, pointer uintptr, limit uint32) string {
	base := uintptr(unsafe.Pointer(&buf[0]))
	if pointer < base || pointer-base >= uintptr(limit) || (pointer-base)%2 != 0 {
		return ""
	}
	offset := pointer - base
	name := unsafe.Slice((*uint16)(unsafe.Add(unsafe.Pointer(&buf[0]), offset)), int((uintptr(limit)-offset)/2))
	for i, c := range name {
		if c == 0 {
			return syscall.UTF16ToString(name[:i])
		}
	}
	return ""
}

func (g *gpuSampler) array(handle, format uintptr, consume func(string, float64)) {
	if handle == 0 {
		return
	}
	// Default + warm-reuse: no wildcard expansion at every repaint, no arbitrary
	// 48-engine truncation. Retry once if instances arrived during collection.
	if len(g.buffer) == 0 {
		g.buffer = make([]uint64, 512)
	}
	for attempt := 0; attempt < 2; attempt++ {
		size, count := uint32(len(g.buffer)*8), uint32(0)
		result, _, _ := pPdhArray.Call(handle, format, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&g.buffer[0])))
		if uint32(result) == pdhMoreData && size > uint32(len(g.buffer)*8) && size <= pdhMaxArray {
			g.buffer = make([]uint64, (int(size)+7)/8)
			continue
		}
		if result != 0 || size > uint32(len(g.buffer)*8) || uint64(count)*uint64(unsafe.Sizeof(pdhArrayItem{})) > uint64(size) {
			return
		}
		rows := unsafe.Slice((*pdhArrayItem)(unsafe.Pointer(&g.buffer[0])), int(count))
		for _, row := range rows {
			if row.value.Status > 1 {
				continue
			}
			v := float64(int64(row.value.Raw))
			if format == pdhDouble {
				v = math.Float64frombits(row.value.Raw)
			}
			if !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 {
				consume(pdhArrayName(g.buffer, row.name, size), v)
			}
		}
		runtime.KeepAlive(g.buffer)
		return
	}
}

// Windows reports one engine utilization row per process. Sum the rows for
// the same physical engine, then show the busiest engine (not a sum of
// unlike engines across multiple adapters).
func gpuPhysicalEngine(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	if split := strings.Index(name, "_luid_"); strings.HasPrefix(name, "pid_") && split > 4 {
		name = name[split+1:]
	}
	if duplicate := strings.LastIndex(name, "#"); duplicate > 0 {
		name = name[:duplicate]
	}
	return name
}

func (g *gpuSampler) sample(s *systemMetrics) {
	s.GPUMemoryAvailable, s.GPUUtilAvailable = false, false
	s.GPUUsedGB, s.GPUUtil = 0, 0
	if g.query == 0 {
		if g.attempt.IsZero() || time.Since(g.attempt) > time.Minute {
			g.init()
		}
		if g.query == 0 {
			return
		}
	}
	if r, _, _ := pPdhCollect.Call(g.query); r != 0 {
		return
	}
	g.array(g.mem, pdhLarge, func(_ string, v float64) {
		s.GPUUsedGB += v / (1024 * 1024 * 1024)
		s.GPUMemoryAvailable = true
	})
	byEngine := make(map[string]float64)
	g.array(g.util, pdhDouble, func(name string, v float64) {
		if key := gpuPhysicalEngine(name); key != "" {
			byEngine[key] += v
			s.GPUUtilAvailable = true
		}
	})
	for _, util := range byEngine {
		s.GPUUtil = min(100, max(s.GPUUtil, util))
	}
}
