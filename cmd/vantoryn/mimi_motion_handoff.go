package main

import "time"

const mimiMotionHandoff = 260 * time.Millisecond

// Source pose and prop phase stay paired until the source prop has faded.
// The only paw travels continuously instead of selecting a new prop's position.
func mimiRenderedPaw(m butlerMotion, t float64, lens petPoint) petPoint {
	return petMix(mimiChoosePaw(m, t, lens), m.pawFrom, m.pawBlend)
}
func mimiMotionLens(m butlerMotion) petPoint {
	const sy = 76.
	upper := 1 - petSmooth((sy-77)/57)
	return pp(24+mimiProjectX(113.5, sy, m.yaw)*.99+m.lean*upper, 24+sy*.99+m.nod*upper+m.bob)
}
func mimiTeaGripWeights(t float64) (cup, pot float64) {
	return petSmooth((t-1.94)/.19) * (1 - petSmooth((t-3.89)/.23)), petSmooth((t-.58)/.37) * (1 - petSmooth((t-1.82)/.27))
}
func mimiHandoff(fromPose petPose, from butlerMotion, toPose petPose, to butlerMotion, u float64) (petPose, butlerMotion) {
	if u <= 0 {
		return fromPose, from
	}
	if u >= 1 {
		return toPose, to
	}
	s := petSmooth(u)
	base := mixButler(from, to, s)
	z, prop, f := fromPose, from, 1-petSmooth(u*2)
	if u >= .5 {
		z, prop, f = toPose, to, petSmooth((u-.5)*2)
	}
	base.tea, base.sip, base.page, base.tidy, base.yawn = prop.tea*f, prop.sip*f, prop.page*f, prop.tidy*f, prop.yawn*f
	base.stow, base.pour, base.check, base.glass, base.watch, base.groom = prop.stow*f, prop.pour*f, prop.check*f, prop.glass*f, prop.watch*f, prop.groom*f
	base.pawFrom = petMix(mimiRenderedPaw(from, float64(fromPose.phase)/1024, mimiMotionLens(from)), mimiRenderedPaw(to, float64(toPose.phase)/1024, mimiMotionLens(to)), s)
	base.pawBlend = 1
	if prop.tea > .001 {
		t := float64(z.phase) / 1024
		phase := u
		if u >= .5 {
			phase = 1 - u
		}
		// Finish fading tea before bringing back the note. Keep the cup/teapot geometry paired with the paw.
		base.tea = prop.tea * (1 - petSmooth(phase/.34))
		base.stow = prop.stow * (1 - petSmooth((phase-.34)/.16))
		base.sip, base.pour = prop.sip, prop.pour
		reference := mimiChoosePaw(prop, t, mimiMotionLens(prop))
		base.teaInTransit = true
		base.teaShift = pp(base.pawFrom.x-reference.x, base.pawFrom.y-reference.y)
	}
	z.fx = 0
	z.formAlpha = int(float64(z.formAlpha) * f)
	return z, base
}
