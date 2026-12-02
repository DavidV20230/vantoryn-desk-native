package main

import "testing"

func TestRenderWallpaperPixelsContainsWholeImage(t *testing.T) {
	// A wide source keeps both outside columns; unused rows stay dark.
	b := wallBitmap{W: 4, H: 2, Pixels: make([]byte, 4*2*4)}
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			color := byte(10)
			if x == 0 || x == 3 {
				color = 200
			}
			b.Pixels[(y*4+x)*4] = color
		}
	}
	got := renderWallpaperPixels(b, 2, 2)
	if len(got) != 16 {
		t.Fatalf("rendered pixels: %d", len(got))
	}
	if got[0] != 105 || got[4] != 105 || got[8] != 28 || got[12] != 28 {
		t.Fatalf("wide image was cropped or margins missing: %v", got)
	}
}

func TestRenderWallpaperPixelsUsesDarkAspectMargins(t *testing.T) {
	for _, source := range [][2]int{{2, 4}, {4, 2}} {
		w, h := source[0], source[1]
		pixels := make([]byte, w*h*4)
		for i := 0; i < len(pixels); i += 4 {
			pixels[i], pixels[i+1], pixels[i+2] = 55, 85, 115
		}
		got := renderWallpaperPixels(wallBitmap{W: w, H: h, Pixels: pixels}, 6, 6)
		x0, y0, drawW, drawH := fitImageContain(w, h, 6, 6)
		for y := 0; y < 6; y++ {
			for x := 0; x < 6; x++ {
				i := (y*6 + x) * 4
				inside := x >= x0 && x < x0+drawW && y >= y0 && y < y0+drawH
				if inside && (got[i] != 55 || got[i+1] != 85 || got[i+2] != 115) {
					t.Fatalf("%dx%d image changed at %d,%d: %v", w, h, x, y, got[i:i+3])
				}
				if !inside && (got[i] != 28 || got[i+1] != 10 || got[i+2] != 12) {
					t.Fatalf("%dx%d margin stretched at %d,%d: %v", w, h, x, y, got[i:i+3])
				}
			}
		}
	}
}

func TestRenderWallpaperPixelsUpscalesWithoutChangingSource(t *testing.T) {
	b := wallBitmap{W: 1, H: 1, Pixels: []byte{12, 34, 56, 0}}
	got := renderWallpaperPixels(b, 3, 2)
	if len(got) != 24 || got[0] != 12 || got[1] != 34 || got[2] != 56 || got[20] != 28 {
		t.Fatalf("unexpected upscale: %v", got)
	}
	if b.Pixels[0] != 12 || b.Pixels[1] != 34 {
		t.Fatalf("source was changed: %v", b.Pixels)
	}
}

func TestWallpaperAreaFilterIncludesWholeFootprint(t *testing.T) {
	b := wallBitmap{W: 4, H: 4, Pixels: make([]byte, 4*4*4)}
	for _, pt := range [][2]int{{0, 0}, {3, 0}, {0, 3}, {3, 3}} {
		for ch := 0; ch < 3; ch++ {
			b.Pixels[(pt[1]*b.W+pt[0])*4+ch] = 200
		}
	}
	p := renderWallpaperPixels(b, 1, 1)
	if len(p) != 4 || p[0] != 50 || p[1] != 50 || p[2] != 50 {
		t.Fatalf("area weight dropped outer pixels: %v", p)
	}
}

func TestWallpaperUpsamplingBlendsAroundSourceCenters(t *testing.T) {
	b := wallBitmap{W: 2, H: 1, Pixels: []byte{0, 0, 0, 0, 200, 200, 200, 0}}
	p := renderWallpaperPixels(b, 4, 2)
	for y := 0; y < 2; y++ {
		for x, want := range []byte{0, 50, 150, 200} {
			if got := p[(y*4+x)*4]; got != want {
				t.Fatalf("pixel %d,%d got %d; want %d", x, y, got, want)
			}
		}
	}
}
