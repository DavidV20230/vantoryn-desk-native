package main

func cryptoDeltaLayout(x, y, w, h int, compact bool) pickerRect {
	stripW := min(207, max(154, w*49/100))
	if compact {
		stripW = min(143, max(115, w*49/100))
	}
	return pickerRect{x + w - stripW, y, stripW, h}
}

// Never calculate a fictitious moving average across absent exchange candles.
func cryptoObservedSMA(prices []float64, period int) []float64 {
	out := make([]float64, len(prices))
	if period < 1 {
		return out
	}
	n, sum := 0, 0.0
	for i, v := range prices {
		if !validMarketPrice(v) {
			n, sum = 0, 0
			continue
		}
		n++
		sum += v
		if n > period {
			sum -= prices[i-period]
		}
		if n >= period {
			out[i] = sum / float64(period)
		}
	}
	return out
}
