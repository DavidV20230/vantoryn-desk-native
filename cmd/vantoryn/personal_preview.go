package main

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func managedPersonalPreview(dir, path string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(path))))
	return filepath.Join(dir, "previews", fmt.Sprintf("preview-%x.png", sum[:12]))
}

// Build a bounded preview once; gallery scroll never needs to keep every
// full-resolution user image decoded. Keep the original managed photo intact.
func ensurePersonalPreview(source, preview string) error {
	if info, err := os.Stat(preview); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
		return nil
	}
	f, err := os.Open(source)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 64<<20 {
		return fmt.Errorf("invalid image size")
	}
	return savePersonalPreview(f, preview)
}

func savePersonalPreview(f io.ReadSeeker, preview string) error {
	if info, err := os.Stat(preview); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
		return nil
	}
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 48000000 {
		return fmt.Errorf("invalid image bounds")
	}
	if _, err = f.Seek(0, 0); err != nil {
		return err
	}
	src, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	bounds := src.Bounds()
	xw, yh := bounds.Dx(), bounds.Dy()
	if xw <= 0 || yh <= 0 || int64(xw)*int64(yh) > 48000000 {
		return fmt.Errorf("invalid decoded image bounds")
	}
	w, h := xw, yh
	if w > 512 {
		h = max(1, h*512/w)
		w = 512
	}
	if h > 360 {
		w = max(1, w*360/h)
		h = 360
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var rr, gg, bb, aa uint32
			// Average four subpixel locations for a useful contact sheet at small sizes.
			for j := 1; j <= 3; j += 2 {
				for i := 1; i <= 3; i += 2 {
					sx, sy := (4*x+i)*xw/(4*w), (4*y+j)*yh/(4*h)
					r, g, b, a := src.At(bounds.Min.X+sx, bounds.Min.Y+sy).RGBA()
					rr += r
					gg += g
					bb += b
					aa += a
				}
			}
			dst.SetRGBA(x, y, color.RGBA{byte(rr / (4 * 257)), byte(gg / (4 * 257)), byte(bb / (4 * 257)), byte(aa / (4 * 257))})
		}
	}
	if err = os.MkdirAll(filepath.Dir(preview), 0700); err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(preview), "preview-*")
	if err != nil {
		return err
	}
	tmp := out.Name()
	defer os.Remove(tmp)
	if err = png.Encode(out, dst); err != nil {
		out.Close()
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, preview)
}
