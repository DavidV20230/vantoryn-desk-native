package main

import (
	"crypto/sha256"
	"testing"
)

func TestStudioTrackThemeGeometryDistinctAndBounded(t *testing.T) {
	seen := map[[32]byte]string{}
	for _, v := range studioThemes {
		const w, h = 84, 4
		history := make([]byte, 0, w*h*16)
		unique := map[[32]byte]bool{}
		for _, row := range []int{0, 1} {
			for f := 0; f < 8; f++ {
				var image [w * h]byte
				count := 0
				studioThemeTrack(v.key, w, h, float64(f)/8, row, func(x, y, n, m int) {
					if x < 0 || y < 0 || n < 1 || m < 1 || x+n > w || y+m > h {
						t.Fatal(v.key, x, y, n, m)
					}
					count++
					for yy := y; yy < y+m; yy++ {
						for xx := x; xx < x+n; xx++ {
							image[yy*w+xx] = 1
						}
					}
				})
				if count == 0 || count > 32 {
					t.Fatal(v.key, "missing or excessive rendering", count)
				}
				unique[sha256.Sum256(image[:])] = true
				history = append(history, image[:]...)
			}
		}
		historyKey := sha256.Sum256(history)
		if len(unique) < 3 || seen[historyKey] != "" {
			t.Fatal(v.key, len(unique), seen[historyKey])
		}
		seen[historyKey] = v.key
		for _, w := range []int{4, 7, 10, 15, 30} {
			for h := 1; h <= 4; h++ {
				studioThemeTrack(v.key, w, h, .33, 1, func(x, y, n, m int) {
					if x < 0 || y < 0 || x+n > w || y+m > h {
						t.Fatal(v.key, x, y, n, m)
					}
				})
			}
		}
	}
}

func TestStudioButtonRailsKeepAnimatedPixelsClearOfLabels(t *testing.T) {
	for _, r := range []pickerRect{{4, 19, 15, 12}, {8, 8, 26, 20}, {50, 50, 65, 24}, {10, 5, 140, 36}, {4, 18, 220, 45}} {
		for _, k := range []keyKind{keyTheme, keyClose, keyMarket, keyAdd, keySelect, keyMimi, keyLaunch, keySave, keyWork} {
			for _, style := range studioThemes {
				for _, down := range []bool{true, false} {
					cap := studioCap(style.key, r, true, down, -1)
					top, bottom, label := studioButtonRails(cap, k)
					if label.H <= 0 || intersectComicRect(label, cap) != label || intersectComicRect(top, cap) != top || intersectComicRect(bottom, cap) != bottom || intersectComicRect(label, top).H > 0 || intersectComicRect(label, bottom).H > 0 {
						t.Fatal(style.key, k, r, down, cap, top, bottom, label)
					}
					studioActionTrack(k, top.W, top.H, .56, 1, func(x, y, w, h int) {
						out := pickerRect{top.X + x, top.Y + y, w, h}
						if intersectComicRect(out, top) != out || intersectComicRect(out, label).H > 0 {
							t.Fatal(style.key, k, out)
						}
					})
				}
			}
		}
	}
}

func TestStudioActionSemanticMotionVaries(t *testing.T) {
	seen := map[[32]byte]keyKind{}
	for _, k := range []keyKind{keyTheme, keyClose, keyMarket, keyAdd, keySelect, keyMimi, keyMimiHide, keyLaunch, keySave, keyWork, keyPrev, keyNext, keyReset, keyGame, keyPause, keySound, keyClear} {
		const w, h = 69, 4
		var history [5 * w * h]byte
		for f := 0; f < 5; f++ {
			studioActionTrack(k, w, h, float64(f)/5, 2, func(x, y, n, m int) {
				for yy := y; yy < y+m; yy++ {
					for xx := x; xx < x+n; xx++ {
						history[(f*h+yy)*w+xx] = 1
					}
				}
			})
		}
		sum := sha256.Sum256(history[:])
		if other, ok := seen[sum]; ok {
			t.Errorf("actions %v and %v unexpectedly share their geometry", other, k)
		}
		seen[sum] = k
	}
}
