//go:build windows

package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"sync"
	"sync/atomic"
	"time"
)

// Source atlas: approved full-body black cat and pixel catgirl. It includes
// no background; the exact art's soles share a common tile baseline.
//
var mimiTransformPNG []byte

var mimiTransformJSON []byte

type mimiSpriteTiming struct {
	TileWidth     int
	TileHeight    int
	Columns       int
	FPS           int
	BaselineY     int
	AnchorX       int
	Frames        []int
	ReverseFrames []int
}
type mimiSpriteSet struct {
	timing      mimiSpriteTiming
	pixels      [][]byte // premultiplied native BGRA, scaled once, not during playback
	black, girl int
}

var mimiSpriteOnce sync.Once
var mimiSprites atomic.Pointer[mimiSpriteSet]

// A cold atlas must not block either the picker or the desktop pet.
func mimiSpritesReady() *mimiSpriteSet {
	warmMimiMotion()
	return mimiSprites.Load()
}

func loadMimiSprites() *mimiSpriteSet {
	mimiSpriteOnce.Do(func() {
		var t mimiSpriteTiming
		if json.Unmarshal(mimiTransformJSON, &t) != nil || t.TileWidth != 232 || t.TileHeight != 271 || t.FPS != 60 || t.Columns < 1 || t.Columns > 16 || len(t.Frames) < 2 || len(t.ReverseFrames) < 2 || t.BaselineY < 1 || t.BaselineY >= t.TileHeight || t.AnchorX < 1 || t.AnchorX >= t.TileWidth {
			return
		}
		im, err := png.Decode(bytes.NewReader(mimiTransformPNG))
		if err != nil {
			return
		}
		b := im.Bounds()
		if b.Dx() != t.Columns*t.TileWidth || b.Dy()%t.TileHeight != 0 || b.Dy()/t.TileHeight > 30 {
			return
		}
		count := t.Columns * (b.Dy() / t.TileHeight)
		need := make(map[int]bool)
		for _, list := range [][]int{t.Frames, t.ReverseFrames} {
			for _, idx := range list {
				if idx < 0 || idx >= count {
					return
				}
				need[idx] = true
			}
		}
		black, girl := t.Frames[0], t.Frames[len(t.Frames)-1]
		if black == girl || t.ReverseFrames[0] != girl || t.ReverseFrames[len(t.ReverseFrames)-1] != black {
			return
		}
		out := &mimiSpriteSet{timing: t, pixels: make([][]byte, count), black: black, girl: girl}
		for idx := range need {
			out.pixels[idx] = fitMimiSprite(im, t, idx)
			if mimiAtlasGirlFrame(idx) {
				styleMimiGirlPixels(out.pixels[idx], idx == girl)
				settleMimiGirlMouth(out.pixels[idx], "transform")
			}
		}
		// The desktop resting cat is the source for the black side of the swap.
		// Keep the exact accepted ear/tail markings at both cut points.
		if neutral := make([]byte, petSize*petSize*4); paintFourPawCatStage(neutral) {
			out.pixels[black] = neutral
		}
		// Use the complete matching desktop cel, not a patched likeness.
		// The last effect cel and the first idle cel are therefore identical.
		warmMimiIdleArt()
		if mimiIdleData != nil {
			out.pixels[girl] = bytes.Clone(mimiIdleData.cels[1][0].bgra)
		}
		mimiNewSwapTiming(out)
		mimiSprites.Store(out)
	})
	return mimiSprites.Load()
}
func fitMimiSprite(im image.Image, t mimiSpriteTiming, idx int) []byte {
	const height = 204
	width := (height*t.TileWidth + t.TileHeight/2) / t.TileHeight
	left := petSize/2 - (t.AnchorX*width+t.TileWidth/2)/t.TileWidth
	top := petSize - 10 - (t.BaselineY*height+t.TileHeight/2)/t.TileHeight
	px := make([]byte, petSize*petSize*4)
	ox, oy := (idx%t.Columns)*t.TileWidth, (idx/t.Columns)*t.TileHeight
	for y := 0; y < height; y++ {
		dy := top + y
		if dy < 0 || dy >= petSize {
			continue
		}
		sy := oy + y*t.TileHeight/height
		for x := 0; x < width; x++ {
			dx := left + x
			if dx < 0 || dx >= petSize {
				continue
			}
			sx := ox + x*t.TileWidth/width
			r, g, b, a := im.At(sx, sy).RGBA()
			j := (dy*petSize + dx) * 4
			px[j], px[j+1], px[j+2], px[j+3] = byte(b>>8), byte(g>>8), byte(r>>8), byte(a>>8)
		}
	}
	return px
}

// A wall-clock cursor selects the correct pose even if the display is busy.
// No duplicate old frames are queued or replayed.
func (p *mimiDesktopPet) fullBodyFrame(now time.Time) (int, bool) {
	s := mimiSpritesReady()
	if s == nil {
		return -1, false
	}
	if p.spriteStarted.IsZero() {
		if p.spriteGirl {
			return s.girl, false
		}
		return s.black, false
	}
	seq := s.timing.Frames
	if !p.spriteTargetGirl {
		seq = s.timing.ReverseFrames
	}
	elapsed := now.Sub(p.spriteStarted)
	i := int(max(time.Duration(0), elapsed) * time.Duration(s.timing.FPS) / time.Second)
	if i >= len(seq) || p.reduce {
		p.spriteGirl = p.spriteTargetGirl
		p.spriteStarted = time.Time{}
		if p.spriteGirl {
			return s.girl, false
		}
		return s.black, false
	}
	return seq[i], true
}
func (p *mimiDesktopPet) switchFullBody(now time.Time) {
	if p.pressed || p.presence.obscured || mimiSpritesReady() == nil || !p.spriteStarted.IsZero() {
		return
	}
	p.stopWalk(now)
	p.approvedWalkPending = 0
	p.stopApprovedIdle()
	p.butlerIdle.restart()
	p.catBlink.restart()
	p.breathSince = time.Time{}
	p.clearFullMotion()
	p.blackAction = ""
	p.deferIdle(now)
	p.lastInput = now
	p.mode, p.changed = petIdle, now
	p.spriteTargetGirl = !p.spriteGirl
	if p.reduce {
		p.spriteGirl = p.spriteTargetGirl
		return
	}
	p.spriteStarted = now
}
func mimiPanelSprite(now time.Time) int {
	warmMimiMotion()
	if app != nil {
		i, _ := app.mimiPet.fullBodyFrame(now)
		return i
	}
	if s := mimiSpritesReady(); s != nil {
		return s.black
	}
	return -1
}
func paintFullBodyMimi(dst []byte, idx int) bool {
	s := mimiSpritesReady()
	if s == nil || idx < 0 || idx >= len(s.pixels) || len(s.pixels[idx]) != petSize*petSize*4 || len(dst) < petSize*petSize*4 {
		return false
	}
	copy(dst, s.pixels[idx])
	return true
}
