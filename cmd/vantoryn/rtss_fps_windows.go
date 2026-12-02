//go:build windows

package main

import (
	"bytes"
	"encoding/binary"
	"strings"
	"time"
	"unsafe"
)

var rtssOpenMapping = kernel32.NewProc("OpenFileMappingW")
var rtssMap = kernel32.NewProc("MapViewOfFile")
var rtssUnmap = kernel32.NewProc("UnmapViewOfFile")
var rtssVirtualQuery = kernel32.NewProc("VirtualQuery")

type rtssMemoryRegion struct {
	base, allocationBase uintptr
	allocProtect         uint32
	size                 uintptr
	state, protect, kind uint32
}
type rtssFPSReading struct {
	pid, end, frames uint32
	fps              float64
}
type rtssFPSState struct {
	reading rtssFPSReading
	updated time.Time
}

const rtssFPSHeader = 20
const rtssFPSRow = 284
const rtssFPSMap = "RTSSSharedMemoryV2"
const rtssFPSSource = "RTSS"

func readRTSSMapping(name string, pid uint32, exe string) rtssFPSReading {
	if pid == 0 || exe == "" {
		return rtssFPSReading{}
	}
	h, _, _ := rtssOpenMapping.Call(4, 0, uintptr(unsafe.Pointer(str(name)))) // FILE_MAP_READ only
	if h == 0 {
		return rtssFPSReading{}
	}
	defer closeHandle.Call(h)
	view, _, _ := rtssMap.Call(h, 4, 0, 0, 0)
	if view == 0 {
		return rtssFPSReading{}
	}
	defer rtssUnmap.Call(view)
	var region rtssMemoryRegion
	n, _, _ := rtssVirtualQuery.Call(view, uintptr(unsafe.Pointer(&region)), unsafe.Sizeof(region))
	if n != unsafe.Sizeof(region) || region.base != view || region.state != 0x1000 || region.protect&0x101 != 0 || region.size < rtssFPSHeader {
		return rtssFPSReading{}
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(view)), int(min(region.size, uintptr(256<<20))))
	return parseRTSSFPS(b, pid, exe)
}

func parseRTSSFPS(b []byte, pid uint32, exe string) rtssFPSReading {
	if len(b) < rtssFPSHeader || pid == 0 || exe == "" {
		return rtssFPSReading{}
	}
	var hdr [rtssFPSHeader]byte
	copy(hdr[:], b)
	field := binary.LittleEndian.Uint32
	if field(hdr[:]) != 0x52545353 || field(hdr[4:])>>16 != 2 {
		return rtssFPSReading{}
	}
	size, offset, count := int(field(hdr[8:])), int(field(hdr[12:])), int(field(hdr[16:]))
	if size < rtssFPSRow || offset < rtssFPSHeader || offset > len(b) || count <= 0 || count > 256 || count > (len(b)-offset)/size {
		return rtssFPSReading{}
	}
	for i := 0; i < count; i++ {
		from := offset + i*size
		row := b[from : from+rtssFPSRow]
		if field(row) != pid {
			continue
		}
		var a, z [rtssFPSRow]byte
		copy(a[:], row)
		copy(z[:], row)
		if a != z || field(a[:]) != pid || !bytes.Equal(hdr[:], b[:rtssFPSHeader]) {
			continue
		}
		name := a[4:264]
		if n := bytes.IndexByte(name, 0); n >= 0 {
			name = name[:n]
		}
		pieces := strings.FieldsFunc(string(name), func(c rune) bool { return c == '/' || c == '\\' })
		if len(pieces) == 0 || !strings.EqualFold(pieces[len(pieces)-1], exe) {
			continue
		}
		start, end, frames := field(a[268:]), field(a[272:]), field(a[276:])
		elapsed := end - start
		if start == 0 || elapsed < 50 || elapsed > 10000 || frames == 0 {
			continue
		}
		fps := float64(frames) * 1000 / float64(elapsed)
		if fps <= 0 || fps > 2500 {
			continue
		}
		return rtssFPSReading{pid, end, frames, fps}
	}
	return rtssFPSReading{}
}

func (s *rtssFPSState) observe(r rtssFPSReading, now time.Time) {
	if r.pid == 0 {
		*s = rtssFPSState{}
		return
	}
	if s.reading.pid != r.pid {
		s.reading, s.updated = r, time.Time{}
		return
	}
	if s.reading.end != r.end {
		s.reading, s.updated = r, now
	}
}

func (a *Application) readRTSSGameFPS() {
	// Do not launch RTSS, change any profile, or ask it to connect to a game.
	// Consume only fresh data an already-running RTSS publishes.
	now := time.Now()
	var r rtssFPSReading
	if a.gameTargetPID != 0 && a.gameTargetPID != a.gameCaptureManualStopPID {
		r = readRTSSMapping(rtssFPSMap, a.gameTargetPID, a.gameTargetExe)
	}
	a.rtssFPS.observe(r, now)
}

func (a *Application) liveRTSSFPS() fpsSnapshot {
	rt := a.rtssFPS
	if rt.reading.pid == 0 || rt.reading.pid != a.gameTargetPID || rt.updated.IsZero() || time.Since(rt.updated) > 3*time.Second {
		return fpsSnapshot{}
	}
	return fpsSnapshot{FPS: rt.reading.fps, Frames: int(rt.reading.frames), Updated: rt.updated, Active: true, Source: rtssFPSSource}
}
