//go:build windows

package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"sync"
	"time"
)

var mimiC186PNG []byte

var mimiC186JSON []byte

const mimiC186Look uintptr = 1861
const mimiC186Write uintptr = 1862
const mimiC190Listen uintptr = 1863
const mimiC190Nod uintptr = 1864
const mimiC190Fish uintptr = 1865
const mimiC192Shake uintptr = 1866
const mimiC192Read uintptr = 1867
const mimiC192Watch uintptr = 1868

type mimiC186Art struct {
	sequence [8][]int
	cels     [][]byte
}

var mimiC186Once sync.Once
var mimiC186Bank *mimiC186Art

func warmMimiC186() *mimiC186Art {
	mimiC186Once.Do(func() {
		bank := &mimiC186Art{}
		if json.Unmarshal(mimiC186JSON, &bank.sequence) != nil {
			return
		}
		img, err := png.Decode(bytes.NewReader(mimiC186PNG))
		if err != nil || img.Bounds().Dx() != 8*petSize || img.Bounds().Dy()%petSize != 0 || img.Bounds().Dy() > 48*petSize {
			return
		}
		used := 0
		for _, s := range bank.sequence {
			if (len(s) != 90 && len(s) != 180) || s[0] != 0 || s[len(s)-1] != 0 {
				return
			}
			for _, i := range s {
				if i < 0 || i >= 8*(img.Bounds().Dy()/petSize) {
					return
				}
				used = max(used, i)
			}
		}
		for i := 0; i <= used; i++ {
			bank.cels = append(bank.cels, mimiIdleTile(img, i%8, i/8))
		}
		if mimiIdleData == nil || !bytes.Equal(bank.cels[0], mimiIdleData.cels[1][0].bgra) {
			return
		}
		mimiC186Bank = bank
	})
	return mimiC186Bank
}

func (p *mimiDesktopPet) startC186(id uintptr, now time.Time) bool {
	if id < mimiC186Look || id > mimiC192Watch || !p.showing || !p.spriteGirl || p.reduce || !comicMotionAllowed() ||
		!p.spriteStarted.IsZero() || p.pressed || p.dragging || p.presence.obscured ||
		petDlg.h != 0 || guide != nil || p.presence.profile == mimiCalm ||
		(app != nil && app.focusRunning && !app.focusBreak) {
		return false
	}
	// The caller's timestamp is taken before the bank is ready. Don't let
	// first-use image decoding consume the first half-second of animation.
	prep := time.Now()
	if warmMimiC186() == nil {
		return false
	}
	if loadTime := time.Since(prep); loadTime > time.Millisecond {
		now = now.Add(loadTime)
	}
	p.c193Meter = mimiFrameMeter{}
	p.c186Action = int(id - mimiC186Look)
	p.c186Start = now
	return p.paint(now)
}

func (p *mimiDesktopPet) c186Frame(now time.Time, blocked bool) int {
	if p.c186Start.IsZero() {
		return -1
	}
	bank := mimiC186Bank
	if !blocked && bank != nil && p.spriteGirl {
		age := now.Sub(p.c186Start)
		rate := len(bank.sequence[p.c186Action]) / 3
		tick := int(max(0, age) * time.Duration(rate) / time.Second)
		if tick < len(bank.sequence[p.c186Action]) {
			return bank.sequence[p.c186Action][tick]
		}
	}
	p.c186Start = time.Time{}
	p.breathSince = now
	p.butlerIdle.restart()
	return -1
}

func paintMimiC186(dst []byte, cel int) bool {
	bank := mimiC186Bank
	if bank == nil || cel < 0 || cel >= len(bank.cels) || len(dst) != len(bank.cels[cel]) {
		return false
	}
	copy(dst, bank.cels[cel])
	return true
}
