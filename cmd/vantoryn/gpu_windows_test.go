//go:build windows

package main

import (
	"strings"
	"testing"
	"time"
)

func TestPhysicalGPUEngineSeparatesAdapterAndEngine(t *testing.T) {
	a := gpuPhysicalEngine("pid_123_luid_0x0_0x123_phys_0_eng_1_engtype_3D")
	b := gpuPhysicalEngine("pid_987_luid_0x0_0x123_phys_0_eng_1_engtype_3D#1")
	copyEngine := gpuPhysicalEngine("pid_123_luid_0x0_0x123_phys_0_eng_2_engtype_Copy")
	otherAdapter := gpuPhysicalEngine("pid_123_luid_0x0_0x456_phys_0_eng_1_engtype_3D")
	if !strings.HasPrefix(a, "luid_") || a != b || a == copyEngine || a == otherAdapter {
		t.Fatalf("unreliable grouping: %s %s %s %s", a, b, copyEngine, otherAdapter)
	}
}

// Capability-gated hardware smoke; unit tests do not assume a WDDM-capable runner.
func TestNativePDHSample(t *testing.T) {
	var g gpuSampler
	defer g.close()
	var s systemMetrics
	g.sample(&s)
	if g.query == 0 {
		t.Skip("Windows did not expose a GPU PDH query")
	}
	time.Sleep(400 * time.Millisecond)
	g.sample(&s)
	if !s.GPUMemoryAvailable && !s.GPUUtilAvailable {
		t.Skipf("Windows GPU counters had no valid rows: memory handle %x, engine handle %x", g.mem, g.util)
	}
	if s.GPUUtilAvailable && (s.GPUUtil < 0 || s.GPUUtil > 100) {
		t.Fatalf("invalid utilization: %v", s.GPUUtil)
	}
	engineRows := 0
	g.array(g.util, pdhDouble, func(_ string, _ float64) { engineRows++ })
	t.Logf("native PDH dedicated GiB=%.3f available=%t busiest engine=%.2f%% available=%t observed engine rows=%d", s.GPUUsedGB, s.GPUMemoryAvailable, s.GPUUtil, s.GPUUtilAvailable, engineRows)
}
