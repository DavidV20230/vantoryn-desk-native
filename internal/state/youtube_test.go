package state

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestYouTubePresetSeparateFromUserWebsites(t *testing.T) {
	fresh := Defaults()
	if !slices.Contains(PickerOrder(fresh), YouTubeWidgetID) || PickerWidgetSelected(fresh, YouTubeWidgetID) || !IsWebID(YouTubeWidgetID) {
		t.Fatal("preset should be listed but not auto-selected")
	}
	if len(fresh.WebTools) != 0 || fresh.Website(YouTubeWidgetID).URL != YouTubeHome {
		t.Fatal("preset must not become a saved user website")
	}
	if id, e := fresh.AddWebsite("我的影片", "https://youtu.be/dQw4w9WgXcQ"); e != nil || id != "web1" || !fresh.IsYouTubeWidget(id) {
		t.Fatalf("user site altered: %q %v", id, e)
	}
	fresh.Widgets[YouTubeWidgetID] = WidgetConfig{ID: YouTubeWidgetID, Width: 810, Height: 509, Visible: true}
	s := Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: fresh}
	if e := s.Save(); e != nil {
		t.Fatal(e)
	}
	loaded, e := ReadJSON(s.Path)
	if e != nil || !PickerWidgetSelected(loaded, YouTubeWidgetID) || loaded.Widgets[YouTubeWidgetID].Width != 810 || len(loaded.WebTools) != 1 {
		t.Fatalf("preset selection, geometry, or saved site not kept: %v", e)
	}
}
