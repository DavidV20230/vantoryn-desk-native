package main

import (
	"math"
	"sort"
	"strconv"
	"time"
)

const (
	gamingFPSFreshFor      = 3 * time.Second
	gamingFPSConnectWithin = 2250 * time.Millisecond
	gamingFPSMaxPoints     = 768 // Bounded storage; the visible span depends on the viewport, not elapsed time.
)

type gamingFPSPoint struct {
	at          time.Time
	fps         float64
	breakBefore bool
}

type gamingFPSHistory struct {
	pid     uint32
	source  string
	points  []gamingFPSPoint
	missing bool
}

// Show a tenth when measured FPS varies within one integer, without
// manufacturing changing digits for a truly steady source.
func gamingFPSReadout(fps float64) string {
	return strconv.FormatFloat(math.Round(fps*10)/10, 'f', -1, 64)
}

func gamingFPSFresh(now, at time.Time) bool {
	age := now.Sub(at)
	return !at.IsZero() && age >= 0 && age <= gamingFPSFreshFor
}

// observe accepts only new, process-scoped measurements. A paused or stopped
// provider opens a gap, instead of extending the last number or writing zeros.
func (h *gamingFPSHistory) observe(now time.Time, pid uint32, source string, at time.Time, value float64, active bool) bool {
	changed := h.pid != pid
	if changed {
		*h = gamingFPSHistory{pid: pid}
	}
	if pid == 0 || !active || !gamingFPSFresh(now, at) || !gamingSampleValid(value) {
		changed = changed || (!h.missing && len(h.points) != 0)
		h.missing = true
		return changed
	}
	jump := h.missing
	if len(h.points) != 0 {
		prev := h.points[len(h.points)-1].at
		if !at.After(prev) {
			return changed
		}
		jump = jump || source != h.source || at.Sub(prev) > gamingFPSConnectWithin
	}
	if len(h.points) == gamingFPSMaxPoints {
		copy(h.points, h.points[1:])
		h.points = h.points[:gamingFPSMaxPoints-1]
	}
	h.points = append(h.points, gamingFPSPoint{at, value, jump})
	h.source, h.missing = source, false
	return true
}

func (h gamingFPSHistory) samples(pid uint32, now time.Time) []gamingFPSPoint {
	if pid == 0 || h.pid != pid {
		return nil
	}
	last := sort.Search(len(h.points), func(i int) bool { return h.points[i].at.After(now) })
	return h.points[:last]
}

const gamingFPSReadoutMS = 100
const gamingFPSChartMS = 33

// Chart pixels follow the monotonic time axis, not one column per sample.
// A temporary provider gap therefore leaves real empty space behind.
func gamingFPSPlotX(plot pickerRect, at, now time.Time, compact bool) int {
	speed := 42.0
	if compact {
		speed = 28
	}
	return plot.X + plot.W - 1 - int(math.Round(now.Sub(at).Seconds()*speed))
}

func gamingFPSVisiblePoints(plot pickerRect, points []gamingFPSPoint, now time.Time, compact bool) []gamingFPSPoint {
	i := sort.Search(len(points), func(i int) bool { return gamingFPSPlotX(plot, points[i].at, now, compact) >= plot.X })
	return points[i:]
}

type gamingFPSRefresh struct {
	overlay       uintptr
	nextDiscovery time.Time
	priorFPS      string
	hasFPS        bool
}

func (r *gamingFPSRefresh) discover(now time.Time) bool {
	if now.Before(r.nextDiscovery) {
		return false
	}
	r.nextDiscovery = now.Add(250 * time.Millisecond)
	return true
}

// Compare with the last refresh, not two readings in one timer message:
// freshness can expire between polls even if the provider did nothing.
func (r *gamingFPSRefresh) repaint(fps string, chartChanged, pendingPhase bool) bool {
	changed := !r.hasFPS || r.priorFPS != fps
	r.priorFPS, r.hasFPS = fps, true
	return changed || chartChanged || pendingPhase
}

// Read the newest ~350ms of one chosen swap chain. Older frames only help
// establish a low-rate stream; no extrapolation, cross-chain sums, or EMA.
func gamingRecentPresentFPS(sorted []uint64, freq uint64) float64 {
	if len(sorted) < 3 || freq == 0 {
		return 0
	}
	end := sorted[len(sorted)-1]
	tail := freq * 35 / 100
	start := len(sorted) - 1
	for start > 0 && (end-sorted[start-1] <= tail || len(sorted)-start < 3 || end-sorted[start] < freq/5) {
		start--
	}
	if sorted[start] >= end {
		return 0
	}
	return float64(len(sorted)-1-start) * float64(freq) / float64(end-sorted[start])
}
