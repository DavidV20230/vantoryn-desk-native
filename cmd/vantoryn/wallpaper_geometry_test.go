package main

import "testing"

func TestUserBackgroundCoversWithoutDistortion(t *testing.T) {
	cases := []struct {
		sw, sh, dw, dh int
		x, y, w, h     int
	}{
		{4000, 1000, 320, 320, 1500, 0, 1000, 1000},
		{1000, 4000, 500, 250, 0, 1750, 1000, 500},
		{1920, 1080, 800, 450, 0, 0, 1920, 1080},
		{1920, 1080, 200, 500, 744, 0, 432, 1080},
		{0, 1200, 200, 300, 0, 0, 0, 0},
	}
	for _, tc := range cases {
		x, y, w, h := cropImageCover(tc.sw, tc.sh, tc.dw, tc.dh)
		if x != tc.x || y != tc.y || w != tc.w || h != tc.h {
			t.Fatalf("%+v crop = (%d,%d,%d,%d)", tc, x, y, w, h)
		}
	}
}

func TestUserBackgroundFitsCompletely(t *testing.T) {
	cases := []struct{ sw, sh, dw, dh, x, y, w, h int }{
		{4000, 1000, 320, 320, 0, 120, 320, 80},
		{1000, 4000, 500, 250, 219, 0, 62, 250},
		{1920, 1080, 800, 450, 0, 0, 800, 450},
		{0, 1200, 200, 300, 0, 0, 0, 0},
	}
	for _, tc := range cases {
		x, y, w, h := fitImageContain(tc.sw, tc.sh, tc.dw, tc.dh)
		if x != tc.x || y != tc.y || w != tc.w || h != tc.h {
			t.Fatalf("%+v fit = (%d,%d,%d,%d)", tc, x, y, w, h)
		}
	}
}
