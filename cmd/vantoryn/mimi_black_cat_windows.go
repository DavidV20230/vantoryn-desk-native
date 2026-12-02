//go:build windows

package main

import (
	"math"
	"sync"
	"time"
)

const mimiBlackStride = 61.0

var mimiBlackActions = []mimiMotionChoice{
	{"catSniff", "低頭嗅嗅", "低头嗅嗅", "Sniff the floor", "床のにおいを嗅ぐ"},
	{"catGroom", "舔爪洗臉", "舔爪洗脸", "Wash face", "顔を洗う"},
	{"catPlay", "伏低撲玩", "伏低扑玩", "Crouch and pounce", "伏せて飛びつく"},
	{"catTurn", "轉身張望", "转身张望", "Turn and look", "振り向く"},
	{"catFish", "叼小魚", "叼小鱼", "Pick up a little fish", "小魚を食べる"},
	{"catFoldEar", "側耳一聽", "侧耳一听", "Fold an ear and listen", "耳を曲げて聞く"},
	{"catLight", "追光點", "追光点", "Follow the light", "光を追う"},
	{"catYarn", "勾毛線球", "勾毛线球", "Hook a ball of yarn", "毛糸玉で遊ぶ"},
	{"catBox", "紙箱偷看", "纸箱偷看", "Peek from a box", "箱からのぞく"},
}

func mimiBlackActionDuration(id string) time.Duration {
	if n := mimiApprovedCount(id); n > 0 && id != "catWalkRight" && id != "catWalkLeft" {
		return time.Duration(n) * time.Second / 60
	}
	switch id {
	case "catSniff":
		return 1600 * time.Millisecond
	case "catGroom":
		return 2300 * time.Millisecond
	case "catPlay":
		return 1800 * time.Millisecond
	default:
		return 0
	}
}

func mimiBlackWalkDuration(from, to POINT) time.Duration {
	return time.Duration(1680+absMimi(int(to.X-from.X))*7) * time.Millisecond
}

// RH → RF → LH → LF at a walk. During stance, the paw's local
// coordinate retreats by exactly the forward window travel. During swing,
// the slow walking cat lifts and places that paw while the others support it.
func mimiBlackPaw(distance, phase float64) (x, lift float64) {
	beat := distance/mimiBlackStride + phase
	beat -= math.Floor(beat)
	const stance = .73
	x = (.365 - beat) * mimiBlackStride
	if beat > stance {
		u := (beat - stance) / (1 - stance)
		x += petSmooth(u) * mimiBlackStride
		lift = 12 * math.Sin(math.Pi*u)
	}
	return x, lift
}

type mimiBlackPose struct {
	direction                                            int
	turn, step, distance, bob                            float64
	dip, reach, wash, lift, tail, blink                  float64
	rearLift, foreAir, hindAir, foreOffset, gather, curl float64
	washOver, lick                                       float64
}

func mimiBlackWalkSprite(dst []byte, progress float64, distance, direction int) bool {
	// These envelope cues fit within the existing lead-in, translated
	// travel and landing. Contact timing in mimiBlackPaw is unchanged.
	travel := mimiWalkCadence(progress) * float64(distance)
	turn := mimiCatTrack(progress, mimiCatCue{0, 0}, mimiCatCue{.045, .06}, mimiCatCue{.175, .84}, mimiCatCue{.25, 1}, mimiCatCue{.77, 1}, mimiCatCue{.86, .82}, mimiCatCue{.96, .07}, mimiCatCue{1, 0})
	step := petSmooth((progress-.16)/.10) * petSmooth((.88-progress)/.10)
	bob := step * (1 - math.Cos(4*math.Pi*travel/mimiBlackStride))
	prep := mimiCatPulse(progress, .025, .065, .08, .19)
	settle := mimiCatPulse(progress, .77, .85, .87, .975)
	tail := math.Sin(2*math.Pi*travel/mimiBlackStride-.4)*.8*step + .36*prep - .42*settle
	return paintMimiBlackPose(dst, mimiBlackPose{direction: direction, turn: turn, step: step, distance: travel, bob: bob, dip: 3.9*prep + 3.7*settle, tail: tail, gather: .34*prep + .40*settle})
}
func mimiBlackActionSprite(dst []byte, id string, elapsed time.Duration) bool {
	duration := mimiBlackActionDuration(id)
	if duration == 0 {
		return false
	}
	t := max(0., min(1., float64(elapsed)/float64(duration)))
	envelope := petSmooth(t/.2) * petSmooth((1-t)/.23)
	k := func(p ...mimiCatCue) float64 { return mimiCatTrack(t, p...) }
	c := func(a, v float64) mimiCatCue { return mimiCatCue{a, v} }
	q := mimiBlackPose{direction: 1, turn: .72 * envelope, tail: envelope * .22 * math.Sin(t*math.Pi*6)}
	switch id {
	case "catSniff":
		q.dip = k(c(0, 0), c(.20, 17), c(.35, 32), c(.44, 32), c(.51, 20), c(.63, 36), c(.73, 36), c(.95, 0))
		q.reach = k(c(0, 0), c(.24, 3), c(.40, 14), c(.50, 4), c(.69, 18), c(.87, 6), c(.97, 0))
		q.blink = mimiCatPulse(t, .35, .40, .42, .49)*.82 + mimiCatPulse(t, .60, .64, .67, .72)*.86
		q.foreOffset = 2.9 * envelope
		q.gather = .28 * envelope
	case "catGroom":
		q.turn = .46 * envelope
		q.dip = 6 * envelope
		q.wash = k(c(0, 0), c(.14, 0), c(.30, .70), c(.44, .70), c(.58, .86), c(.72, .72), c(.91, 0))
		q.washOver = k(c(0, 0), c(.44, 0), c(.58, 1), c(.70, .85), c(.83, 0))
		q.lick = mimiCatPulse(t, .305, .326, .347, .363) + mimiCatPulse(t, .373, .394, .411, .432)
		q.blink = mimiCatPulse(t, .45, .53, .68, .77)
		q.tail += envelope * .32
	case "catPlay":
		q.turn = .97 * envelope
		q.dip = k(c(0, 0), c(.19, 24), c(.31, 31), c(.37, 28), c(.49, 0), c(.59, -2), c(.68, 20), c(.76, 11), c(.95, 0))
		q.reach = k(c(0, 0), c(.23, 2), c(.35, -3), c(.49, 26), c(.63, 26), c(.71, 17), c(.94, 0))
		q.gather = k(c(0, 0), c(.15, .16), c(.36, .9), c(.49, .31), c(.67, .07), c(.76, .20), c(.99, 0))
		q.foreAir = 17 * mimiCatPulse(t, .36, .51, .53, .63)
		q.hindAir = 12 * mimiCatPulse(t, .46, .55, .58, .71)
		q.lift = 12 * mimiCatPulse(t, .39, .53, .56, .69)
		q.tail += envelope * .32
	}
	return paintMimiBlackPose(dst, q)
}

// A single display pixel uses a 2×2 cell throughout; no ghosted overlay,
// warped limbs, floating paw drawings or second character layer.
type mimiCatPixelPoint struct{ x, y int }

type mimiCatRaster struct {
	dst []byte
	dir int
}

const (
	mimiCatInk      = 0x26151e
	mimiCatShadow   = 0x412731
	mimiCatSide     = 0x4e343f
	mimiCatLight    = 0x6a4a57
	mimiCatEdge     = 0x956c7d
	mimiCatPink     = 0xd68d9a
	mimiCatCream    = 0xf6e4c7
	mimiCatBow      = 0xa3aa60
	mimiCatBowLight = 0xd1d47c
)

func (r mimiCatRaster) put(x, y int, c uint32) {
	if r.dir < 0 {
		x = petSize/2 - 1 - x
	}
	x, y = x*2, y*2
	if x < 0 || y < 0 || x+1 >= petSize || y+1 >= petSize {
		return
	}
	for _, k := range [...]int{y*petSize + x, y*petSize + x + 1, (y+1)*petSize + x, (y+1)*petSize + x + 1} {
		o := k * 4
		r.dst[o], r.dst[o+1], r.dst[o+2], r.dst[o+3] = byte(c), byte(c>>8), byte(c>>16), 255
	}
}
func (r mimiCatRaster) poly(c uint32, pts ...mimiCatPixelPoint) {
	minX, maxX, minY, maxY := pts[0].x, pts[0].x, pts[0].y, pts[0].y
	for _, p := range pts[1:] {
		minX, maxX, minY, maxY = min(minX, p.x), max(maxX, p.x), min(minY, p.y), max(maxY, p.y)
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			inside := false
			fx, fy := 2*x+1, 2*y+1
			for i, a := range pts {
				b := pts[(i+1)%len(pts)]
				if (a.y*2 > fy) != (b.y*2 > fy) && fx < 2*a.x+(2*(b.x-a.x)*(fy-2*a.y))/(2*(b.y-a.y)) {
					inside = !inside
				}
			}
			if inside {
				r.put(x, y, c)
			}
		}
	}
}
func (r mimiCatRaster) line(a, b mimiCatPixelPoint, radius int, c uint32) {
	n := max(absMimi(b.x-a.x), absMimi(b.y-a.y))
	for i := 0; i <= n; i++ {
		d := max(1, n)
		x, y := a.x+(b.x-a.x)*i/d, a.y+(b.y-a.y)*i/d
		for yy := -radius; yy <= radius; yy++ {
			for xx := -radius; xx <= radius; xx++ {
				if xx*xx+yy*yy <= radius*radius+1 {
					r.put(x+xx, y+yy, c)
				}
			}
		}
	}
}
func (r mimiCatRaster) paw(hip, knee, foot mimiCatPixelPoint, near bool) {
	fill := uint32(mimiCatShadow)
	toe := uint32(mimiCatLight)
	if near {
		fill, toe = mimiCatSide, mimiCatEdge
	}
	r.line(hip, knee, 3, mimiCatInk)
	r.line(knee, foot, 2, mimiCatInk)
	r.line(hip, knee, 2, fill)
	r.line(knee, foot, 1, fill)
	x, y := foot.x, foot.y
	r.poly(mimiCatInk, mimiCatPixelPoint{x - 3, y - 2}, mimiCatPixelPoint{x + 3, y - 2}, mimiCatPixelPoint{x + 5, y}, mimiCatPixelPoint{x + 4, y + 2}, mimiCatPixelPoint{x - 4, y + 2}, mimiCatPixelPoint{x - 4, y})
	for k := -2; k <= 3; k++ {
		r.put(x+k, y, toe)
	}
	r.put(x+2, y+1, fill)
}

var mimiBlackMaskOnce sync.Once
var mimiBlackHeadMask [petSize * petSize]bool

func mimiPrepareBlackHead(src []byte) {
	mimiBlackMaskOnce.Do(func() {
		// Keep the central connected face; remove disconnected halos from
		// the source around a whisker or ear before projection magnifies them.
		queue := []mimiCatPixelPoint{{110, 140}}
		for i := 0; i < len(queue); i++ {
			p := queue[i]
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					x, y := p.x+dx, p.y+dy
					if x < 60 || x >= 170 || y < 93 || y >= 169 {
						continue
					}
					at := y*petSize + x
					if !mimiBlackHeadMask[at] && src[4*at+3] >= 110 {
						mimiBlackHeadMask[at] = true
						queue = append(queue, mimiCatPixelPoint{x, y})
					}
				}
			}
		}
	})
}
func (r mimiCatRaster) sampleFront(src []byte, x, y, sx, sy int, blink float64) {
	dx := x
	if r.dir < 0 {
		sx = petSize - 1 - sx
		dx = petSize - 1 - x
	}
	if sx < 0 || sy < 0 || sx >= petSize || sy >= petSize || dx < 0 || y < 0 || dx >= petSize || y >= petSize {
		return
	}
	i, j := (sy*petSize+sx)*4, (y*petSize+dx)*4
	if src[i+3] >= 80 && (sy >= 169 || mimiBlackHeadMask[sy*petSize+sx]) {
		copy(r.dst[j:j+4], src[i:i+4])
		if blink > .08 && sx >= 88 && sx <= 104 && sy >= 149 && sy <= 155 {
			a := uint32(src[i+3])
			pixel := func(b, g, red uint32) {
				for k, v := range [...]uint32{b, g, red} {
					r.dst[j+k] = byte((v*a + 127) / 255)
				}
			}
			iris := src[i+1] >= 105 && src[i+2] >= 115 && src[i+1] > src[i]+22
			lidY := 149 + int(math.Round(7*blink))
			if iris && sy < lidY {
				pixel(0x2b, 0x20, 0x32)
			}
			if blink > .83 && sy == 152 && sx >= 91 && sx <= 101 {
				pixel(0x60, 0x76, 0x91)
			}
		}
	}
}

func paintMimiBlackPose(dst []byte, q mimiBlackPose) bool {
	if len(dst) < petSize*petSize*4 {
		return false
	}
	// Canonical portrait remains exactly unchanged at the start/rest.
	// Once a shoulder visibly moves we draw the coordinated 3/4 pose.
	if q.turn <= .001 {
		return paintFourPawCatStage(dst)
	}
	clear(dst[:petSize*petSize*4])
	r := mimiCatRaster{dst, q.direction}
	src := mimiFourPawNeutral()
	bridge := petSmooth(q.turn / .39)
	pt := func(x, y int) mimiCatPixelPoint { return mimiCatPixelPoint{x, y} }
	round := func(x float64) int { return int(math.Round(x)) }
	front := round(11 * q.turn)
	rear := round(14 * q.turn)
	shoulder, hip := 56+front/2-round(q.gather*3), 54-rear/2+round(q.gather*3-q.curl*5)
	floor := 106
	tuck := round(q.bob/2 + q.lift/2)
	upper := 86 + round(7*(1-q.turn)) - tuck
	back := upper - round(q.rearLift) + round(q.curl*6)
	chest := upper + round(q.dip/4)
	// Back line, tail, then far legs; the same joints attach to the torso.
	tail0 := pt(hip-3, back+9)
	tail1 := pt(hip-10+round(5*q.curl), back+8-round(5*q.curl))
	tail2 := pt(hip-15+round(8*q.curl), back+1+round(3*q.tail+6*q.curl))
	tail3 := pt(hip-16+round(q.tail*4+8*q.curl), min(104, back-8+round(5*q.tail+13*q.curl)))
	tail4 := pt(tail3.x+4+round(5*q.curl), min(105, tail3.y-3+round(5*q.curl)))
	for i, v := range []mimiCatPixelPoint{tail1, tail2, tail3, tail4} {
		prev := []mimiCatPixelPoint{tail0, tail1, tail2, tail3}[i]
		r.line(prev, v, 2, mimiCatInk)
		r.line(prev, v, 1, mimiCatSide)
	}
	for i, data := range [...]struct {
		root, y, offset int
		phase           float64
		far             bool
	}{
		{hip, back, 4, .25, true}, {shoulder, chest, 4, 0, true}, {hip, back, -2, .75, false}, {shoulder, chest, 5, .50, false},
	} {
		if i == 2 {
			r.poly(mimiCatInk, pt(hip-9, back-1), pt(hip-3, back-5), pt(shoulder+4, chest-5), pt(shoulder+8, chest), pt(shoulder+6, chest+8), pt(hip-7, back+9), pt(hip-9, back+5))
			r.poly(mimiCatSide, pt(hip-7, back), pt(hip-3, back-3), pt(shoulder+3, chest-3), pt(shoulder+6, chest+1), pt(shoulder+4, chest+6), pt(hip-5, back+7), pt(hip-7, back+4))
			r.line(pt(hip-5, back), pt(shoulder+1, chest-2), 0, mimiCatLight)
			r.line(pt(hip-4, back+6), pt(shoulder+3, chest+5), 0, mimiCatShadow)
		}
		dx, dy := mimiBlackPaw(q.distance, data.phase)
		x := data.root + data.offset + round(dx*q.step/2)
		y := floor - round(dy*q.step/2)
		if data.far {
			y -= 2
		}
		if i == 0 || i == 2 {
			y -= round(q.hindAir / 2)
			x += round(q.gather*5 + 4*q.curl)
		} else {
			y -= round(q.foreAir / 2)
			x += round(q.foreOffset - 3*q.curl)
		}
		if i == 3 && q.wash > .04 {
			continue
		}
		if i == 3 {
			x += round(q.wash*9 + q.reach/2)
			y -= round(q.wash * 18)
		}
		if i == 1 {
			x += round(q.reach / 2)
		}
		// Hock of the rear leg points away from the body; the elbow of
		// the foreleg bends back before the paw swings ahead.
		bend := -3
		if i == 0 || i == 2 {
			bend = -5
		}
		r.paw(pt(data.root, data.y+3), pt((data.root+x)/2+bend, (data.y+y)/2+2), pt(x, y), !data.far)
	}
	hx, hy := 55+front+round(q.reach/4), 77+round(q.dip/2)-tuck
	// Project the original head onto the shoulder, then articulate a true
	// hand-over-face for grooming. Mouth, star, whiskers and eye keep their
	// actual pixel colors and mirrored anatomy.
	if bridge < 1 {
		mimiMorphCatTorso(dst, src, q.direction, q.turn, bridge)
	}
	r.drawTurnHead(src, q)
	collarX, collarY := hx-2, min(98, min(chest+6, hy+11))
	if bridge > .51 {
		r.line(pt(collarX-4, collarY-2), pt(collarX+6, collarY), 1, mimiCatCream)
		r.poly(mimiCatBow, pt(collarX-5, collarY), pt(collarX, collarY+2), pt(collarX+5, collarY), pt(collarX+4, collarY+5), pt(collarX+1, collarY+4), pt(collarX+3, collarY+8), pt(collarX-1, collarY+6), pt(collarX-3, collarY+8), pt(collarX-2, collarY+4), pt(collarX-5, collarY+5))
		r.put(collarX, collarY+3, mimiCatBowLight)
	}
	if q.wash > .04 {
		floorX, floorY := shoulder+5, floor
		pawX := round(petBlend(float64(floorX), float64(hx)+9-8*q.washOver, q.wash))
		pawY := round(petBlend(float64(floorY), float64(hy)+4-16*q.washOver, q.wash))
		if q.lick > .44 {
			r.line(pt(hx+9, hy+7), pt(pawX, pawY-2), 0, mimiCatPink)
		}
		bend := pt(min(floorX+1, pawX-4), min(floor-2, max(chest+6, pawY+5)))
		r.paw(pt(shoulder, chest+3), bend, pt(pawX, pawY), true)
	}
	if q.curl > .06 {
		// The tail is wrapped in front of the tucked feet, with its tip
		// laying against the actual forepaw, not floating on the blanket.
		arc := []mimiCatPixelPoint{{hip - 7, back + 7}, {hip - 9, 102}, {hip - 3, 106}, {hip + 6, 107}, {shoulder + 2, 107 - round(3*q.curl)}}
		for j := 1; j < len(arc); j++ {
			v := arc[j]
			v.x = round(petBlend(float64(arc[0].x), float64(v.x), q.curl))
			v.y = round(petBlend(float64(arc[0].y), float64(v.y), q.curl))
			r.line(arc[j-1], v, 2, mimiCatInk)
			r.line(arc[j-1], v, 1, mimiCatLight)
			arc[j] = v
		}
	}
	return true
}

func (p *mimiDesktopPet) canWalk() bool {
	return p.showing && !p.locked && !p.reduce && !p.pressed && !p.dragging && !p.presence.obscured &&
		(!p.spriteGirl || mimiMotionData.Load() != nil) && p.motionChoice == "" && p.blackAction == "" && p.spriteStarted.IsZero()
}

func mimiBlackExplicitTarget(pos POINT, area RECT, direction int) (POINT, bool) {
	left, right := int(area.Left)+8, int(area.Right)-petSize-8
	if direction == 0 || right-left < 28 {
		return pos, false
	}
	x := int(pos.X)
	next := clamp(x+direction*146, left, right)
	if (next-x)*direction < 28 {
		return pos, false
	}
	return POINT{int32(next), pos.Y}, true
}

func (p *mimiDesktopPet) beginBlackWalk(now time.Time, direction int) bool {
	if p.spriteGirl || !p.canWalk() || !mimiApprovedWalkReady() {
		return false
	}
	to, ok := mimiBlackExplicitTarget(p.pos, workArea(p.h), direction)
	if !ok {
		return false
	}
	p.reactAt(petIdle, now)
	p.walk.approved = true
	if to.X-p.pos.X > mimiApprovedWalkDistance {
		to.X = p.pos.X + mimiApprovedWalkDistance
	}
	if p.pos.X-to.X > mimiApprovedWalkDistance {
		to.X = p.pos.X - mimiApprovedWalkDistance
	}
	p.walk.from, p.walk.to, p.walk.started, p.walk.manual = p.pos, to, now, true
	p.walk.duration = mimiApprovedWalkDuration
	p.lastInput = now
	return true
}

func (p *mimiDesktopPet) triggerBlackAction(id string, now time.Time) bool {
	if p.spriteGirl || p.reduce || p.pressed || p.dragging || !p.showing || p.presence.obscured ||
		!p.spriteStarted.IsZero() || !isMimiApprovedAction(id) {
		return false
	}
	bank := mimiApprovedData.Load()
	if (bank != nil && bank.clips[id] == nil) || (bank == nil && mimiApprovedDone.Load()) {
		return false
	}
	p.clearFullMotion()
	p.reactAt(petIdle, now)
	p.blackAction, p.blackActionStart = id, now
	if bank == nil {
		warmMimiApproved()
		p.blackActionStart = time.Time{}
	}
	return true
}
func (p *mimiDesktopPet) blackFrame(now time.Time, transforming bool) (string, time.Duration, int) {
	if p.spriteGirl || transforming || p.reduce || p.pressed || p.dragging {
		return "", 0, 0
	}
	if !p.walk.started.IsZero() {
		elapsed := max(0, now.Sub(p.walk.started))
		id := "catWalkRight"
		if p.walk.to.X < p.walk.from.X {
			id = "catWalkLeft"
		}
		return id, elapsed, mimiTickIndex(elapsed, 600)
	}
	if id := p.blackAction; id != "" && isMimiApprovedAction(id) {
		if p.blackActionStart.IsZero() {
			if !mimiApprovedDone.Load() && mimiApprovedData.Load() == nil {
				return "", 0, 0
			}
			p.blackActionStart = now
		}
		elapsed := max(0, now.Sub(p.blackActionStart))
		if elapsed < mimiBlackActionDuration(id) {
			return id, elapsed, mimiTickIndex(elapsed, 600)
		}
		p.blackAction = ""
		p.deferIdle(now)
	}
	return "", 0, 0
}
func (p *mimiDesktopPet) paintBlackFrame(id string, at time.Duration) bool {
	return p.paintApprovedCat(id, at)
}
