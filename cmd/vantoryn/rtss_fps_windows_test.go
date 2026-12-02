//go:build windows

package main

import (
	"encoding/binary"
	"strconv"
	"testing"
	"time"
	"unsafe"
)

func makeRTSSFixture() []byte {
	b := make([]byte, 4096)
	p := binary.LittleEndian.PutUint32
	for i, v := range []uint32{0x52545353, 0x20013, 300, 32, 2} {
		p(b[4*i:], v)
	}
	for j, pid := range []uint32{700, 1200} {
		row := b[32+j*300:]
		p(row, pid)
		copy(row[4:], "Dungeons-Win64-Shipping.exe")
		p(row[268:], 1000)
		p(row[272:], 2000)
		p(row[276:], uint32(60+j*84))
	}
	return b
}
func TestRTSSOnlyTargetAndFreshFrames(t *testing.T) {
	b := makeRTSSFixture()
	x := parseRTSSFPS(b, 1200, "DUNGEONS-WIN64-SHIPPING.EXE")
	if x.fps != 144 || x.frames != 144 {
		t.Fatalf("wrong process value: %#v", x)
	}
	if parseRTSSFPS(b, 12, "Dungeons-Win64-Shipping.exe").pid != 0 || parseRTSSFPS(b, 1200, "steam.exe").pid != 0 {
		t.Fatal("cross-process attribution")
	}
	s := rtssFPSState{}
	now := time.Now()
	s.observe(x, now)
	s.observe(x, now.Add(time.Second))
	if !s.updated.IsZero() {
		t.Fatal("first unchanging sample is not live")
	}
	x.end += 1000
	s.observe(x, now.Add(2*time.Second))
	if s.updated.IsZero() {
		t.Fatal("fresh sample was not accepted")
	}
	s.observe(rtssFPSReading{}, now)
	if s.reading.pid != 0 {
		t.Fatal("missing publisher kept stale FPS")
	}
	for _, wrong := range []int{0, 4, 8, 12, 16} {
		x := makeRTSSFixture()
		binary.LittleEndian.PutUint32(x[wrong:], 0xffffffff)
		if parseRTSSFPS(x, 1200, "Dungeons-Win64-Shipping.exe").pid != 0 {
			t.Fatalf("accepted bad header at %v", wrong)
		}
	}
}
func TestReadRTSSFromNativeReadOnlyView(t *testing.T) {
	name := "VantorynRTSSQA_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	create := kernel32.NewProc("CreateFileMappingW")
	h, _, _ := create.Call(^uintptr(0), 0, 4, 0, 4096, uintptr(unsafe.Pointer(str(name))))
	if h == 0 {
		t.Fatal("cannot create isolated QA mapping")
	}
	defer closeHandle.Call(h)
	ptr, _, _ := rtssMap.Call(h, 2, 0, 0, 4096)
	if ptr == 0 {
		t.Fatal("cannot populate isolated QA mapping")
	}
	defer rtssUnmap.Call(ptr)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(ptr)), 4096), makeRTSSFixture())
	if r := readRTSSMapping(name, 700, "Dungeons-Win64-Shipping.exe"); r.fps != 60 {
		t.Fatalf("read-only mapped value: %#v", r)
	}
}
