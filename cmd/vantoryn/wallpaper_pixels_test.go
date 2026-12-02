package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestUserWallpaperKeepsOriginalPixels(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1640, 740))
	img.Set(1600, 730, color.RGBA{R: 251, G: 96, B: 12, A: 255})
	var dst bytes.Buffer
	if err := png.Encode(&dst, img); err != nil {
		t.Fatal(err)
	}
	out, err := imagePixels(dst.Bytes(), true)
	if err != nil {
		t.Fatal(err)
	}
	if out.W != 1640 || out.H != 740 || len(out.Pixels) != 1640*740*4 {
		t.Fatalf("source photo was silently downsized to %dx%d", out.W, out.H)
	}
	i := (730*out.W + 1600) * 4
	if out.Pixels[i] == 0 && out.Pixels[i+2] == 0 {
		t.Fatalf("pixel not found at original coordinates")
	}
}
