//go:build windows

package main

import (
	"bytes"
	"image/png"
	"sync"
	"time"
)

// Source: approved C170 pose study, 5 hand-drawn cels per form.
// Neutral/transform/walk artwork is not part of this bank.
//
var mimiPickupPNG []byte

var mimiPickupOnce sync.Once
var mimiPickupCels [2][5][]byte

func warmMimiPickup() {
	mimiPickupOnce.Do(func() {
		img, err := png.Decode(bytes.NewReader(mimiPickupPNG))
		if err != nil || img.Bounds().Dx() != 5*petSize || img.Bounds().Dy() != 2*petSize {
			return
		}
		for form := range mimiPickupCels {
			for pose := range mimiPickupCels[form] {
				dst := make([]byte, petSize*petSize*4)
				for y := 0; y < petSize; y++ {
					for x := 0; x < petSize; x++ {
						r, g, b, a := img.At(x+pose*petSize, y+form*petSize).RGBA()
						j := 4 * (y*petSize + x)
						dst[j], dst[j+1], dst[j+2], dst[j+3] = byte(b>>8), byte(g>>8), byte(r>>8), byte(a>>8)
					}
				}
				mimiPickupCels[form][pose] = dst
			}
		}
	})
}

func mimiPickupPose(now, held, released time.Time, dragging, reduce bool) int {
	if reduce {
		return -1
	}
	if dragging && !held.IsZero() {
		if now.Sub(held) < 105*time.Millisecond {
			return 0
		}
		return 1
	}
	if !released.IsZero() {
		switch age := now.Sub(released); {
		case age < 60*time.Millisecond:
			return 2
		case age < 149*time.Millisecond:
			return 3
		case age < 248*time.Millisecond:
			return 4
		}
	}
	return -1
}

func mimiPaintPickup(dst []byte, girl bool, pose int) bool {
	if pose < 0 || pose >= 5 {
		return false
	}
	form := 0
	if girl {
		form = 1
	}
	src := mimiPickupCels[form][pose]
	return len(src) == petSize*petSize*4 && copy(dst, src) == len(src)
}
