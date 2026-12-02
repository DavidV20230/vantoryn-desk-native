//go:build windows && amd64

package main

import "testing"

func TestServiceFPSMailboxReplacesStaleSample(t *testing.T) {
	events := make(chan pmServiceResult, 1)
	publishLatestServiceFPS(events, pmServiceResult{epoch: 1})
	publishLatestServiceFPS(events, pmServiceResult{epoch: 2, frameQPC: 42, data: fpsSnapshot{Active: true, FPS: 60, Frames: 60}})
	got := <-events
	if got.epoch != 2 || !got.data.Active || got.data.FPS != 60 {
		t.Fatalf("stale capture sample was delivered: %+v", got)
	}
}
