package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/market"
	"testing"
)

func TestMarketFooterEveryControlMatchesItsPaintedArea(t *testing.T) {
	for _, crypto := range []bool{false, true} {
		minimum := 500
		if crypto {
			minimum = 350
		}
		for w := minimum; w <= 1000; w++ {
			controls := marketFooter(crypto, w, 600)
			if len(controls.ranges) != len(market.RangeOrder) && !controls.cycle {
				t.Fatal(w)
			}
			for i, r := range controls.ranges {
				if r.X+r.W >= controls.refresh.X {
					t.Fatalf("refresh overlap at %d", w)
				}
				actual, ok := controls.selectRange(r.X+r.W-1, r.Y+r.H-1, "1S")
				want := market.RangeOrder[i]
				if controls.cycle {
					want = market.RangeOrder[1]
				}
				if !ok || actual != want {
					t.Fatalf("unreachable %s at %d", want, w)
				}
			}
		}
	}
}
func TestStationaryControllerDoesNotPassMovementCheck(t *testing.T) {
	axes := [4]int16{1000, -200, 32700, -32400}
	check := beginControllerCheck(axes, 1)
	check.observe(axes, 1)
	if check.left || check.right || check.button {
		t.Fatal("stationary input counted as a gesture")
	}
	axes[2] = 0
	check.observe(axes, 0)
	if !check.right || check.left || check.button {
		t.Fatal("right axis movement was misidentified")
	}
	axes[0] = -18000
	check.observe(axes, 2)
	if !check.left || !check.right || !check.button {
		t.Fatal("missing gesture")
	}
}
