//go:build windows

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"unsafe"
)

type bitmapInfo struct {
	Size                  uint32
	Width, Height         int32
	Planes, BitCount      uint16
	Compression           uint32
	ImageSize             uint32
	XPels, YPels          int32
	ClrUsed, ClrImportant uint32
}

var originalBrandPNG []byte
var brandPixels []byte
var brandW, brandH int

func initBrand() {
	img, err := png.Decode(bytes.NewReader(originalBrandPNG))
	if err != nil {
		return
	}
	bounds := visibleBrandBounds(img)
	brandW, brandH = bounds.Dx(), bounds.Dy()
	brandPixels = make([]byte, brandW*brandH*4)
	for y := 0; y < brandH; y++ {
		for x := 0; x < brandW; x++ {
			c := color.NRGBAModel.Convert(img.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA)
			i := (y*brandW + x) * 4
			brandPixels[i] = c.B
			brandPixels[i+1] = c.G
			brandPixels[i+2] = c.R
			brandPixels[i+3] = c.A
		}
	}
}
func visibleBrandBounds(img image.Image) image.Rectangle {
	b := img.Bounds()
	s := image.Rectangle{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a >= 8192 {
				s = s.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if s.Empty() {
		return b
	}
	return s
}

var brandRender []byte
var brandRenderBase uintptr

func drawBrandIcon(p *Canvas, x, y, w, h int) {
	if len(brandPixels) == 0 {
		initBrand()
	}
	if len(brandPixels) == 0 {
		return
	}
	dx, dy, w, h := fitImageContain(brandW, brandH, w, h)
	x += dx
	y += dy
	if len(brandRender) == 0 || brandRenderBase != comicBase {
		brandRenderBase = comicBase
		brandRender = append(brandRender[:0], brandPixels...)
		draw := brandRender
		for i := 0; i < len(draw); i += 4 {
			a := int(draw[i+3])
			c := comicBase
			for j := 0; j < 3; j++ {
				draw[i+j] = byte((int(draw[i+j])*a + int(c>>uint((2-j)*8)&255)*(255-a)) / 255)
			}
		}
	}
	draw := brandRender
	bmi := bitmapInfo{Size: 40, Width: int32(brandW), Height: -int32(brandH), Planes: 1, BitCount: 32}
	pStretchDIBits.Call(p.HDC, signed(x), signed(y), uintptr(w), uintptr(h), 0, 0, uintptr(brandW), uintptr(brandH), uintptr(unsafe.Pointer(&draw[0])), uintptr(unsafe.Pointer(&bmi)), 0, SRCCOPY)
	runtime.KeepAlive(draw)
}
