//go:build windows

package main

import "unsafe"

func paintNewsThumbnail(p *Canvas, bitmap wallBitmap, x, y, w, h int) {
	if bitmap.W < 1 || bitmap.H < 1 || len(bitmap.Pixels) != bitmap.W*bitmap.H*4 {
		return
	}
	p.rounded(x, y, w, h, 6, card)
	dx, dy, dw, dh := fitImageContain(bitmap.W, bitmap.H, w, h)
	info := bitmapInfo{Size: 40, Width: int32(bitmap.W), Height: -int32(bitmap.H), Planes: 1, BitCount: 32}
	pSetStretchBltMode.Call(p.HDC, 3)
	pStretchDIBits.Call(p.HDC, signed(x+dx), signed(y+dy), uintptr(dw), uintptr(dh), 0, 0, uintptr(bitmap.W), uintptr(bitmap.H), uintptr(unsafe.Pointer(&bitmap.Pixels[0])), uintptr(unsafe.Pointer(&info)), 0, SRCCOPY)
}
