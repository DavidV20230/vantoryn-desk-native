//go:build windows

package main

import (
	"testing"
	"time"
)

func TestNetworkReportAlwaysKeepsNamedFallback(t *testing.T) {
	a := &Application{sys: systemMetrics{NetworkMs: 24, NetworkAt: time.Now()}}
	if got := a.gameNetworkNote(); got != "一般網路延遲 · 24 ms · 1.1.1.1" {
		t.Fatalf("missing named general network fallback: %s", got)
	}
}

