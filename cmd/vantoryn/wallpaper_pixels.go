package main

import (
	"bytes"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"syscall"
)

// Extracted as pure code to unit-test exact source-pixel retention on Linux.
type wallBitmap struct {
	Pixels []byte
	W, H   int
	mod    int64
}

var cachedWall = map[string]wallBitmap{}

func imagePixels(data []byte, personal bool) (wallBitmap, error) {
	cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil {
		return wallBitmap{}, e
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 48000000 {
		return wallBitmap{}, syscall.EINVAL
	}
	img, _, e := image.Decode(bytes.NewReader(data))
	if e != nil {
		return wallBitmap{}, e
	}
	// Keep the original pixels. Preview 14 silently downsampled every user
	// photo to 1500px with nearest-neighbor sampling, then enlarged it.
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := make([]byte, w*h*4)
	// Precompute shading once. PNG and JPEG decoders expose contiguous pixel
	// storage, so common images avoid millions of image.At interface calls.
	// Retain photo colours. The explicit opacity control already determines
	// how strongly the photo appears against the dark app canvas.
	strength := 100
	_ = personal
	var blue, green, red [256]byte
	for value := 0; value < 256; value++ {
		blue[value] = byte((value*strength + 24*(100-strength)) / 100)
		green[value] = byte((value*strength + 16*(100-strength)) / 100)
		red[value] = byte((value*strength + 12*(100-strength)) / 100)
	}
	write := func(i int, r, g, b byte) {
		out[i], out[i+1], out[i+2] = blue[b], green[g], red[r]
	}
	switch src := img.(type) {
	case *image.NRGBA:
		for y := 0; y < h; y++ {
			row := src.PixOffset(src.Rect.Min.X, src.Rect.Min.Y+y)
			for x := 0; x < w; x++ {
				i := row + x*4
				r, g, b, a := src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3]
				if a != 255 {
					r, g, b = byte(uint16(r)*uint16(a)/255), byte(uint16(g)*uint16(a)/255), byte(uint16(b)*uint16(a)/255)
				}
				write((y*w+x)*4, r, g, b)
			}
		}
	case *image.RGBA:
		for y := 0; y < h; y++ {
			row := src.PixOffset(src.Rect.Min.X, src.Rect.Min.Y+y)
			for x := 0; x < w; x++ {
				i := row + x*4
				write((y*w+x)*4, src.Pix[i], src.Pix[i+1], src.Pix[i+2])
			}
		}
	case *image.YCbCr:
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				c := src.YCbCrAt(src.Rect.Min.X+x, src.Rect.Min.Y+y)
				r, g, b := color.YCbCrToRGB(c.Y, c.Cb, c.Cr)
				write((y*w+x)*4, r, g, b)
			}
		}
	default:
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r, g, b, _ := img.At(img.Bounds().Min.X+x, img.Bounds().Min.Y+y).RGBA()
				write((y*w+x)*4, byte(r>>8), byte(g>>8), byte(b>>8))
			}
		}
	}
	return wallBitmap{Pixels: out, W: w, H: h}, nil
}
