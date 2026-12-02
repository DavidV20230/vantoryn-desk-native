//go:build windows

package main

import (
	"embed"
	"unsafe"
)

var studioArtwork embed.FS

const studioArtPixelBudget = 22 << 20

type studioArtCacheEntry struct {
	bitmap wallBitmap
	access uint64
}

// A size-budgeted LRU keeps all visible gallery plates resident instead of
// throwing away the whole cache every sixth distinct artwork.
var artPixels = map[string]studioArtCacheEntry{}
var artPixelBytes int
var artAccess uint64

func isStudioPixelArt(key string) bool {
	switch key {
	case "pixels", "blockcraft", "paper", "arcade", "orbit", "rain", "shop":
		return true
	default:
		return false
	}
}

func studioSceneVariantName(key string, w, h int, preview bool) string {
	if !preview {
		return key
	}
	if w <= 240 && h <= 152 {
		return key + "-thumb"
	}
	if w <= 480 && h <= 304 {
		return key + "-gallery"
	}
	return key
}

func loadStudioScenePixels(name, key string) (wallBitmap, bool) {
	artAccess++
	if entry, ok := artPixels[name]; ok {
		entry.access = artAccess
		artPixels[name] = entry
		return entry.bitmap, true
	}
	data, err := studioArtwork.ReadFile("sceneart/" + name + ".jpg")
	if err != nil {
		return wallBitmap{}, false
	}
	b, err := imagePixels(data, false)
	if err != nil || b.W <= 0 || b.H <= 0 {
		return wallBitmap{}, false
	}
	applyStudioCameo(&b, key)
	for size := len(b.Pixels); len(artPixels) != 0 && size+artPixelBytes > studioArtPixelBudget; {
		oldest := ""
		access := ^uint64(0)
		for k, e := range artPixels {
			if e.access < access {
				oldest, access = k, e.access
			}
		}
		artPixelBytes -= len(artPixels[oldest].bitmap.Pixels)
		delete(artPixels, oldest)
	}
	if len(b.Pixels) <= studioArtPixelBudget {
		artPixelBytes += len(b.Pixels)
		artPixels[name] = studioArtCacheEntry{bitmap: b, access: artAccess}
	}
	return b, true
}

func drawEncodedStudioScene(p *Canvas, r pickerRect, key string, alpha int) bool {
	// Live backgrounds always sample the actual source, not a gallery asset.
	return drawEncodedStudioSceneVariant(p, r, key, alpha, false)
}

func drawEncodedStudioSceneVariant(p *Canvas, r pickerRect, key string, alpha int, preview bool) bool {
	name := studioSceneVariantName(key, r.W, r.H, preview)
	b, ok := loadStudioScenePixels(name, key)
	if !ok {
		// Missing previews can still use the real source, never an upscaled
		// 240 px picture. Unknown keys fall through to the native editorial art.
		if name == key {
			return false
		}
		b, ok = loadStudioScenePixels(key, key)
		if !ok {
			return false
		}
	}
	pix := b.Pixels
	if alpha < 255 {
		// Top-down JPEG bytes are BGRX; the window's theme is a neutral scrim.
		// This cost is paid only when the native-size scene cache is populated.
		lut := [3][256]byte{}
		for ch := 0; ch < 3; ch++ {
			bg := int((backdrop>>uint((2-ch)*8))&255) * (255 - alpha)
			for i := 0; i < 256; i++ {
				lut[ch][i] = byte((alpha*i + bg + 127) / 255)
			}
		}
		pix = make([]byte, len(b.Pixels))
		for i := 0; i < len(pix); i += 4 {
			pix[i] = lut[0][b.Pixels[i]]
			pix[i+1] = lut[1][b.Pixels[i+1]]
			pix[i+2] = lut[2][b.Pixels[i+2]]
		}
	}
	x, y, dw, dh := fitImageContain(b.W, b.H, r.W, r.H)
	info := bitmapInfo{Size: 40, Width: int32(b.W), Height: -int32(b.H), Planes: 1, BitCount: 32}
	dc, _, _ := pCreateCompatibleDC.Call(p.HDC)
	if dc == 0 {
		return false
	}
	defer pDeleteDC.Call(dc)
	var bits unsafe.Pointer
	bitmap, _, _ := pWallpaperDIB.Call(p.HDC, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return false
	}
	defer pDeleteObject.Call(bitmap)
	if bits == nil {
		return false
	}
	copy(unsafe.Slice((*byte)(bits), len(pix)), pix)
	old, _, _ := pSelectObject.Call(dc, bitmap)
	if old == 0 || old == ^uintptr(0) {
		return false
	}
	defer pSelectObject.Call(dc, old)
	if !isStudioPixelArt(key) {
		pSetStretchBltMode.Call(p.HDC, 4)
		setSceneBrushOrigin.Call(p.HDC, 0, 0, 0)
	} else {
		pSetStretchBltMode.Call(p.HDC, 3)
	}
	result, _, _ := pStretchBlt.Call(p.HDC, signed(r.X+x), signed(r.Y+y), uintptr(dw), uintptr(dh), dc, 0, 0, uintptr(b.W), uintptr(b.H), SRCCOPY)
	return result != 0
}
