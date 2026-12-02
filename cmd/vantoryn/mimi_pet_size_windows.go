//go:build windows

package main

import (
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

type mimiDesktopSurface struct {
	size         int
	dc, bmp, old uintptr
	pixels       []byte
}

func (s *mimiDesktopSurface) release() {
	if s.dc != 0 && s.old != 0 {
		pSelectObject.Call(s.dc, s.old)
	}
	if s.bmp != 0 {
		pDeleteObject.Call(s.bmp)
	}
	if s.dc != 0 {
		pDeleteDC.Call(s.dc)
	}
	*s = mimiDesktopSurface{}
}

const mimiSizeMenuFirst uintptr = 310

var mimiPetSizePresets = [4]int{75, 100, 125, 150}

func mimiPetSizePercent(v int) int {
	for _, n := range mimiPetSizePresets {
		if v == n {
			return v
		}
	}
	return 100
}

func (p *mimiDesktopPet) extent() int {
	return (petSize*mimiPetSizePercent(p.scale) + 50) / 100
}

func (p *mimiDesktopPet) petPixel(n int) int {
	return (n*p.extent() + petSize/2) / petSize
}

func (p *mimiDesktopPet) clampPoint(pos POINT) POINT {
	return mimiClampPetSize(pos, p.extent())
}

func (p *mimiDesktopPet) petCenter() POINT {
	return POINT{p.pos.X + int32(p.extent()/2), p.pos.Y + int32(p.extent()/2)}
}

func (p *mimiDesktopPet) heldTopLeft(cursor POINT) POINT {
	// Use the actual point grabbed in either form, including at non-default scale.
	return POINT{p.origin.X + cursor.X - p.down.X, p.origin.Y + cursor.Y - p.down.Y}
}

func (p *mimiDesktopPet) desktopPaintSurface() (uintptr, int) {
	n := p.extent()
	if n == petSize {
		p.scaledSurface.release()
		return p.dc, n
	}
	b := &p.scaledSurface
	if b.size != n {
		b.release()
		b.dc, _, _ = pCreateCompatibleDC.Call(0)
		if b.dc == 0 {
			return 0, n
		}
		bmi := bitmapInfo{Size: 40, Width: int32(n), Height: -int32(n), Planes: 1, BitCount: 32}
		var bits unsafe.Pointer
		b.bmp, _, _ = pWallpaperDIB.Call(b.dc, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
		if b.bmp == 0 || bits == nil {
			b.release()
			return 0, n
		}
		b.old, _, _ = pSelectObject.Call(b.dc, b.bmp)
		b.pixels = unsafe.Slice((*byte)(bits), 4*n*n)
		b.size = n
	}
	// Use nearest-neighbour sampling in premultiplied BGRA. GDI interpolation
	// isn't invoked, and even semitransparent edge pixels keep valid alpha.
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			to := 4 * (y*n + x)
			from := 4 * ((y*petSize/n)*petSize + x*petSize/n)
			copy(b.pixels[to:to+4], p.pixels[from:from+4])
		}
	}
	return b.dc, n
}

// Keep the cat's centerline and floor reference on screen when resizing.
// Saving size and location in the same state transaction prevents drift
// on the next launch.
func (a *Application) setMimiPetSize(percent int) bool {
	p := &a.mimiPet
	if !p.showing || p.pressed || a.store == nil {
		return false
	}
	percent = mimiPetSizePercent(percent)
	if percent == mimiPetSizePercent(p.scale) {
		return true
	}
	old := p.scale
	center := p.pos.X + int32(p.petPixel(112))
	ground := p.pos.Y + int32(p.petPixel(216))
	p.scale = percent
	dest := p.clampPoint(POINT{center - int32(p.petPixel(112)), ground - int32(p.petPixel(216))})
	if a.store.Update(func(c *state.Config) {
		c.MimiPetScale = percent
		c.MimiPetX, c.MimiPetY = int(dest.X), int(dest.Y)
		c.MimiPetPositioned = true
	}) != nil {
		p.scale = old
		return false
	}
	t := time.Now()
	p.stopWalk(t)
	p.stopApprovedIdle()
	p.pos, p.walk.home = dest, dest
	p.ready = false
	p.paint(t)
	followPetDialogue(p)
	return true
}

// Keep the accepted shape until the review-only drag animation is approved.
func paintMimiHeldCat(dst []byte) bool {
	src := mimiFourPawNeutral()
	return len(src) == petSize*petSize*4 && copy(dst, src) == len(src)
}
