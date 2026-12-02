//go:build windows

package main

import (
	"net/netip"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestExistingGameTCPProbeReadOnly(t *testing.T) {
	s := os.Getenv("VANTORYN_CHECK_TCP_PID")
	if s == "" {
		t.Skip("renderer PID required for optional desktop check")
	}
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil || n == 0 {
		t.Fatal("invalid renderer PID")
	}
	var readings []time.Duration
	peers, ok := gameConnectionsVisit(gameGetTCPTable, uint32(n), func(addr netip.AddrPort, row []byte, family int) {
		if !addr.Addr().IsLoopback() && len(readings) < 8 {
			readings = append(readings, existingGameTCPRTT(row, family))
		}
	})
	if !ok {
		t.Fatal("Windows TCP table unavailable")
	}
	t.Logf("%d established peer(s); available kernel RTT values (0 = unavailable): %v", len(peers), readings)
}
