//go:build windows && amd64

package main

import (
	"encoding/binary"
	"math"
	"testing"
	"time"
	"unsafe"
)

func TestPmonServiceSelectsPIDAndRejectsBadLayouts(t *testing.T) {
	if unsafe.Sizeof(pmServiceElement{}) != 32 {
		t.Fatal("wrong x64 query element ABI")
	}
	e := []pmServiceElement{{Offset: 0, Size: 8}, {Offset: 8, Size: 8}, {Offset: 16, Size: 4}}
	b := make([]byte, 72)
	for i := 0; i < 3; i++ {
		row := b[i*24:]
		binary.LittleEndian.PutUint64(row, 12)
		binary.LittleEndian.PutUint64(row[8:], 4500+uint64(i)*250)
		binary.LittleEndian.PutUint32(row[16:], uint32(910+i%2))
	}
	got := serviceFPSFrames(b, 24, 3, e, 910)
	if len(got) != 2 || got[0].qpc != 4500 || got[1].qpc != 5000 {
		t.Fatalf("wrong frame attribution: %v", got)
	}
	e[2].Offset = 22
	if serviceFPSFrames(b, 24, 3, e, 910) != nil || serviceFPSFrames(b, 24, 9, e, 910) != nil {
		t.Fatal("accepted unusable API layout")
	}
}
func TestPmonServiceUsesOneCurrentSwapchain(t *testing.T) {
	const f = uint64(600000)
	const now = uint64(9000000)
	var in []pmServiceFrame
	for i := uint64(0); i < 60; i++ {
		q := now - i*10000
		in = append(in, pmServiceFrame{77, q}, pmServiceFrame{77, q})
	}
	for i := uint64(0); i < 12; i++ {
		in = append(in, pmServiceFrame{99, now - i*50000})
	}
	in = append(in, pmServiceFrame{77, now + 10}, pmServiceFrame{77, now - 4*f})
	v := serviceFPSStats(in, now, f, time.Now())
	if !v.Active || math.Abs(v.FPS-60) > 0.01 || v.Frames != 60 || v.Source != pmServiceSource {
		t.Fatalf("incorrect source or measurement: %#v", v)
	}
	if serviceFPSStats(in, now+4*f, f, time.Now()).Active {
		t.Fatal("stale data remained active")
	}
}
