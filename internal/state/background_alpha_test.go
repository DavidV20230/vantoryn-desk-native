package state

import "testing"

func TestBackgroundAlphaDoesNotChangeWidgetTransparency(t *testing.T) {
	c := Defaults()
	if c.BackgroundAlpha("weather") != 125 {
		t.Fatal("expected moderately transparent default wallpaper")
	}
	c.GlobalOpacity = 210
	w := c.Widgets["weather"]
	w.Opacity = 115
	c.Widgets["weather"] = w
	if c.BackgroundAlpha("weather") != 115 {
		t.Fatal("individual wallpaper alpha must apply")
	}
	if c.BackgroundAlpha("news") != 210 {
		t.Fatal("other widgets must inherit shared wallpaper alpha")
	}
	c.GlobalOpacity = 0
	if c.BackgroundAlpha("news") != 0 {
		t.Fatal("fully transparent image must be possible")
	}
}

func TestPreview15OpacityDefaultMigration(t *testing.T) {
	c := Defaults()
	c.Version = 64
	c.GlobalOpacity = 245
	c.Normalize()
	if c.Version != Defaults().Version || c.GlobalOpacity != 125 {
		t.Fatalf("bad alpha migration: v%d =%d", c.Version, c.GlobalOpacity)
	}
	c.Version = 64
	c.GlobalOpacity = 174
	c.Normalize()
	if c.GlobalOpacity != 174 {
		t.Fatal("user alpha must be preserved")
	}
}

func TestOldOversizeDockRestoredOnPreview16Migration(t *testing.T) {
	c := Defaults()
	c.Version = 64
	dock := c.Widgets["dock"]
	dock.X, dock.Y = 62, 93
	dock.Width, dock.Height = 700, 500
	dock.BackgroundPath = "/art/custom.jpg"
	c.Widgets["dock"] = dock
	c.Normalize()
	dock = c.Widgets["dock"]
	if dock.Width != 238 || dock.Height != 156 || dock.X != 62 || dock.Y != 93 || dock.BackgroundPath != "/art/custom.jpg" {
		t.Fatalf("invalid migration %+v", dock)
	}
}
