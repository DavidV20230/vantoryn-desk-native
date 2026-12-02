package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"testing"
	"time"
)

func TestStudioThemeBackdropAndCustomAreIndependent(t *testing.T) {
	c := state.Defaults()
	c.ComicTheme, c.ComicBackdrop, c.BackgroundPath = "sakura", "grid", "saved.jpg"
	if !c.ApplyWidgetBackground("note", "note.jpg") {
		t.Fatal("fixture widget")
	}
	if pattern, path := studioWallpaper(c, ""); pattern != "grid" || path != "none" || c.BackgroundPath != "saved.jpg" {
		t.Fatal(pattern, path, c)
	}
	if pattern, path := studioWallpaper(c, "note"); pattern != "" || path != "note.jpg" {
		t.Fatal(pattern, path)
	}
	c.ComicBackdrop = ""
	if pattern, path := studioWallpaper(c, ""); pattern != "" || path != "saved.jpg" {
		t.Fatal(pattern, path)
	}
}
func TestMimiPoseHonorsMotionAndReturnsToIdle(t *testing.T) {
	act := time.UnixMilli(10000)
	if mimiPose(act, act, true) != 3 || mimiPose(act.Add(200*time.Millisecond), act, true) != 2 || mimiPose(act.Add(600*time.Millisecond), act, true) != 1 || mimiPose(act.Add(time.Second), act, true) != 0 || mimiPose(act, act, false) != 0 {
		t.Fatal("incorrect reaction or reduced motion")
	}
	if mimiPose(time.UnixMilli(8420), time.Time{}, true) != 4 {
		t.Fatal("missing idle blink")
	}
	for _, client := range [][2]int{{660, 400}, {900, 510}, {1350, 765}} {
		g := pickerLayout(client[0], client[1], 150, 16)
		rs := []pickerRect{g.mimiCardRect(), g.languageButtonRect(), g.launchRect()}
		for i, r := range rs {
			if r.W < 45 || r.H < 17 || r.X < g.RightX || r.Y < g.PanelTop || r.Y+r.H > g.PanelBottom || (i > 0 && rs[i-1].Y+rs[i-1].H > r.Y) {
				t.Fatalf("client %v item %d rect %+v", client, i, r)
			}
		}
	}
}

func TestAllStudioThemesAndBackdropsPersist(t *testing.T) {
	store := &state.Store{Path: t.TempDir() + "/config.json", Config: state.Defaults()}
	seen := map[string]bool{}
	for _, v := range studioThemes {
		if seen[v.key] {
			t.Fatalf("duplicate %s", v.key)
		}
		seen[v.key] = true
		if err := store.Update(func(c *state.Config) {
			c.ComicTheme, c.ComicBackdrop, c.BackgroundPath = v.key, "match", "photo.jpg"
		}); err != nil {
			t.Fatal(err)
		}
		c, err := state.ReadJSON(store.Path)
		if err != nil {
			t.Fatal(err)
		}
		if pattern, path := studioWallpaper(c, ""); c.ComicTheme != v.key || pattern != v.backdrop || path != "none" || c.BackgroundPath != "photo.jpg" {
			t.Fatalf("theme %s did not restore: %q %q %q", v.key, c.ComicTheme, pattern, path)
		}
	}
	for _, bg := range studioBackdrops {
		if err := store.Update(func(c *state.Config) { c.ComicBackdrop = bg.key }); err != nil {
			t.Fatal(err)
		}
		c, err := state.ReadJSON(store.Path)
		if err != nil || c.ComicBackdrop != bg.key {
			t.Fatalf("background %q became %q: %v", bg.key, c.ComicBackdrop, err)
		}
	}
}

func TestPresetResetsManualBackgroundWithoutRemovingPhotos(t *testing.T) {
	for _, prior := range []string{"", "plain", "classic", "tatami", "circuit"} {
		for _, v := range studioThemes {
			c := state.Defaults()
			c.ComicBackdrop, c.BackgroundPath = prior, "saved-custom.png"
			c.ApplyWidgetBackground("note", "note.png")
			c.AccentHex = "#12aadd"
			applyStudioPreset(&c, v.key)
			key, path := studioWallpaper(c, "")
			if key != v.backdrop || path != "none" || c.BackgroundPath != "saved-custom.png" || c.AccentHex != "#12aadd" {
				t.Fatal(prior, v.key, key, path, c.BackgroundPath)
			}
			key, path = studioWallpaper(c, "note")
			if key != "" || path != "note.png" {
				t.Fatal("widget's custom image changed", key, path)
			}
			c.ComicBackdrop = ""
			if _, path := studioWallpaper(c, ""); path != "saved-custom.png" {
				t.Fatal("saved photo not available", path)
			}
		}
	}
}
