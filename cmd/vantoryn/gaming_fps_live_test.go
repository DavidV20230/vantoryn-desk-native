package main

import (
	"math"
	"testing"
	"time"
)

func TestGamingFPSChartMovesWithTimeNotPointSlots(t *testing.T) {
	now := time.Unix(600, 0)
	plot := pickerRect{15, 10, 250, 60}
	before := now.Add(-600 * time.Millisecond)
	late := now.Add(-100 * time.Millisecond)
	x := gamingFPSPlotX(plot, late, now, false)
	moved := gamingFPSPlotX(plot, late, now.Add(100*time.Millisecond), false)
	if x-moved < 3 || x-moved > 5 {
		t.Fatalf("plot did not move smoothly without adding a sample: %d → %d", x, moved)
	}
	if gap := x - gamingFPSPlotX(plot, before, now, false); gap != 21 {
		t.Fatalf("real 500 ms gap compressed to sample slots: %d", gap)
	}
	p := []gamingFPSPoint{{at: now.Add(-8 * time.Second), fps: 40}, {at: before, fps: 50}, {at: late, fps: 51, breakBefore: true}}
	if v := gamingFPSVisiblePoints(plot, p, now, false); len(v) != 2 || !v[1].breakBefore {
		t.Fatalf("offscreen samples or gap mishandled: %+v", v)
	}
	if gamingFPSReadout(59.82) != "59.8" || gamingFPSReadout(60) != "60" {
		t.Fatal("measured fractional changes disappeared")
	}
}

func TestGamingFPSHistoryDoesNotAdvanceWhenSignalStops(t *testing.T) {
	t0 := time.Unix(600, 0)
	var h gamingFPSHistory
	if !h.observe(t0, 7, "pm", t0, 60, true) {
		t.Fatal("first point did not produce an update")
	}
	if h.observe(t0.Add(time.Second), 7, "pm", t0, 60, true) {
		t.Fatal("duplicate reading moved the chart")
	}
	if !h.observe(t0.Add(time.Minute), 7, "pm", t0, 60, true) {
		t.Fatal("no-signal state did not update once")
	}
	if h.observe(t0.Add(2*time.Minute), 7, "pm", t0, 60, true) {
		t.Fatal("repeated no-signal timer moved chart")
	}
	if s := h.samples(7, t0.Add(2*time.Minute)); len(s) != 1 || s[0].fps != 60 {
		t.Fatalf("elapsed wall time replaced actual history: %+v", s)
	}
}

func TestGamingFPSHistoryAcceptsOnlyNewMeasurementsForCurrentTarget(t *testing.T) {
	now := time.Unix(600, 0)
	h := gamingFPSHistory{}
	h.observe(now, 8, "providerA", now, 55, true)
	h.observe(now, 8, "providerA", now, 99, true)                                    // Duplicate.
	h.observe(now.Add(time.Second), 8, "providerA", now.Add(-time.Second), 70, true) // Out of order.
	if got := h.samples(8, now); len(got) != 1 || got[0].fps != 55 || len(h.samples(9, now)) != 0 {
		t.Fatalf("duplicate, rejected point or points from another PID leaked: %+v", got)
	}
	h.observe(now.Add(2*time.Second), 9, "providerA", now.Add(2*time.Second), 44, true)
	if got := h.samples(9, now.Add(2*time.Second)); len(got) != 1 || got[0].fps != 44 || len(h.samples(8, now)) != 0 {
		t.Fatalf("previous game's FPS leaked: %+v", got)
	}
	h.observe(now.Add(3*time.Second), 0, "", time.Time{}, 0, false)
	if len(h.points) != 0 {
		t.Fatal("cleared target kept points")
	}
}

func TestGamingFPSHistoryMarksEachGapWithoutForgingReadings(t *testing.T) {
	now := time.Unix(600, 0)
	h := gamingFPSHistory{}
	record := func(ms int, provider string, v float64, active bool) {
		at := now.Add(time.Duration(ms) * time.Millisecond)
		h.observe(at, 17, provider, at, v, active)
	}
	record(500, "providerA", 58, true)
	record(650, "providerA", 0, true)
	record(800, "providerA", 0, false)
	record(1000, "providerA", 62, true)
	record(1200, "providerA", math.NaN(), true)
	record(1600, "providerA", 63, true)
	record(4200, "providerA", 65, true) // Long gap without an intervening poll.
	record(4450, "providerB", 59, true) // Different provider: don't join the traces.
	record(4700, "providerB", 57, true) // Consecutive sample: join.
	s := h.samples(17, now.Add(5*time.Second))
	want := []bool{false, true, true, true, true, false}
	if len(s) != len(want) {
		t.Fatalf("recorded %d real points; want %d", len(s), len(want))
	}
	for i, gap := range want {
		if s[i].breakBefore != gap {
			t.Errorf("sample %d: gap=%v want %v", i, s[i].breakBefore, gap)
		}
	}
	h.observe(now.Add(10*time.Second), 17, "providerB", now.Add(5*time.Second), 103, true)
	h.observe(now.Add(10*time.Second), 17, "providerB", now.Add(11*time.Second), 123, true)
	if len(h.points) != len(want) {
		t.Fatal("stale or future measurements were plotted")
	}
	if got := h.samples(17, now.Add(35*time.Second)); len(got) != len(want) {
		t.Fatal("time elapsed removed valid observations")
	}
}

func TestGamingFPSHistoryBoundedDuringRapidUpdates(t *testing.T) {
	now := time.Unix(600, 0)
	var history gamingFPSHistory
	for i := 0; i < gamingFPSMaxPoints+80; i++ {
		at := now.Add(time.Duration(i) * time.Millisecond)
		history.observe(at, 7, "provider", at, float64(i+1), true)
	}
	if len(history.points) != gamingFPSMaxPoints {
		t.Fatalf("unbounded chart: %d", len(history.points))
	}
	if history.points[0].fps != 81 {
		t.Fatal("oldest points were not evicted by capacity")
	}
}

func TestGamingPresentRateRespondsToCameraChangeWithoutOldSmoothing(t *testing.T) {
	const hz = uint64(1_000_000)
	const now = uint64(2_000_000)
	var q []uint64
	for n := now - hz; n < now-400_000; n += 10_000 {
		q = append(q, n) // 100 FPS before the camera turn.
	}
	for n := now - 400_000; n <= now; n += 20_000 {
		q = append(q, n) // Now 50 FPS with the new view.
	}
	if got := gamingRecentPresentFPS(q, hz); got != 50 {
		t.Fatalf("live reading dragged old scene into new one: %.2f", got)
	}
	if got := gamingRecentPresentFPS([]uint64{200_000, 500_000, 800_000}, hz); math.Abs(got-3.333333) > 0.001 {
		t.Fatalf("low but genuinely observed frame rate disappeared: %.2f", got)
	}
}

func TestGamingFPSRefreshRepaintsCompactEvenWhenSourceSilentlyExpires(t *testing.T) {
	var refresh gamingFPSRefresh
	at := time.Unix(100, 0)
	if !refresh.discover(at) || refresh.discover(at.Add(125*time.Millisecond)) || !refresh.discover(at.Add(250*time.Millisecond)) {
		t.Fatal("discovery should not scan the window stack on every readout tick")
	}
	if !refresh.repaint("60", false, false) || refresh.repaint("60", false, false) {
		t.Fatal("stable compact value should not trigger redraw every tick")
	}
	if !refresh.repaint("無資料", false, false) || refresh.repaint("無資料", false, false) {
		t.Fatal("dropped source should remove the old numeric FPS exactly once")
	}
	if !refresh.repaint("55", false, false) || !refresh.repaint("55", true, false) {
		t.Fatal("real renewed data or new chart points must repaint compact")
	}
}
