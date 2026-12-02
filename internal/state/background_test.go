package state

import "testing"

func TestSharedWallpaperAppliesToEveryWidget(t *testing.T) {
	c := Defaults()
	c.ApplyWidgetBackground("dock", "one.png")
	c.ApplyWidgetBackground("clock", "two.jpg")
	c.ApplySharedBackground("common.png")
	for id, w := range c.Widgets {
		if w.BackgroundPath != "" || c.ResolvedBackground(id) != "common.png" {
			t.Fatalf("%s does not use shared wallpaper: %+v", id, w)
		}
	}
	if !c.ApplyWidgetBackground("clock", "clock.png") {
		t.Fatal("clock not found")
	}
	if c.ResolvedBackground("clock") != "clock.png" || c.ResolvedBackground("weather") != "common.png" {
		t.Fatal("individual override broke shared")
	}
	if c.ApplyWidgetBackground("web_add", "illegal.png") {
		t.Fatal("picker-only action cannot have wallpaper")
	}
}
