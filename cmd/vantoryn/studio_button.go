package main

import (
	"math"
	"time"
)

type studioTempo struct{ hover, release time.Duration }

func studioTiming(key string) studioTempo {
	h, r := 135, 280
	switch key {
	case "blockcraft":
		h, r = 125, 315
	case "music":
		h, r = 165, 355
	case "shop":
		h, r = 180, 430
	case "rain":
		h, r = 250, 500
	case "pageflip":
		h, r = 155, 435
	case "ending":
		h, r = 275, 520
	case "arcade":
		h, r = 95, 260
	case "prism":
		h, r = 245, 560
	case "tea":
		h, r = 205, 480
	case "ticket":
		h, r = 120, 425
	case "tankobon":
		h, r = 100, 370
	case "manga":
		h, r = 230, 465
	case "neon":
		h, r = 260, 460
	case "linen":
		h, r = 145, 220
	case "mochi":
		h, r = 190, 545
	case "pixel":
		h, r = 145, 405
	case "ink":
		h, r = 170, 340
	case "sakura":
		h, r = 210, 540
	case "mecha":
		h, r = 195, 390
	case "print":
		h, r = 240, 375
	}
	return studioTempo{time.Duration(h) * time.Millisecond, time.Duration(r) * time.Millisecond}
}

func studioEase(t float64) float64 {
	t = max(0, min(1, t))
	return t * t * (3 - 2*t)
}

// The hit box stays put. Only the button cap changes shape or moves,
// within the original bounds, so rapid clicks never chase the animation.
func studioCap(key string, r pickerRect, hot, held bool, release float64) pickerRect {
	x, y, w, h := r.X, r.Y, r.W, r.H
	d := min(4, max(1, h/7))
	c := pickerRect{x + 1, y + 1, w - 4, h - d - 2}
	if held {
		switch key {
		case "arcade":
			c.Y += d
			c.H -= max(1, d/2)
			c.X++
		case "pageflip":
			c.X += d
			c.Y += max(1, d/2)
			c.W -= d
		case "ending":
			c.Y++
			c.X++
			c.W -= 2
			c.H--
		case "tankobon":
			c.X++
			c.Y += d
			c.W -= 2
		case "prism":
			c.X += 2
			c.Y++
			c.W -= 3
		case "tea":
			c.Y += max(1, d/2)
		case "ticket":
			c.Y += d
			c.H -= 1
		case "manga":
			c.X++
			c.W -= 2
			c.Y += max(1, d/2)
		case "print":
			c.X += min(3, d)
			c.Y += d
			c.W -= min(2, d)
		case "neon":
			c.X += 2
			c.Y += 2
			c.W -= 3
			c.H -= 2
		case "linen":
			c.Y++
			c.H--
		case "mochi":
			c.X--
			c.W += 2
			c.Y += d
			c.H -= d
		case "pixel":
			c.Y += d
			c.H -= max(1, d/2)
		case "sakura":
			c.X += 2
			c.Y += max(1, d/2)
			c.W -= 2
		case "mecha":
			c.X += 2
			c.Y += 2
			c.W -= 4
		default:
			c.Y += d
		}
	} else if release >= 0 {
		down := studioCap(key, r, hot, true, -1)
		step := 1 - studioEase(release/.62)
		lerp := func(before, after int) int {
			return before + int(math.Round(float64(after-before)*step))
		}
		c.X, c.Y, c.W, c.H = lerp(c.X, down.X), lerp(c.Y, down.Y), lerp(c.W, down.W), lerp(c.H, down.H)
		if key == "mochi" {
			m := int(math.Round(3 * math.Sin(3.8*math.Pi*release) * (1 - release)))
			c.Y -= m / 2
			c.H += m
			c.X += m / 2
			c.W -= m
		}

	} else if hot && key == "mochi" {
		c.Y--
		c.H++
	}
	l := max(x, c.X)
	t := max(y, c.Y)
	return pickerRect{l, t, max(1, min(x+w-1, c.X+c.W)-l), max(1, min(y+h-1, c.Y+c.H)-t)}
}
