//go:build windows

package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"sync"
	"time"
)

// The owner-approved C176/C177 cels preserve the identity and native pixel grid.
//
var mimiIdleCatPNG []byte

var mimiIdleButlerPNG []byte

var mimiIdleBlinkPNG []byte

var mimiIdleButlerTiming []byte

const mimiIdleStep = 20 * time.Millisecond

var mimiIdleOnce sync.Once
var mimiIdleData *mimiIdleArt

type mimiIdleButlerCue struct {
	Keys       [][3]int `json:"keys"`
	Indices    []int    `json:"indices"`
	IntervalMS int      `json:"interval_ms"`
}

type mimiIdleCel struct {
	lift int
	bgra []byte
}

type mimiIdlePixel struct {
	at   int
	bgra [4]byte
}

type mimiIdleArt struct {
	cels  [2][]mimiIdleCel
	blink [2][5][]mimiIdlePixel
	cue   []int
}

func mimiIdleTile(img image.Image, col, row int) []byte {
	dst := make([]byte, petSize*petSize*4)
	for y := 0; y < petSize; y++ {
		for x := 0; x < petSize; x++ {
			// Art was authored from a Windows DIB PNG dump. Using the inverse of floor
			// premultiplication restores its original 8-bit edge colours;
			// flooring instead loses a colour step on semi-transparent edges.
			c := color.NRGBAModel.Convert(img.At(col*petSize+x, row*petSize+y)).(color.NRGBA)
			pm := func(v byte) byte { return byte((int(v)*int(c.A) + 254) / 255) }
			j := 4 * (y*petSize + x)
			dst[j], dst[j+1], dst[j+2], dst[j+3] = pm(c.B), pm(c.G), pm(c.R), c.A
		}
	}
	return dst
}

func warmMimiIdleArt() {
	mimiIdleOnce.Do(func() {
		var q mimiIdleButlerCue
		if json.Unmarshal(mimiIdleButlerTiming, &q) != nil || len(q.Indices) != 210 || len(q.Keys) != 10 || q.IntervalMS != 20 {
			return
		}
		for _, i := range q.Indices {
			if i < 0 || i >= len(q.Keys) {
				return
			}
		}
		cat, x := png.Decode(bytes.NewReader(mimiIdleCatPNG))
		butler, y := png.Decode(bytes.NewReader(mimiIdleButlerPNG))
		eyes, z := png.Decode(bytes.NewReader(mimiIdleBlinkPNG))
		if x != nil || y != nil || z != nil || cat.Bounds().Dx() != 5*petSize || cat.Bounds().Dy() < 3*petSize ||
			butler.Bounds().Dx() != 8*petSize || butler.Bounds().Dy() != 2*petSize ||
			eyes.Bounds().Dx() != 5*petSize || eyes.Bounds().Dy() != 2*petSize {
			return
		}
		bank := &mimiIdleArt{cue: q.Indices}
		for h := 0; h <= 2; h++ {
			for k := 0; k < 5; k++ {
				bank.cels[0] = append(bank.cels[0], mimiIdleCel{h, mimiIdleTile(cat, k, h)})
			}
		}
		for i, k := range q.Keys {
			if k[1] < 0 || k[1] > 3 || k[2] != 0 {
				return
			}
			bank.cels[1] = append(bank.cels[1], mimiIdleCel{k[1], mimiIdleTile(butler, i%8, i/8)})
		}
		// Only copy the pixels that change, in head-local coordinates. No layer
		// mask or colour change may reach the hair, star, mouth, or neckline.
		regions := [2]image.Rectangle{image.Rect(87, 150, 107, 156), image.Rect(91, 112, 108, 120)}
		for form := range bank.blink {
			open := mimiIdleTile(eyes, 0, form)
			if !bytes.Equal(open, bank.cels[form][0].bgra) {
				return
			}
			for lid := 1; lid <= 4; lid++ {
				closed := mimiIdleTile(eyes, lid, form)
				for at := 0; at < len(open); at += 4 {
					if bytes.Equal(open[at:at+4], closed[at:at+4]) {
						continue
					}
					col, row := (at/4)%petSize, (at/4)/petSize
					if !image.Pt(col, row).In(regions[form]) || open[at+3] != closed[at+3] {
						return
					}
					px := mimiIdlePixel{at: at}
					copy(px.bgra[:], closed[at:at+4])
					bank.blink[form][lid] = append(bank.blink[form][lid], px)
				}
				if len(bank.blink[form][lid]) == 0 {
					return
				}
			}
		}
		mimiIdleData = bank
	})
}

func mimiIdleForm(girl bool) int {
	if girl {
		return 1
	}
	return 0
}

func mimiIdleBreathCel(form int, elapsed time.Duration) int {
	n := int(max(0, elapsed) / mimiIdleStep)
	if form == 1 {
		if mimiIdleData == nil {
			return 0
		}
		q := mimiIdleData.cue
		return q[n%len(q)]
	}
	// Match the preview's authored exhalation and trailing 0/1/2px head rise.
	f := n % 140
	level, h := 0, 0
	switch {
	case f >= 116:
		level = 0
	case f >= 96:
		level = 1
	case f >= 79:
		level = 2
	case f >= 65:
		level = 3
	case f >= 45:
		level = 4
	case f >= 32:
		level = 3
	case f >= 21:
		level = 2
	case f >= 9:
		level = 1
	}
	if f >= 45 && f < 69 {
		h = 2
	} else if f >= 26 && f < 91 {
		h = 1
	}
	return h*5 + level
}

func (p *mimiDesktopPet) breathSample(now time.Time, blocked bool) int {
	if blocked {
		p.breathSince = time.Time{}
		return -1
	}
	if p.breathSince.IsZero() {
		p.breathSince = now
	}
	return mimiIdleBreathCel(mimiIdleForm(p.spriteGirl), now.Sub(p.breathSince))
}

func mimiPaintIdle(dst []byte, form, cel, lid int) bool {
	b := mimiIdleData
	if b == nil || form < 0 || form > 1 || cel < 0 || cel >= len(b.cels[form]) ||
		lid < 0 || lid >= len(b.blink[form]) || len(dst) != petSize*petSize*4 {
		return false
	}
	base := b.cels[form][cel]
	copy(dst, base.bgra)
	offset := base.lift * petSize * 4
	for _, px := range b.blink[form][lid] {
		at := px.at - offset
		copy(dst[at:at+4], px.bgra[:])
	}
	return true
}

// Uninterrupted idle samples only. A quick action that does not interrupt a
// visible blink can defer a due blink until idle, without starving the cat by
// resetting its countdown after every walk or gesture.
func (c *mimiButlerIdleClock) deferFrame(now time.Time, profile int) {
	if !c.started.IsZero() {
		c.started, c.due = time.Time{}, now.Add(c.wait(now, profile))
	}
}
