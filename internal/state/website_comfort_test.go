package state

import "testing"

func TestNewWidgetsAreTopmostAndSiteComfort(t *testing.T) {
	c := Defaults()
	for id, w := range c.Widgets {
		if id == "gaming" {
			continue
		}
		if w.LayerMode != "top" || !w.AlwaysOnTop {
			t.Errorf("%s: %+v", id, w)
		}
	}
	addr := "https://www.youtube.com/watch?v=sample"
	id, err := c.AddWebsiteWithIcon("YT", addr, "play")
	if err != nil {
		t.Fatal(err)
	}
	if w := c.Widgets[id]; w.Width < 750 || w.Height < 480 || w.LayerMode != "top" || c.WebTools[id].URL != addr {
		t.Fatalf("YouTube: %+v", w)
	}
	if sz := WebsiteComfortSize("https://youtube.com.example.org"); sz == WebsiteComfortSize(addr) {
		t.Fatal("lookalike matched")
	}
	w := c.Widgets[id]
	w.LayerMode = "bottom"
	c.Widgets[id] = w
	c.Normalize()
	if c.Widgets[id].LayerMode != "bottom" {
		t.Fatal("saved layer overwritten")
	}
}
