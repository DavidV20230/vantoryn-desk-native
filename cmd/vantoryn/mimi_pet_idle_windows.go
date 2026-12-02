//go:build windows

package main

import "time"

type mimiPetIdleCycle struct {
	next, started                       time.Time
	index, manualIndex, expressionIndex int
}

func (p *mimiDesktopPet) deferIdle(now time.Time) {
	p.idle.started = time.Time{}
	p.idle.next = now.Add(3 * time.Second)
}

func (p *mimiDesktopPet) idleTick(now time.Time, near bool, z petPose, base butlerMotion) (petPose, butlerMotion) {
	q := &p.idle
	bank := mimiMotionData.Load()
	var native *mimiMotionClip
	if bank != nil {
		native = bank.clips[mimiIdleClip(q.index, p.spriteGirl)]
	}
	if native != nil && !q.started.IsZero() {
		near = false
	}
	if p.pressed || p.reduce || p.mode != petIdle || near || !p.walk.started.IsZero() || !p.walk.pause.IsZero() || !p.clickAt.IsZero() {
		if !q.started.IsZero() {
			// Hover and focus can interrupt an idle clip without teleporting a paw.
			if p.ready && p.mode == petIdle && !p.reduce {
				p.transition, p.transitionPose, p.changingAt = p.shownMotion, p.last, now
			}
			p.deferIdle(now)
		}
		return z, base
	}
	if q.started.IsZero() {
		if now.Before(q.next) {
			return z, base
		}
		q.started = now
	}
	elapsed := now.Sub(q.started)
	duration := 1600 * time.Millisecond
	if q.index%4 == 0 {
		duration = petActionLength(petLookAround)
	}
	if action := mimiExtraIdle(q.index, p.presence.profile); action >= 0 {
		duration = petActionLength(action)
	}
	if native != nil {
		duration = mimiClipDuration(native)
	}
	if elapsed >= duration {
		q.index++
		q.started = time.Time{}
		q.next = now.Add(mimiIdleGap(q.index, p.presence.profile))
		return z, base
	}
	if action := mimiExtraIdle(q.index, p.presence.profile); action >= 0 {
		z = mimiDesktopPose(now.Sub(p.start), elapsed, action, 0, 0, true)
		return z, butlerPose(z)
	}
	if q.index%4 == 0 {
		return z, mimiIdleMotion(base, z, elapsed, q.index)
	}
	z = mimiIdlePose(z, elapsed, q.index)
	return z, butlerPose(z)
}

func mimiIdleGap(index, profile int) time.Duration {
	if profile == mimiPlayful {
		return time.Duration(2100+index%3*400) * time.Millisecond
	}
	return time.Duration(2900+index%4*550) * time.Millisecond
}

func mimiIdleClip(index int, girl bool) string {
	if girl {
		clips := [...]string{"look", "idle", "listen", "think", "yes", "idle"}
		return clips[index%len(clips)]
	}
	clips := [...]string{"catIdle", "catPerk", "catIdle", "catStretch"}
	return clips[index%len(clips)]
}

func mimiExtraIdle(index, profile int) int {
	if profile == mimiPlayful {
		routines := [...]int{-1, -1, -1, -1, petTea, petWatch, petStretch, petChecklist, petEarGroom, petSlowBlink, petButlerBow, petListen, petInspectNote, petConfirmNote}
		return routines[index%len(routines)]
	}
	return -1
}

func mimiIdleMotion(base butlerMotion, z petPose, elapsed time.Duration, index int) butlerMotion {
	if index%4 == 0 {
		return mimiAttentionPose(base, elapsed, petLookAround)
	}
	return butlerPose(mimiIdlePose(z, elapsed, index))
}

func mimiIdlePose(z petPose, elapsed time.Duration, index int) petPose {
	t := elapsed.Seconds()
	z.phase = int(t * 1024)
	z.formAlpha = 255
	z.form = []int{petIdle, petNotebook, petYawnButler, petTidy}[index%4]
	return z
}
