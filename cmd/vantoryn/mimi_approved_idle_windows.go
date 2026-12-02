//go:build windows

package main

import "time"

// One scheduling clock for the approved four-paw gestures. It never uses the
// original routine bank, never queues catch-up clips, and never changes the
// independent walk timer or the user's last input timestamp.
type mimiApprovedIdleClock struct {
	seeded, blocked, active      bool
	profile                      int
	rng                          uint64
	due                          time.Time
	last                         string
	deck                         [4]uint8
	next, rounds, lastSleepRound int
}

var mimiApprovedIdleIDs = [4]string{"catFoldEar", "catBox", "catLight", "catYarn"}

func (c *mimiApprovedIdleClock) random(n int) int {
	v := c.rng
	if v == 0 {
		v = 0xa0761d6478bd642f
	}
	v ^= v >> 12
	v ^= v << 25
	v ^= v >> 27
	c.rng = v
	return int((v * 0x2545f4914f6cdd1d) % uint64(n))
}

func (c *mimiApprovedIdleClock) wait(profile int, first bool) time.Duration {
	lo, hi := 11, 19
	if first {
		lo, hi = 7, 12
	}
	if profile == mimiPlayful {
		lo, hi = 7, 12
		if first {
			lo, hi = 5, 8
		}
	}
	return time.Duration(lo*1000+c.random((hi-lo)*1000+1)) * time.Millisecond
}

func (c *mimiApprovedIdleClock) selectGesture(profile int) string {
	if c.next == 0 {
		c.deck = [4]uint8{0, 1, 2, 3}
		for i := len(c.deck) - 1; i > 0; i-- {
			j := c.random(i + 1)
			c.deck[i], c.deck[j] = c.deck[j], c.deck[i]
		}
		if c.last == mimiApprovedIdleIDs[c.deck[0]] {
			c.deck[0], c.deck[1] = c.deck[1], c.deck[0]
		}
	}
	id := mimiApprovedIdleIDs[c.deck[c.next]]
	c.next = (c.next + 1) % len(c.deck)
	if c.next == 0 {
		c.rounds++
	}
	// Add an occasional fish play in Playful mode, after a complete shuffled
	// rotation of the four favourites. It cannot displace or repeat one of them.
	if c.next == 0 && profile == mimiPlayful && c.rounds%3 == 0 {
		c.next = len(c.deck) // play the last favourite, then add one fish.
	}
	c.last = id
	return id
}

func (c *mimiApprovedIdleClock) pick(profile int) string {
	if c.next == len(c.deck) {
		c.next = 0
		if profile == mimiPlayful {
			c.last = "catFish"
			return c.last
		}
	}
	return c.selectGesture(profile)
}

func (p *mimiDesktopPet) stopApprovedIdle() {
	c := &p.approvedIdle
	if c.active {
		p.blackAction = ""
		c.active = false
	}
	c.blocked = true
}

// Invoked after walkTick, before the native black-frame resolver. Menu/user
// commands win if chosen on the very tick the idle deadline becomes ready.
func (p *mimiDesktopPet) tickApprovedIdle(now time.Time, pointerNear, occupied bool) {
	c := &p.approvedIdle
	mode := p.presence.profile
	blocked := occupied || !p.showing || p.spriteGirl || p.locked || p.reduce ||
		p.pressed || p.dragging || p.mode != petIdle || p.presence.obscured ||
		p.presence.menu || mode == mimiCalm || !p.clickAt.IsZero()
	if blocked {
		p.stopApprovedIdle()
		return
	}
	if c.active && p.blackAction == "" {
		c.active = false
	}
	if pointerNear {
		// A passive hover suppresses spawning but doesn't cut a clip in half.
		c.blocked = true
		return
	}
	if p.approvedWalkPending != 0 || !p.walk.started.IsZero() || !p.walk.pause.IsZero() ||
		(p.blackAction != "" && !c.active) {
		// A manual routine or a walk should finish with a clear beat before
		// idle comes back, even when its earlier deadline expired mid-walk.
		c.blocked = true
		return
	}
	if p.blackAction != "" {
		return
	}
	bank := mimiApprovedData.Load()
	if bank == nil {
		return
	}
	if !c.seeded {
		c.seeded = true
		c.rng = uint64(now.UnixNano())
		c.profile = mode
	}
	if c.due.IsZero() || c.blocked || c.profile != mode {
		c.due = now.Add(c.wait(mode, true))
		c.blocked = false
		c.profile = mode
		return
	}
	if now.Before(c.due) || (!p.lastInput.IsZero() && now.Sub(p.lastInput) < 4500*time.Millisecond) {
		return
	}
	id := c.pickWithSleep(mode, bank.clips["catSleep"] != nil)
	clip := bank.clips[id]
	if !isMimiApprovedAction(id) || clip == nil {
		c.due = now.Add(c.wait(mode, false))
		return
	}
	c.active = true
	p.blackAction, p.blackActionStart = id, now
	c.due = now.Add(mimiBlackActionDuration(id) + c.wait(mode, false))
}

// Sleep follows a full rotation of the other favourite gestures. It remains
// manually available, but cannot monopolize the ordinary desktop rotation.
func (c *mimiApprovedIdleClock) pickWithSleep(mode int, enabled bool) string {
	if enabled && c.next == 0 && c.rounds > 0 && c.lastSleepRound != c.rounds && c.last != "catSleep" {
		c.lastSleepRound, c.last = c.rounds, "catSleep"
		return c.last
	}
	return c.pick(mode)
}
