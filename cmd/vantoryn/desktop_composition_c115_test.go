package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"slices"
	"testing"
)

func TestC115MarketModeAndGlyphLayout(t *testing.T) {
	want := [][]string{{"stocks", "crypto", "news"}, {"todo", "note", "focus", "calendar", "clock"}, {"gaming", "workbench"}, {"clock", "weather", "calendar"}}
	for i, expected := range want {
		if !slices.Equal(pickerModes[i].Widgets, expected) {
			t.Errorf("mode %d selects %q, want %q", i, pickerModes[i].Widgets, expected)
		}
	}
	for _, ws := range [][2]int{{660, 400}, {900, 510}, {1100, 670}, {1350, 765}, {1600, 900}} {
		g := pickerLayout(ws[0], ws[1], 150, 15)
		r := g.modeRect(0, 0)
		glyph, title, detail := pickerModeContent(g, r)
		if rectsIntersect(glyph, title) || rectsIntersect(glyph, detail) || rectsIntersect(title, detail) || detail.Y+detail.H > r.Y+r.H || title.X+title.W > r.X+r.W {
			t.Fatalf("overlap at %v: %+v %+v %+v in %+v", ws, glyph, title, detail, r)
		}
		exit, hide := g.footerRects()
		if exit.X+exit.W >= hide.X || (g.OpacityY >= g.FooterY && hide.X+hide.W >= g.OpacityX) || hide.W < 56 {
			t.Fatalf("footer order broken at %v: %+v %+v opacity %d", ws, exit, hide, g.OpacityX)
		}
	}
}

func TestC115ComposeButtonAndBackdropWithoutLosingImage(t *testing.T) {
	c := state.Defaults()
	c.BackgroundPath = "personal-photo.png"
	applyStudioPreset(&c, "blockcraft")
	applyStudioButtonPreset(&c, "music")
	pattern, _ := studioWallpaper(c, "")
	if c.ComicTheme != "music" || c.ComicBackdrop != "blockcraft" || pattern != "blockcraft" {
		t.Fatalf("music buttons changed Minecraft background: %q / %q (%q)", c.ComicTheme, c.ComicBackdrop, pattern)
	}
	c.ComicBackdrop = "rain"
	applyStudioButtonPreset(&c, "ink")
	if c.ComicBackdrop != "rain" {
		t.Fatal("fixed backdrop changed")
	}
	c.ComicBackdrop = ""
	applyStudioButtonPreset(&c, "music")
	_, path := studioWallpaper(c, "")
	if path != "personal-photo.png" {
		t.Fatalf("lost custom photo %q", path)
	}
	applyStudioPreset(&c, "music")
	pattern, _ = studioWallpaper(c, "")
	if c.ComicTheme != "music" || c.ComicBackdrop != "match" || pattern != "music" || c.BackgroundPath != "personal-photo.png" {
		t.Fatalf("full suite did not set both axes or overwrote photo: %+v", c)
	}
}
