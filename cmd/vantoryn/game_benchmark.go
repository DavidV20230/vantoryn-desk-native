package main

import (
	"math"
	"sort"
	"time"
)

const benchDuration = 20 * time.Second
const benchMaxSamples = 52000
const benchMinSamples = 200

type benchScore struct {
	frames         int
	avg, low1, p95 float64
}

type benchSeries struct {
	freq, first, last uint64
	ms                []float64
}

// Retain only unseen adjacent frame pairs. A new window that no longer
// overlaps the preceding frame cannot prove that no sample was dropped.
func (s *benchSeries) record(qpc []uint64, cutoff, freq uint64) (complete, continuous bool) {
	if freq == 0 || freq > 1<<40 || s.freq != 0 && freq != s.freq {
		return false, false
	}
	s.freq = freq
	if len(qpc) == 0 {
		return false, true
	}
	i := 0
	if s.last != 0 {
		i = sort.Search(len(qpc), func(i int) bool { return qpc[i] >= s.last })
		if i == len(qpc) {
			return false, true // all older frames
		}
		if qpc[i] != s.last {
			return false, false
		}
	} else {
		i = sort.Search(len(qpc), func(i int) bool { return qpc[i] >= cutoff })
		if i == len(qpc) {
			return false, true
		}
		s.first, s.last = qpc[i], qpc[i]
	}
	const sec = uint64(benchDuration / time.Second)
	for i++; i < len(qpc); i++ {
		if qpc[i] <= s.last {
			continue
		}
		if len(s.ms) >= benchMaxSamples {
			return false, false
		}
		s.ms = append(s.ms, 1000*float64(qpc[i]-s.last)/float64(freq))
		s.last = qpc[i]
		if s.last-s.first >= sec*freq {
			return true, true
		}
	}
	return false, true
}

func (s *benchSeries) elapsedMS() int {
	if s.freq == 0 || s.first == 0 {
		return 0
	}
	return int(1000 * (s.last - s.first) / s.freq)
}

func (s *benchSeries) score() benchScore {
	if len(s.ms) < benchMinSamples {
		return benchScore{}
	}
	var sum float64
	sorted := append([]float64(nil), s.ms...)
	for _, v := range sorted {
		sum += v
	}
	sort.Float64s(sorted)
	lowN := (len(sorted) + 99) / 100
	var low float64
	for _, v := range sorted[len(sorted)-lowN:] {
		low += v
	}
	return benchScore{len(sorted), 1000 * float64(len(sorted)) / sum, 1000 * float64(lowN) / low, sorted[int(math.Ceil(.95*float64(len(sorted))))-1]}
}
