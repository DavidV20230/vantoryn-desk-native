package main

type wallpaperSamplingSpan struct {
	first, last                                    int
	firstWeight, interiorWeight, lastWeight, total int
}

// wallpaperAxis builds a true area filter when reducing, and center-aligned
// linear interpolation when enlarging. Weights are integer source fractions.
func wallpaperAxis(src, dst int) []wallpaperSamplingSpan {
	spans := make([]wallpaperSamplingSpan, dst)
	for i := range spans {
		if src > dst {
			start, end := i*src, (i+1)*src
			first, last := start/dst, (end-1)/dst
			if first == last {
				spans[i] = wallpaperSamplingSpan{first: first, last: first, firstWeight: 1, total: 1}
			} else {
				spans[i] = wallpaperSamplingSpan{first: first, last: last, firstWeight: (first+1)*dst - start, interiorWeight: dst, lastWeight: end - last*dst, total: src}
			}
			continue
		}
		denom := dst * 2
		center := (2*i+1)*src - dst
		if center <= 0 || src == 1 {
			spans[i] = wallpaperSamplingSpan{firstWeight: 1, total: 1}
		} else {
			first, remainder := center/denom, center%denom
			if remainder == 0 || first >= src-1 {
				first = min(src-1, first)
				spans[i] = wallpaperSamplingSpan{first: first, last: first, firstWeight: 1, total: 1}
			} else {
				spans[i] = wallpaperSamplingSpan{first: first, last: first + 1, firstWeight: denom - remainder, lastWeight: remainder, total: denom}
			}
		}
	}
	return spans
}

// renderWallpaperPixels fits the whole image without stretching the margins.
// Two separable passes preserve fine detail when reducing a high-resolution
// photo, and avoid false square blocks when the source must be enlarged.
func renderWallpaperPixels(b wallBitmap, width, height int) []byte {
	const maxPixels = 20_000_000
	if b.W <= 0 || b.H <= 0 || width <= 0 || height <= 0 || width > 32768 || height > 32768 ||
		int64(b.W)*int64(b.H) > 48_000_000 || int64(width)*int64(height) > maxPixels ||
		len(b.Pixels) != b.W*b.H*4 {
		return nil
	}
	x0, y0, drawW, drawH := fitImageContain(b.W, b.H, width, height)
	if drawW <= 0 || drawH <= 0 {
		return nil
	}
	out := make([]byte, width*height*4)
	for i := 0; i < len(out); i += 4 {
		out[i], out[i+1], out[i+2] = 28, 10, 12
	}
	if b.W == drawW && b.H == drawH {
		for y := 0; y < drawH; y++ {
			src := y * b.W * 4
			dst := ((y+y0)*width + x0) * 4
			copy(out[dst:dst+drawW*4], b.Pixels[src:src+drawW*4])
		}
		return out
	}
	horizontal, vertical := wallpaperAxis(b.W, drawW), wallpaperAxis(b.H, drawH)
	row := make([]uint16, drawW*3)
	acc := make([]uint64, drawW*3)
	lastRow := -1
	loadRow := func(y int) {
		if y == lastRow {
			return
		}
		lastRow = y
		src := b.Pixels[y*b.W*4 : (y+1)*b.W*4]
		for x, s := range horizontal {
			i, j := s.first*4, s.last*4
			for ch := 0; ch < 3; ch++ {
				if i == j {
					row[x*3+ch] = uint16(src[i+ch]) << 8
					continue
				}
				v := uint64(src[i+ch])*uint64(s.firstWeight) + uint64(src[j+ch])*uint64(s.lastWeight)
				for k := i + 4; k < j; k += 4 {
					v += uint64(src[k+ch]) * uint64(s.interiorWeight)
				}
				row[x*3+ch] = uint16((v*256 + uint64(s.total/2)) / uint64(s.total))
			}
		}
	}
	for y, s := range vertical {
		clear(acc)
		for j := s.first; j <= s.last; j++ {
			loadRow(j)
			weight := s.interiorWeight
			if j == s.first {
				weight = s.firstWeight
			} else if j == s.last {
				weight = s.lastWeight
			}
			for i, c := range row {
				acc[i] += uint64(c) * uint64(weight)
			}
		}
		denom := uint64(s.total) * 256
		dest := ((y+y0)*width + x0) * 4
		for x := 0; x < drawW; x++ {
			for ch := 0; ch < 3; ch++ {
				out[dest+x*4+ch] = byte((acc[x*3+ch] + denom/2) / denom)
			}
		}
	}
	return out
}
