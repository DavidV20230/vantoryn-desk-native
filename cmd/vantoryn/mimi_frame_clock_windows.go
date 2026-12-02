//go:build windows

package main

import (
	"sync/atomic"
	"time"
)

const (
	mimiFrameMessage   = 0x8248 // WM_APP + 0x248; confined to the picker and Mimi HWNDs.
	mimiAnimationFrame = time.Second / 60
	mimiSuspendedFrame = 220 * time.Millisecond
)

// Go 1.23 Windows timers have sub-millisecond resolution on modern Windows.
// Post a single wake-up to the creating UI thread, not one item per elapsed
// frame. Paint from the current clock so a stalled app cannot replay old poses.
type mimiFrameClock struct {
	pending    atomic.Bool
	interval   atomic.Int64
	update     chan struct{}
	quit, done chan struct{}
	serial     uintptr
}

var mimiFrameSerial atomic.Uint64

func newMimiFrameClock(hwnd uintptr, span time.Duration) *mimiFrameClock {
	if hwnd == 0 {
		return nil
	}
	c := &mimiFrameClock{update: make(chan struct{}, 1), quit: make(chan struct{}), done: make(chan struct{}), serial: uintptr(mimiFrameSerial.Add(1))}
	c.interval.Store(int64(span))
	go c.run(hwnd)
	return c
}
func mimiNextFrame(deadline, now time.Time, span time.Duration) time.Time {
	if now.Before(deadline) {
		return deadline
	}
	// Keep phase without running a burst of catch-up frames.
	return deadline.Add((now.Sub(deadline)/span + 1) * span)
}
func (c *mimiFrameClock) run(hwnd uintptr) {
	defer close(c.done)
	span := time.Duration(c.interval.Load())
	deadline := time.Now().Add(span)
	t := time.NewTimer(span)
	defer t.Stop()
	for {
		select {
		case <-c.quit:
			return
		case <-c.update:
			span = time.Duration(c.interval.Load())
			deadline = time.Now().Add(span)
		case <-t.C:
			if c.pending.CompareAndSwap(false, true) {
				if ok, _, _ := pPostMessage.Call(hwnd, mimiFrameMessage, c.serial, 0); ok == 0 {
					c.pending.Store(false)
				}
			}
			deadline = mimiNextFrame(deadline, time.Now(), span)
		}
		t.Reset(max(100*time.Microsecond, time.Until(deadline)))
	}
}
func (c *mimiFrameClock) set(span time.Duration) {
	if c == nil || c.interval.Swap(int64(span)) == int64(span) {
		return
	}
	select {
	case c.update <- struct{}{}:
	default:
	}
}
func (c *mimiFrameClock) consume(serial uintptr) bool {
	if c == nil || c.serial != serial {
		return false
	}
	c.pending.Store(false)
	return true
}
func stopMimiFrameClock(c **mimiFrameClock) {
	if old := *c; old != nil {
		*c = nil
		close(old.quit)
		<-old.done
	}
}
