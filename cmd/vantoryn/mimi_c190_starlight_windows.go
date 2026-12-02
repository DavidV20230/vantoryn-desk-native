//go:build windows

package main

import (
	"bytes"
	"math"
)

func mimiC190Starlight(base []byte, i, total, change int) []byte {
	dst := bytes.Clone(base)
	p := float64(i) / float64(total-1)
	if p < .06 || p > .94 {
		return dst
	}
	gold := [3]byte{123, 208, 255}
	pearl := [3]byte{221, 242, 255}
	mauve := [3]byte{216, 143, 221}
	// Low orbit surrounds the floor, then splits and rises around the reveal.
	for n := 0; n < 36; n++ {
		a := float64(n)*math.Pi/18 + 5*p
		span := petSmooth((p-.06)/.2) * petSmooth((.83-p)/.20)
		if span < float64((n*7)%19+1)/20 {
			continue
		}
		x := 113 + int((59+15*span)*math.Cos(a))
		y := 202 + int(12*math.Sin(a))
		col := gold
		if n%3 == 0 {
			col = mauve
		}
		mimiSwapSpark(dst, x, y, 1, col)
	}
	for band := 0; band < 3; band++ {
		q := (p - .15 - float64(band)*.085) / .48
		if q <= 0 || q >= 1 {
			continue
		}
		for j := 0; j < 10; j++ {
			a := q*math.Pi*1.8 + float64(j)*.08
			dy := int(145*q) + 5*j
			rad := 54 + 13*math.Sin(q*math.Pi) + float64(j)
			x := 113 + int(rad*math.Cos(a))
			y := 208 - dy
			col := gold
			if band == 1 {
				col = mauve
			}
			if j%4 == 0 {
				col = pearl
			}
			mimiSwapSpark(dst, x, y, max(1, 3-j/3), col)
			mimiSwapSpark(dst, 226-x, y-6, max(1, 2-j/4), col)
		}
	}
	// Pet pixels themselves are never rescaled or re-inked by the effect.
	for n := 0; n < 18; n++ {
		q := (float64(i-change) - float64(n%5)*2 + 6) / 41
		if q < 0 || q >= 1 {
			continue
		}
		a := float64(n) * math.Pi / 9
		x := 113 + int((55+48*q)*math.Cos(a))
		y := 115 + int((55+35*q)*math.Sin(a)) - int(17*q)
		col := mauve
		if n%2 == 0 {
			col = pearl
		}
		mimiSwapSpark(dst, x, y, 1+(n%4)/2, col)
	}
	return dst
}
