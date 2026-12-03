package main

import "time"

// Retry delays are limited to 15 seconds for a selected target. A PID or
// capture generation change starts a new session; explicit retry may bypass
// the wait. Merely reopening a session does not erase a past failure.
type fpsServiceRetry struct {
	pid        uint32
	generation uint64
	failures   uint8
	next       time.Time
}

func (r *fpsServiceRetry) fail(pid uint32, generation uint64, now time.Time) {
	if !r.failed(pid, generation) {
		*r = fpsServiceRetry{pid: pid, generation: generation}
	}
	if r.failures < 5 {
		r.failures++
	}
	delay := min(15*time.Second, time.Second<<(r.failures-1))
	r.next = now.Add(delay)
}

func (r fpsServiceRetry) failed(pid uint32, generation uint64) bool {
	return pid != 0 && r.pid == pid && r.generation == generation && r.failures != 0
}

func (r fpsServiceRetry) wait(pid uint32, generation uint64, now time.Time) bool {
	return r.failed(pid, generation) && now.Before(r.next)
}
