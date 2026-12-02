package main

import (
	"path"
	"strings"
	"time"
)

const (
	gameCPUInterval = 500 * time.Millisecond
	gameCPUExpiry   = 3 * time.Second
)

type gameProcessReading struct {
	pid            uint32
	created, ticks uint64
	at             time.Time
	cpu            float64
	cpuValid       bool
	workingSet     uint64
	memoryValid    bool
}

func (v gameProcessReading) withCPUFrom(prev gameProcessReading, logicalCPUs int) gameProcessReading {
	v.cpu, v.cpuValid = 0, false
	elapsed := v.at.Sub(prev.at)
	if v.pid == 0 || v.pid != prev.pid || v.created == 0 || v.created != prev.created ||
		v.ticks < prev.ticks || elapsed < 250*time.Millisecond || elapsed > 5*time.Second || logicalCPUs < 1 {
		return v
	}
	// GetProcessTimes provides cumulative 100 ns units. Normalize to total
	// logical CPU capacity, not to one core or the capture program's own load.
	v.cpu = min(100, float64(v.ticks-prev.ticks)*10000/float64(elapsed)/float64(logicalCPUs))
	v.cpuValid = true
	return v
}

type gameCPUTarget struct {
	pid, windowPID uint32
	hwnd           uintptr
	exe            string
	browser        bool
}

func gameCPUScope(pid, windowPID uint32, hwnd uintptr, exe string, browser, verifiedWindowless bool) gameCPUTarget {
	if pid == 0 || (hwnd == 0 && !verifiedWindowless) ||
		(hwnd != 0 && (windowPID == 0 || (pid != windowPID && !browser))) {
		return gameCPUTarget{}
	}
	if hwnd == 0 {
		windowPID, browser = pid, false
	}
	return gameCPUTarget{pid: pid, windowPID: windowPID, hwnd: hwnd, exe: exe, browser: browser}
}

type gameCPUProcess struct {
	gameProcessReading
	parent uint32
	image  string
}

func gameCPUImageName(image string) string {
	return path.Base(strings.ReplaceAll(image, "\\", "/"))
}

// Processes must share both an installed binary and a live chain to this
// exact browser root. A PID match alone is not enough after reuse.
func gameCPUBrowserFamily(root uint32, candidates map[uint32]gameCPUProcess) map[uint32]gameProcessReading {
	head, ok := candidates[root]
	if !ok || head.created == 0 || head.image == "" {
		return nil
	}
	result := map[uint32]gameProcessReading{root: head.gameProcessReading}
	for pid, candidate := range candidates {
		if pid == root || candidate.created == 0 || !strings.EqualFold(head.image, candidate.image) {
			continue
		}
		child := candidate
		for n := 0; n < len(candidates); n++ {
			parent, ok := candidates[child.parent]
			// Equal timestamps are possible if processes are created during the same clock tick.
			if !ok || parent.created == 0 || parent.created > child.created || !strings.EqualFold(head.image, parent.image) {
				break
			}
			if child.parent == root {
				result[pid] = candidate.gameProcessReading
				break
			}
			child = parent
		}
	}
	return result
}

type gameCPUObservation struct {
	target  gameCPUTarget
	at      time.Time
	members map[uint32]gameProcessReading
}

func (v gameCPUObservation) readingFrom(prev gameCPUObservation, logicalCPUs int) gameProcessReading {
	root := v.members[v.target.windowPID]
	root.cpu, root.cpuValid = 0, false
	if v.target != prev.target || root.pid == 0 || root.created != prev.members[v.target.windowPID].created {
		return root
	}
	if !v.target.browser {
		return root.withCPUFrom(prev.members[root.pid], logicalCPUs)
	}
	// Deltas are paired by process identity before summing. Subtracting
	// two group totals instead spikes or goes backwards on process churn.
	for pid, current := range v.members {
		delta := current.withCPUFrom(prev.members[pid], logicalCPUs)
		if delta.cpuValid {
			root.cpu += delta.cpu
			root.cpuValid = true
		}
	}
	root.cpu = min(100, root.cpu)
	return root
}
