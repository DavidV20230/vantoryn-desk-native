//go:build windows

package main

import "time"

// Only the accepted eyelid shapes are animated here. No gesture/prop/turn
// bank is consulted, so notes, distorted smiles or old walking cannot play.
type mimiButlerIdleClock struct {
	due, started time.Time
	entropy      uint64
}

func (c *mimiButlerIdleClock) restart() { c.due, c.started = time.Time{}, time.Time{} }

func (c *mimiButlerIdleClock) wait(now time.Time, profile int) time.Duration {
	lo, hi := 8, 13
	switch profile {
	case mimiPlayful:
		lo, hi = 3, 6
	case mimiCalm:
		lo, hi = 24, 36
	}
	c.entropy = c.entropy*6364136223846793005 + uint64(now.UnixNano()) + 1442695040888963407
	return time.Duration(lo*1000+int(c.entropy>>32)%((hi-lo)*1000+1)) * time.Millisecond
}

func (c *mimiButlerIdleClock) sample(now time.Time, profile int, blocked bool) int {
	if blocked {
		c.restart()
		return 0
	}
	if c.due.IsZero() {
		c.due = now.Add(c.wait(now, profile))
		return 0
	}
	if now.Before(c.due) {
		return 0
	}
	if c.started.IsZero() {
		// Start at the current frame if the clock advanced while backgrounded.
		c.started = now
	}
	age := now.Sub(c.started)
	if age >= 12*mimiIdleStep {
		c.started, c.due = time.Time{}, now.Add(c.wait(now, profile))
		return 0
	}
	// Exact exposure sequence approved in the C177 preview.
	return [...]int{1, 2, 3, 4, 4, 4, 3, 3, 2, 2, 1, 1}[max(0, age)/mimiIdleStep]
}
