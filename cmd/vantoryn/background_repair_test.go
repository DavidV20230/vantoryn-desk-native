package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestOldExternalWallpaperSurvivesSourceRemovalAndRestart(t *testing.T) {
	root := t.TempDir()
	photo := filepath.Join(root, "outside", "photo.png")
	if err := os.MkdirAll(filepath.Dir(photo), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(photo, []byte("source pixels"), 0600); err != nil {
		t.Fatal(err)
	}
	c := state.Defaults()
	c.BackgroundPath = photo
	w := c.Widgets["focus"]
	w.BackgroundPath = photo
	c.Widgets["focus"] = w
	s := &state.Store{Path: filepath.Join(root, "settings", "config.json"), Config: c}
	if err := repairBackgroundAssets(s); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(photo); err != nil {
		t.Fatal(err)
	}
	got, err := state.ReadJSON(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"focus", "crypto", "gaming"} {
		path := got.ResolvedBackground(id)
		if path == photo || path == "" {
			t.Fatalf("%s still depends on original: %q", id, path)
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s missing imported photo: %v", id, err)
		}
	}
}
