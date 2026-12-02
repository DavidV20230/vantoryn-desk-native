package main

import (
	"slices"
	"sort"
	"time"
)

const gamingLatencyWindow = 10 * time.Minute

type gamingLatencySample struct {
	at time.Time
	ms float64 // zero means a failed probe, not a zero-latency observation
}

type gamingLatencyStats struct {
	count              int
	min, max, avg, p95 float64
	last               gamingLatencySample
}

func gamingRecentLatency(history []gamingLatencySample, now time.Time) []gamingLatencySample {
	// The series is kept in acquisition order, never extrapolated to "now".
	first := sort.Search(len(history), func(i int) bool {
		return !history[i].at.Before(now.Add(-gamingLatencyWindow))
	})
	last := sort.Search(len(history), func(i int) bool { return history[i].at.After(now) })
	return history[first:last]
}

func summarizeGamingLatency(history []gamingLatencySample) (s gamingLatencyStats) {
	var buf [40]float64
	values := buf[:0]
	for _, v := range history {
		if !gamingSampleValid(v.ms) {
			continue
		}
		values = append(values, v.ms)
		s.avg += v.ms
		s.last = v
	}
	s.count = len(values)
	if s.count > 0 {
		s.avg /= float64(s.count)
		slices.Sort(values)
		s.min, s.max = values[0], values[s.count-1]
		s.p95 = values[(95*s.count+99)/100-1]
	}
	return
}

func gamingLatencyX(r pickerRect, t, now time.Time) int {
	fromStart := t.Sub(now.Add(-gamingLatencyWindow))
	offset := max(time.Duration(0), min(gamingLatencyWindow, fromStart))
	return r.X + int(int64(r.W-1)*int64(offset)/int64(gamingLatencyWindow))
}

func gamingLatencyContinuous(prior, next gamingLatencySample) bool {
	// Probe interval is 20 s; an overrun or a pause is a visible break.
	d := next.at.Sub(prior.at)
	return gamingSampleValid(prior.ms) && gamingSampleValid(next.ms) && d > 0 && d <= 35*time.Second
}
