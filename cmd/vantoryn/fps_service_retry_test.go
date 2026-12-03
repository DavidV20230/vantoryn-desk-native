package main

import (
	"testing"
	"time"
)

func TestFPSServiceStatusOneRetriesWithCappedBackoffAndNewScope(t *testing.T) {
	now := time.Unix(100, 0)
	var r fpsServiceRetry
	for i, want := range []time.Duration{1, 2, 4, 8, 15, 15, 15} {
		if r.wait(77, 3, now) {
			t.Fatalf("attempt %d never resumed", i)
		}
		r.fail(77, 3, now)
		next := now.Add(want * time.Second)
		if !r.wait(77, 3, next.Add(-time.Millisecond)) || r.wait(77, 3, next) {
			t.Fatalf("attempt %d: expected retry boundary %s", i, next)
		}
		if r.failed(78, 3) || r.failed(77, 4) {
			t.Fatal("failure leaked to another PID or generation")
		}
		now = next
	}
	r.fail(78, 4, now)
	if !r.wait(78, 4, now) || r.wait(78, 4, now.Add(time.Second)) {
		t.Fatal("fresh target inherited previous max retry delay")
	}
}
