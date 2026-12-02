//go:build windows

package main

import (
	"math"
	"time"
)

type mimiPetWalk struct {
	home, from, to   POINT
	after, started   time.Time
	pause, arrived   time.Time
	duration         time.Duration
	turn, legs       int
	manual, approved bool
}

const mimiAutoWalkRadius = 112

func mimiWalkInterval(profile, turn int) time.Duration {
	gap := 66 + turn%3*9
	if profile == mimiPlayful {
		gap = 49 + turn%3*7
	}
	return time.Duration(gap) * time.Second
}

func mimiAutoWalkTarget(pos, anchor POINT, area RECT, turn int, returning bool) (POINT, bool) {
	return mimiAutoWalkTargetSize(pos, anchor, area, turn, returning, petSize)
}
func mimiAutoWalkTargetSize(pos, anchor POINT, area RECT, turn int, returning bool, size int) (POINT, bool) {
	// Autonomous walks live on one horizontal strip on the monitor where
	// Mimi was placed by the user. Return to the same parking spot.
	left := max(int(area.Left)+8, int(anchor.X)-mimiArtCoord(size, mimiAutoWalkRadius))
	right := min(int(area.Right)-size-8, int(anchor.X)+mimiArtCoord(size, mimiAutoWalkRadius))
	if right-left < 26 {
		return pos, false
	}
	x := int(pos.X)
	home := clamp(int(anchor.X), left, right)
	if returning {
		return POINT{int32(home), anchor.Y}, x != home
	}
	delta := mimiArtCoord(size, 79+(turn/2)%3*11)
	if turn/2%2 == 0 {
		delta = -delta
	}
	next := clamp(home+delta, left, right)
	if absMimi(next-x) < 28 {
		next = clamp(home-delta, left, right)
	}
	if absMimi(next-x) < 28 {
		return pos, false
	}
	return POINT{int32(next), anchor.Y}, true
}

func mimiWalkTarget(pos, anchor POINT, area RECT, turn int) (POINT, bool) {
	left := max(int(area.Left)+8, int(anchor.X)-260)
	right := min(int(area.Right)-petSize-8, int(anchor.X)+260)
	if right-left < 27 {
		return pos, false
	}
	x := int(pos.X)
	delta := 146 + (turn/2)%3*29
	dir := -1
	if turn%2 == 1 {
		dir = 1
	}
	next := clamp(x+dir*delta, left, right)
	if absMimi(next-x) < 30 {
		next = clamp(x-dir*delta, left, right)
	}
	if absMimi(next-x) < 30 {
		return pos, false
	}
	return POINT{int32(next), pos.Y}, true
}

func (p *mimiDesktopPet) beginWalk(now time.Time, manual bool) bool {
	if p.spriteGirl || !mimiApprovedWalkReady() || !p.canWalk() {
		return false
	}
	p.stopWalk(now)
	w := &p.walk
	w.legs, w.manual = 2, manual
	if !p.startWalkLeg(now) {
		p.stopWalk(now)
		return false
	}
	if manual {
		p.mode = petIdle
		p.lastInput = now
	}
	return true
}

func (p *mimiDesktopPet) startWalkLeg(now time.Time) bool {
	w := &p.walk
	area := workArea(p.h)
	var to POINT
	var ok bool
	if w.manual {
		if w.legs == 0 {
			to, ok = w.home, w.home.X != p.pos.X
		} else {
			w.home = p.pos
			dir := -1
			if w.turn%2 == 1 {
				dir = 1
			}
			to, ok = mimiBlackExplicitTarget(p.pos, area, dir)
			if !ok {
				to, ok = mimiBlackExplicitTarget(p.pos, area, -dir)
			}
			if to.X-p.pos.X > mimiApprovedWalkDistance {
				to.X = p.pos.X + mimiApprovedWalkDistance
			}
			if p.pos.X-to.X > mimiApprovedWalkDistance {
				to.X = p.pos.X - mimiApprovedWalkDistance
			}
		}
	} else {
		to, ok = mimiAutoWalkTargetSize(p.pos, w.home, area, w.turn, w.legs == 1, p.extent())
	}
	if !ok {
		return false
	}
	w.turn++
	w.legs--
	w.pause = time.Time{}
	w.from, w.to, w.started = p.pos, to, now
	w.approved = !p.spriteGirl && mimiApprovedWalkReady()
	w.duration = mimiApprovedWalkDuration
	return true
}

func (p *mimiDesktopPet) stopWalk(now time.Time) {
	w := &p.walk
	if !w.started.IsZero() {
		p.move(POINT{p.pos.X, w.from.Y})
		w.started = time.Time{}
	}
	w.pause, w.legs = time.Time{}, 0
	w.after = now.Add(mimiWalkInterval(p.presence.profile, w.turn))
}

func mimiWalkPose(from, to POINT, progress float64) (POINT, float64, float64) {
	t := max(0., min(1., progress))
	ease := petSmooth(t)
	envelope := petSmooth(t/.13) * (1 - petSmooth((t-.81)/.19))
	steps := 2 * math.Pi * (4 * t)
	hop := envelope * (1 - math.Cos(steps)) * 1.35
	dir := 1.
	if to.X < from.X {
		dir = -1
	}
	return POINT{int32(math.Round(petBlend(float64(from.X), float64(to.X), ease))), from.Y - int32(math.Round(hop))},
		dir * envelope * (2.6 + .5*math.Sin(steps)), hop * .68
}

func (p *mimiDesktopPet) walkTick(now time.Time, near bool) (float64, float64) {
	w := &p.walk
	active := !w.started.IsZero() || !w.pause.IsZero()
	blocked := p.locked || p.reduce || p.pressed || p.mode != petIdle || !p.clickAt.IsZero() || (near && !w.manual)
	if blocked {
		if active {
			p.stopWalk(now)
		}
		return 0, 0
	}
	if !w.pause.IsZero() {
		if now.Before(w.pause) {
			t := now.Sub(w.arrived).Seconds()
			dir := -1.
			if w.to.X < w.from.X {
				dir = 1
			}
			return dir * 5.5 * petSmooth(t/.32) * (1 - petSmooth((t-.75)/.36)), 0
		}
		if !p.startWalkLeg(now) {
			p.stopWalk(now)
		}
	}
	if w.started.IsZero() && !p.walkOff && p.presence.profile != mimiCalm && !near && p.idle.started.IsZero() && !now.Before(w.after) && now.Sub(p.lastInput) >= 18*time.Second {
		if p.motionChoice == "" && p.blackAction == "" {
			p.beginWalk(now, false)
		}
	}
	if w.started.IsZero() {
		return 0, 0
	}
	elapsed := now.Sub(w.started)
	if elapsed >= w.duration {
		p.pos = w.to // Position is presented atomically with this frame in paint.
		w.started = time.Time{}
		if w.legs > 0 {
			w.arrived = now
			w.pause = now.Add(1200 * time.Millisecond)
		} else {
			p.stopWalk(now)
		}
		return 0, 0
	}
	target, lean, bob := mimiWalkPose(w.from, w.to, float64(elapsed)/float64(w.duration))
	cadence := mimiWalkCadence(float64(elapsed) / float64(w.duration))
	if w.approved && !p.spriteGirl {
		cadence = mimiApprovedWalkCadence(float64(elapsed) / float64(w.duration))
	}
	target.X = w.from.X + int32(math.Round(float64(w.to.X-w.from.X)*cadence))
	target.Y = w.from.Y
	p.pos = target
	return lean, bob
}
