package main

import (
	"strings"
	"time"
)

type studioBuffer struct{ dc, bitmap, original uintptr }
type studioSurface struct {
	w, h        int
	base, frame studioBuffer
	lanes       []studioLane
	pending     pickerRect
	on          bool
	eco         bool
	interval    uintptr
}
type studioLane struct {
	upper, lower pickerRect
	seed         uint32
	role         studioRole
	kind         keyKind
	tool         toolMark
	face         uintptr
}
type studioRole int

const (
	studioNormal studioRole = iota
	studioPrimary
	studioAppearance
	studioDanger
	studioSelected
	studioGlyph
	studioFrame
)

func studioButtonRole(label string, active bool) studioRole {
	switch {
	case strings.Contains(label, "關閉") || label == "×":
		return studioDanger
	case strings.Contains(label, "主題") || strings.Contains(label, "背景"):
		return studioAppearance
	case strings.HasPrefix(label, "開啟已選") || strings.Contains(label, "召喚") || strings.Contains(label, "套用") || strings.Contains(label, "儲存"):
		return studioPrimary
	case len([]rune(label)) <= 1:
		return studioGlyph
	case active:
		return studioSelected
	default:
		return studioNormal
	}
}
func studioButtonSeed(label string, x, y int) uint32 {
	v := uint32(2166136261)
	for i := 0; i < len(label); i++ {
		v = (v ^ uint32(label[i])) * 16777619
	}
	return v ^ uint32(x*257+y*457)
}
func studioIdlePhase(theme string, now time.Time, seed uint32, role studioRole) float64 {
	ms := int64(2240)
	switch theme {
	case "blockcraft":
		ms = 1540
	case "music":
		ms = 1280
	case "shop":
		ms = 2370
	case "rain":
		ms = 3680
	case "pageflip":
		ms = 2510
	case "ending":
		ms = 3890
	case "arcade":
		ms = 1160
	case "tankobon":
		ms = 1430
	case "prism":
		ms = 2580
	case "tea":
		ms = 3540
	case "ticket":
		ms = 1870
	case "manga":
		ms = 3270
	case "neon":
		ms = 1690
	case "linen":
		ms = 3200
	case "mochi":
		ms = 2860
	case "pixel":
		ms = 1320
	case "sakura":
		ms = 2970
	case "mecha":
		ms = 2100
	case "print":
		ms = 1830
	}
	switch role {
	case studioPrimary:
		ms = ms * 4 / 5
	case studioAppearance:
		ms = ms * 5 / 6
	case studioDanger:
		ms = ms * 4 / 3
	case studioGlyph:
		ms = ms * 5 / 4
	}
	tick := (now.UnixMilli() + int64(seed%997)*7) % ms
	if tick < 0 {
		tick += ms
	}
	return float64(tick) / float64(ms)
}

func studioUnion(a, b pickerRect) pickerRect {
	if a.W <= 0 || a.H <= 0 {
		return b
	}
	x, y := min(a.X, b.X), min(a.Y, b.Y)
	return pickerRect{x, y, max(a.X+a.W, b.X+b.W) - x, max(a.Y+a.H, b.Y+b.H) - y}
}
