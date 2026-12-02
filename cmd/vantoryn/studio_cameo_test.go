//go:build windows

package main

import "testing"

func TestCameosForEveryPreset(t *testing.T) {
	for _, v := range studioThemes {
		for _, size := range [][2]int{{960, 608}, {240, 152}} {
			b := wallBitmap{W: size[0], H: size[1], Pixels: make([]byte, size[0]*size[1]*4)}
			applyStudioCameo(&b, v.backdrop)
			count := 0
			for i := 0; i < len(b.Pixels); i += 4 {
				if b.Pixels[i] != 0 {
					count++
				}
			}
			if count < 15 || count > size[0]*size[1]/160 {
				t.Fatalf("%s %v: %d cameo pixels", v.backdrop, size, count)
			}
		}
	}
}
