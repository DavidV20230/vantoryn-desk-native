package state

import "testing"

func TestPreview14LargeDockMigratesToCompactShortcut(t *testing.T) {
	c := Defaults()
	c.Version = 63
	original := c.Widgets["dock"]
	original.Width, original.Height, original.NormalHeight = 720, 460, 460
	original.X, original.Y = 45, 76
	original.BackgroundPath = "/my/artwork.png"
	c.Widgets["dock"] = original
	c.Normalize()
	got := c.Widgets["dock"]
	if got.Width != 238 || got.Height != 156 || got.NormalHeight != 156 {
		t.Fatalf("oversized old dashboard persisted %+v", got)
	}
	if got.X != 45 || got.Y != 76 || got.BackgroundPath != "/my/artwork.png" {
		t.Fatalf("owner geometry/background not preserved %+v", got)
	}
	if c.Version != Defaults().Version {
		t.Fatalf("version migration did not stick: %d", c.Version)
	}
}
func TestSmallOwnerDockPositionIsPreserved(t *testing.T) {
	c := Defaults()
	c.Version = 63
	w := c.Widgets["dock"]
	w.Width = 320
	w.Height = 225
	w.X = 233
	c.Widgets["dock"] = w
	c.Normalize()
	got := c.Widgets["dock"]
	if got.Width != 320 || got.Height != 225 || got.X != 233 {
		t.Fatalf("already small custom dock changed %+v", got)
	}
}
