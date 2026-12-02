package main

import (
	"math"
	"time"
)

type mimiAttention struct {
	at   time.Time
	x, y float64
}

// Idle attention responds only in a small halo. Idle chat, drag, sleep and
// intentional object choreography have priority and let the head settle.
func (g *mimiAttention) follow(now time.Time, dx, dy int, enabled bool) (float64, float64) {
	tx, ty := 0., 0.
	if enabled {
		radius := math.Hypot(float64(dx), float64(dy))
		falloff := 1 - petSmooth((radius-98)/76)
		if math.Abs(float64(dx)) > 12 {
			tx = math.Copysign(petSmooth((math.Abs(float64(dx))-12)/58), float64(dx)) * falloff
		}
		if math.Abs(float64(dy)) > 20 {
			ty = math.Copysign(petSmooth((math.Abs(float64(dy))-20)/60), float64(dy)) * falloff
		}
	}
	elapsed := now.Sub(g.at)
	g.at = now
	f := 1 - math.Exp(-min(.09, max(0., elapsed.Seconds()))/.11)
	g.x = petBlend(g.x, tx, f)
	g.y = petBlend(g.y, ty, f)
	if math.Abs(g.x) < .015 {
		g.x = 0
	}
	if math.Abs(g.y) < .015 {
		g.y = 0
	}
	return g.x, g.y
}

const mimiFacePivot = 86.

// Monotone two-sided projection. The near cheek broadens, the far cheek
// compresses, and the deformation falls away before reaching the collar.
func mimiYawRow(y, turn float64) (axis, left, right float64) {
	face := petSmooth((y-14)/48) * (1 - petSmooth((y-91)/37))
	amount := max(-1., min(1., turn)) * face
	return mimiFacePivot + 10*amount, 1 + .145*amount, 1 - .145*amount
}
func mimiProjectX(x, y, turn float64) float64 {
	axis, left, right := mimiYawRow(y, turn)
	if x < mimiFacePivot {
		return axis + (x-mimiFacePivot)*left
	}
	return axis + (x-mimiFacePivot)*right
}
func mimiAttentionPose(m butlerMotion, elapsed time.Duration, index int) butlerMotion {
	t := elapsed.Seconds()
	bend := func(a, b, c, d float64) float64 { return petSmooth((t-a)/(b-a)) * (1 - petSmooth((t-c)/(d-c))) }
	if index == petLookAround {
		m.yaw += -.93*bend(.08, .44, .75, 1.22) + .93*bend(.96, 1.42, 1.73, 2.23)
		m.blink = max(m.blink, 3.55*bend(.96, 1.08, 1.15, 1.27))
	} else {
		rise := bend(.10, .56, 1.05, 1.66)
		m.yaw += .43 * rise
		m.nod -= 7 * rise
		m.yaw -= .19 * bend(.66, .82, .90, 1.00)
		m.blink = max(m.blink, 2.4*bend(1.15, 1.25, 1.31, 1.46))
	}
	return m
}
