//go:build windows

package main

import (
	"math"
	"sync"
	"sync/atomic"
	"time"
)

// This bank contains only the later owner-approved four-paw studies. Keeping
// it separate stops the guide, picker, and catgirl loading paths from waiting
// for it. Conversion is off-line; every desktop tick draws bounded spans.
//
var mimiApprovedBytes []byte

var mimiApprovedOnce sync.Once
var mimiApprovedData atomic.Pointer[mimiMotionBank]
var mimiApprovedDone atomic.Bool

func warmMimiApproved() {
	mimiApprovedOnce.Do(func() {
		go func() {
			mimiApprovedData.Store(decodeMimiMotionAsset(mimiApprovedBytes, 48<<20))
			mimiApprovedDone.Store(true)
		}()
	})
}

// A native command can be issued while the pet is loading. Its animation
// clock begins at the first paint with a loaded bank, not when loading began.
func mimiApprovedCount(id string) int {
	switch id {
	case "catSleep":
		if b := mimiApprovedData.Load(); b != nil && b.clips[id] != nil {
			return len(b.clips[id].frames)
		}
		return 0
	case "catWalkRight", "catWalkLeft":
		return 348
	case "catFish":
		return 330
	case "catFoldEar":
		return 261
	case "catLight", "catYarn":
		return 252
	case "catBox":
		return 312
	}
	return 0
}

func (p *mimiDesktopPet) paintApprovedCat(id string, at time.Duration) bool {
	bank := mimiApprovedData.Load()
	if bank == nil {
		return false
	}
	clip := bank.clips[id]
	if clip == nil {
		return false
	}
	tick := mimiTickIndex(at, len(clip.frames))
	if id == "catWalkRight" || id == "catWalkLeft" {
		if !p.walk.approved || p.walk.duration <= 0 {
			return false
		}
		tick = min(len(clip.frames)-1, int(float64(at)/float64(p.walk.duration)*float64(len(clip.frames)-1)))
	}
	return p.approvedCursor.draw(clip, tick, p.pixels)
}

// C144 used three cycles of 16 planted steps along 108 source pixels.
// Desktop sampling scales those to 81 screen pixels at the neutral size.
const mimiApprovedWalkDistance int32 = 81
const mimiApprovedWalkDuration = time.Duration(348) * time.Second / 60

func mimiApprovedWalkReady() bool {
	b := mimiApprovedData.Load()
	return b != nil && b.clips["catWalkRight"] != nil && b.clips["catWalkLeft"] != nil
}

func mimiApprovedWalkCadence(progress float64) float64 {
	t := progress * 5.8
	return math.Floor(48*max(0., min(1., (t-1.04)/3.48))+1e-5) / 48
}

type mimiDesktopApprovedAction struct {
	key    uintptr
	motion mimiMotionChoice
}

// Stable native command IDs. No positional indexing through old routines.
var mimiDesktopApprovedActions = []mimiDesktopApprovedAction{
	{295, mimiMotionChoice{"catFoldEar", "側耳一聽", "侧耳一听", "Fold an ear and listen", "耳を曲げて聞く"}},
	{298, mimiMotionChoice{"catBox", "紙箱偷看", "纸箱偷看", "Peek from a box", "箱からのぞく"}},
	{296, mimiMotionChoice{"catLight", "追光點", "追光点", "Follow the light", "光を追う"}},
	{297, mimiMotionChoice{"catYarn", "勾毛線球", "勾毛线球", "Hook a ball of yarn", "毛糸玉で遊ぶ"}},
	{294, mimiMotionChoice{"catFish", "叼小魚", "叼小鱼", "Pick up a little fish", "小魚を食べる"}},
	{299, mimiMotionChoice{"catSleep", "趴下睡覺", "趴下睡觉", "Lie down and sleep", "伏せて眠る"}},
}

func isMimiApprovedAction(id string) bool {
	for _, v := range mimiDesktopApprovedActions {
		if v.motion.id == id {
			return true
		}
	}
	return false
}

func mimiSleepAvailable() bool {
	b := mimiApprovedData.Load()
	if b == nil {
		return !mimiApprovedDone.Load()
	}
	return b.clips["catSleep"] != nil
}
