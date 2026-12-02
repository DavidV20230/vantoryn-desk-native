package main

type mimiFaceBlend [4]float64

const (
	faceProud = iota
	facePuzzled
	faceSurprised
	faceRelaxed
)

func mimiExpression(kind int, strength float64) (f mimiFaceBlend) {
	if kind >= 0 && kind < len(f) {
		f[kind] = max(0., min(1., strength))
	}
	return
}
func (f mimiFaceBlend) weight() float64 { return min(1., f[0]+f[1]+f[2]+f[3]) }
func mimiBlendFace(a, b mimiFaceBlend, u float64) (f mimiFaceBlend) {
	for i := range f {
		f[i] = petBlend(a[i], b[i], u)
	}
	return
}

type mimiMuzzleForm struct{ jaw, width, left, right, style float64 }

func mimiMuzzleFor(m butlerMotion) mimiMuzzleForm {
	f := m.face
	jaw := max(1.9*f[faceSurprised], 5.1*m.yawn)
	return mimiMuzzleForm{jaw, 5.8 + 1.6*m.yawn + .65*f[faceSurprised], -1.1*f[faceProud] + .7*f[facePuzzled] - .55*f[faceRelaxed], -2.1*f[faceProud] + .45*f[facePuzzled] - .55*f[faceRelaxed], max(f.weight(), m.yawn)}
}
func drawMimiMuzzle(dst []byte, m butlerMotion, at func(float64, float64) petPoint) {
	k := mimiMuzzleFor(m)
	if k.style < .01 {
		return
	}
	a := int(255 * petSmooth(k.style/.54))
	const x, y = 98., 89.
	// The upper muzzle stays joined to the nose; only the lower jaw opens.
	l, r := at(x-k.width, y+k.left), at(x+k.width, y+k.right)
	mid := at(x, y+.9)
	upper := []petPoint{l}
	upper = petCurve(upper, at(x-3, y+2.3), at(x-1.8, y+1.9), mid)
	upper = petCurve(upper, at(x+1.5, y+2.45), at(x+3.7, y+2.1), r)
	if k.jaw > .045 {
		bottom := append([]petPoint(nil), upper...)
		bottom = petCurve(bottom, at(x+4.2, y+2.1+k.jaw*.8), at(x-3.6, y+2.4+k.jaw), l)
		a2 := int(float64(a) * petSmooth(k.jaw/.72))
		petFillShape(dst, bottom, petPigment{34, 20, 29}, petPigment{61, 30, 44}, a2)
		// A small lower lip accent rather than a pale outline around the cavity.
		lip := []petPoint{at(x-3.4, y+1.8+k.jaw*.57)}
		lip = petCurve(lip, at(x-2, y+2.5+k.jaw*.72), at(x+1.8, y+2.6+k.jaw*.72), at(x+3.2, y+1.8+k.jaw*.58))
		petStroke(dst, lip, .53, petPigment{156, 91, 114}, a2)
	}
	petStroke(dst, upper, .69, petPigment{239, 216, 183}, a)
	petLimb(dst, at(x, 86.7), mid, .54, petCream, a)
}
func drawButlerExpression(dst []byte, m butlerMotion, at func(float64, float64) petPoint) {
	f := m.face
	n := f.weight()
	if n > .01 {
		avg := func(a, b, c, d float64) float64 { return (f[0]*a + f[1]*b + f[2]*c + f[3]*d) / n }
		// One aperture, not a new eye superimposed on an old blinking sprite.
		openness := (1 - petSmooth(m.blink/4)) * (1 - .98*f[faceRelaxed])
		strength := petSmooth(n / .54)
		ink := petPigment{29, 21, 29}
		lime := petPigment{226, 229, 148}
		x0, x1 := 48., 85.
		pupil := avg(68, 73, 65, 66)
		high := petBlend(.65, avg(.62, 5.4, 7.1, .1), n)
		low := petBlend(7.4, avg(4.35, 6.6, 7.6, .55), n)
		opening := petBlend(75.4, avg(72.6, 73.8, 72.7, 75.9), n)
		high, low = high*openness, low*openness
		centerY := opening + .20*(low-high)
		l, r := at(x0, opening-1.45), at(x1, opening+.25)
		eye := []petPoint{l}
		eye = petCurve(eye, at(56, opening-high), at(76, opening-high*.98), r)
		eye = petCurve(eye, at(77, opening+low*.91), at(57, opening+low), l)
		eyeA := int(255 * strength * petSmooth(openness/.24))
		if eyeA > 0 {
			petFillShape(dst, eye, lime, petLime, eyeA)
			pupilH := max(.22, (high+low)*.33)
			petOval(dst, at(pupil, centerY), avg(2.5, 2.35, 2.05, 2.5), pupilH, ink, eyeA)
			petOval(dst, at(pupil-1, centerY-pupilH*.32), .65, min(.7, pupilH*.42), petCream, eyeA*4/5)
		}
		lid := []petPoint{l}
		lid = petCurve(lid, at(57, opening+2.35), at(73, opening+1.85), r)
		petStroke(dst, lid, .91, petLime, int(255*strength*(1-petSmooth(openness/.28))))
		brow := []petPoint{at(51, avg(66.5, 64, 62.3, 68))}
		brow = petCurve(brow, at(58, avg(65, 60.7, 57.6, 67)), at(70, avg(63.5, 61, 60, 67)), at(78, avg(65, 66, 63, 69)))
		petStroke(dst, brow, 1.02, petPigment{161, 109, 132}, int(185*n*(1-.86*f[faceRelaxed])))
	}
	drawMimiMuzzle(dst, m, at)
}
