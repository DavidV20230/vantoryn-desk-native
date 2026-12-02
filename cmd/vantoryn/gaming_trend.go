package main

import "math"

type gamingTrend struct {
	values  []float64
	network bool // General network measurements only; never a game's RTT.
}

func gamingSampleValid(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}

func (g gamingTrend) stats() (count int, minV, maxV float64, last int) {
	last = -1
	for i, v := range g.values {
		if !gamingSampleValid(v) {
			continue
		}
		if count == 0 || v < minV {
			minV = v
		}
		if count == 0 || v > maxV {
			maxV = v
		}
		count++
		last = i
	}
	return
}

func chooseGamingTrend(fps, general []float64, generalFresh bool) gamingTrend {
	frames, network := gamingTrend{values: fps}, gamingTrend{values: general, network: true}
	fn, _, _, _ := frames.stats()
	nn, _, _, _ := network.stats()
	if shouldDrawGamingNetwork(fn, nn, generalFresh) {
		return network
	}
	return frames
}

func shouldDrawGamingNetwork(fpsCount, sampleCount int, fresh bool) bool {
	return fresh && ((fpsCount == 0 && sampleCount > 0) || (fpsCount == 1 && sampleCount >= 2))
}

// Keep stable samples near the middle and use round labelled grid values.
// Measuring variation never changes the original samples or extrapolates them.
func gamingTrendScale(minV, maxV float64) (float64, float64) {
	middle := minV + (maxV-minV)/2
	spread := max(6, max(middle*.2, maxV-minV))
	start := max(0, middle-spread*.57)
	end := middle + spread*.57
	rawStep := (end - start) / 2
	pow := math.Pow(10, math.Floor(math.Log10(rawStep)))
	step := 10 * pow
	for _, base := range []float64{1, 2, 2.5, 5, 10} {
		if base*pow >= rawStep {
			step = base * pow
			break
		}
	}
	lo := math.Floor(start/step) * step
	if !(lo <= minV && lo+2*step >= maxV) {
		lo = math.Max(0, math.Floor(minV/step)*step)
	}
	hi := lo + 2*step
	if hi < maxV {
		hi = lo + 3*step
	}
	return lo, hi
}

func liveFPSTrendScale(minV, maxV float64) (float64, float64) {
	step := 5.0
	for (maxV-minV)/step > 5 {
		step *= 2
	}
	return math.Max(0, math.Floor((minV-step)/step)*step), math.Ceil((maxV+step)/step) * step
}
func liveFPSTrendPoint(plot pickerRect, i, n int, value, low, high float64) (int, int) {
	return gamingTrendPoint(plot, i, max(n, 90), value, low, high)
}

func gamingTrendPoint(plot pickerRect, i, n int, value, low, high float64) (x, y int) {
	x = plot.X + plot.W - 1
	if n > 1 {
		x = plot.X + i*(plot.W-1)/(n-1)
	}
	y = plot.Y + plot.H - 1 - int(math.Round((value-low)/(high-low)*float64(plot.H-1)))
	return x, max(plot.Y, min(plot.Y+plot.H-1, y))
}
