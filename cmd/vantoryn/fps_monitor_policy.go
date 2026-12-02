package main

import "time"

const (
	fpsMonitorAcquireDelay = 450 * time.Millisecond
	fpsMonitorDropDelay    = 700 * time.Millisecond
)

type fpsMonitorSelection struct {
	monitor      uintptr
	pendingPID   uint32
	pendingSince time.Time
}

// A widget leaving the selected display invalidates that scope immediately.
// Changing which window is frontmost on the same display must settle first.
func (s *fpsMonitorSelection) move(monitor uintptr) bool {
	if s.monitor == monitor {
		return false
	}
	*s = fpsMonitorSelection{monitor: monitor}
	return true
}

func (s *fpsMonitorSelection) settle(current, candidate uint32, now time.Time) bool {
	if current == candidate {
		s.pendingSince = time.Time{}
		return false
	}
	if s.pendingSince.IsZero() || s.pendingPID != candidate {
		s.pendingPID, s.pendingSince = candidate, now
		return false
	}
	delay := fpsMonitorAcquireDelay
	if candidate == 0 {
		delay = fpsMonitorDropDelay
	}
	if now.Sub(s.pendingSince) < delay {
		return false
	}
	s.pendingSince = time.Time{}
	return true
}

// The caller supplies candidates in native Z order, verifying visibility,
// eligibility, and monitor before resolving a process suitable for capture.
func pickFPSMonitorWindow[T any](foreground uintptr, next func() uintptr, candidate func(uintptr) (T, bool)) (T, bool) {
	if foreground != 0 {
		if target, ok := candidate(foreground); ok {
			return target, true
		}
	}
	for {
		hwnd := next()
		if hwnd == 0 {
			var zero T
			return zero, false
		}
		if hwnd != foreground {
			if target, ok := candidate(hwnd); ok {
				return target, true
			}
		}
	}
}
