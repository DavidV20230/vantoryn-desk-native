package main

import (
	"testing"
	"time"
)

func TestStudioIdleGeometriesDoNotShareCadence(t *testing.T) {
	now := time.UnixMilli(3123)
	a := studioButtonSeed("全選", 20, 30)
	b := studioButtonSeed("清除", 20, 30)
	if a == b || a == studioButtonSeed("全選", 20, 31) {
		t.Fatal("shared phase seed")
	}
	seen := map[float64]bool{}
	for _, v := range studioThemes {
		x := studioIdlePhase(v.key, now, a, studioNormal)
		y := studioIdlePhase(v.key, now.Add(103*time.Millisecond), a, studioNormal)
		if x == y || x < 0 || x >= 1 || seen[x] {
			t.Fatal(v.key, x, y)
		}
		seen[x] = true
	}
	if studioButtonRole("開啟已選 9 個", true) != studioPrimary || studioButtonRole("主題與背景", false) != studioAppearance || studioButtonRole("×", false) != studioDanger || studioButtonRole("頂", false) != studioGlyph {
		t.Fatal("role")
	}
}
