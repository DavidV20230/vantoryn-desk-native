package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultsAndSave(t *testing.T) {
	c := Defaults()
	if len(c.Widgets) != len(WidgetOrder)-1 {
		t.Fatalf("got %d widgets", len(c.Widgets))
	}
	p := filepath.Join(t.TempDir(), "c.json")
	s := Store{Path: p, Config: c}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	read, err := ReadJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(read.Widgets) != len(WidgetOrder)-1 {
		t.Fatal("missing widgets")
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal(err)
	}
}

func TestGameAutoTargetCanStayOff(t *testing.T) {
	c := Defaults()
	if !c.GameAutoTarget {
		t.Fatal("automatic foreground target should default on")
	}
	c.GameAutoTarget = false
	path := filepath.Join(t.TempDir(), "c.json")
	if err := (&Store{Path: path, Config: c}).Save(); err != nil {
		t.Fatal(err)
	}
	restored, err := ReadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.GameAutoTarget {
		t.Fatal("disabled automatic target was reset on load")
	}
}

func TestWindowLayerMigrationAndPersistence(t *testing.T) {
	c := Defaults()
	w := c.Widgets["weather"]
	w.LayerMode = ""
	w.AlwaysOnTop = false
	c.Widgets["weather"] = w
	c.Normalize()
	if got := c.Widgets["weather"].LayerMode; got != "follow" {
		t.Fatalf("legacy normal window became %q", got)
	}
	w = c.Widgets["weather"]
	w.LayerMode = "bottom"
	w.AlwaysOnTop = true
	c.Widgets["weather"] = w
	c.Normalize()
	if got := c.Widgets["weather"]; got.LayerMode != "bottom" || got.AlwaysOnTop {
		t.Fatalf("bottom layer lost: %+v", got)
	}
}
func TestImportLegacyPreservesAppearance(t *testing.T) {
	p := filepath.Join(t.TempDir(), "old.json")
	raw := `{"version":50,"accentHex":"#8B5CF6","selectedStockSymbol":"2330:TPE","widgets":{"gaming":{"id":"gaming","width":360,"height":350,"x":280,"y":468,"visible":true,"opacity":244}}}`
	if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ReadJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	if c.Widgets["gaming"].Width != 360 || c.Widgets["gaming"].X != 280 {
		t.Fatalf("legacy gaming config lost: %+v", c.Widgets["gaming"])
	}
	if c.Widgets["stocks"].Width < 190 {
		t.Fatal("defaults not merged")
	}
}

func TestCompactGeometryIsPreserved(t *testing.T) {
	c := Defaults()
	w := c.Widgets["gaming"]
	w.Compact = true
	w.Height = 112
	w.NormalHeight = 420
	c.Widgets["gaming"] = w
	c.Normalize()
	if c.Widgets["gaming"].Height != GamingStripHeight || c.Widgets["gaming"].NormalHeight != 420 {
		t.Fatalf("compact gaming should migrate to the HUD and preserve its expanded height: %+v", c.Widgets["gaming"])
	}
}

func TestReplaceConfig(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), "c.json"), Config: Defaults()}
	original := s.Config.AccentHex
	next := Defaults()
	next.AccentHex = "#224466"
	if err := s.ReplaceConfig(next); err != nil {
		t.Fatal(err)
	}
	got, err := ReadJSON(s.Path)
	if err != nil || got.AccentHex != "#224466" {
		t.Fatalf("config import %v %#v", err, got)
	}
	if original == got.AccentHex {
		t.Fatal("not replaced")
	}
}

func TestLegacyNewsRestoredIndependentWithoutChangingWeather(t *testing.T) {
	p := filepath.Join(t.TempDir(), "legacy.json")
	raw := `{"version":62,"newsQuery":"台股 OR 半導體","widgets":{"weather":{"id":"weather","visible":true,"width":480,"height":590,"x":120,"y":130}}}`
	if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ReadJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Widgets["news"].Visible || c.Widgets["weather"].Width != 480 || c.Widgets["weather"].X != 120 {
		t.Fatalf("news not independent or weather geometry overwritten: %#v", c.Widgets)
	}
	if c.NewsQuery != "台股 OR 半導體" {
		t.Fatal("news query lost")
	}
}

func TestExistingStandaloneNewsPositionRetained(t *testing.T) {
	p := filepath.Join(t.TempDir(), "old.json")
	raw := `{"version":60,"widgets":{"news":{"id":"news","visible":true,"x":314,"y":216,"width":410,"height":440},"weather":{"id":"weather","visible":true,"x":50,"y":60,"width":480,"height":620}}}`
	if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ReadJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	if c.Widgets["news"].X != 314 || c.Widgets["weather"].X != 50 {
		t.Fatalf("separation changed positions: %#v", c.Widgets)
	}
}

func TestPickerPresetMigration(t *testing.T) {
	for _, tc := range []struct{ old, want int }{{70, 100}, {86, 100}, {99, 100}, {120, 125}, {143, 150}, {170, 150}, {191, 200}, {200, 200}, {158, 150}, {0, 150}} {
		c := Defaults()
		c.QuickPresetScale = tc.old
		c.Normalize()
		if c.QuickPresetScale != tc.want {
			t.Errorf("old %d -> %d, want %d", tc.old, c.QuickPresetScale, tc.want)
		}
	}
}

func TestLegacyTallCompactWeatherDoesNotBecomeBlackWindow(t *testing.T) {
	c := Defaults()
	w := c.Widgets["weather"]
	w.Height = 340
	w.Compact = true
	c.Widgets["weather"] = w
	c.Normalize()
	if c.Widgets["weather"].Compact {
		t.Fatal("mismatched compact/tall geometry survived")
	}
}

func TestMigrateLegacyManualGameTargetToNewAutomaticDefault(t *testing.T) {
	c := Defaults()
	c.Version = 70
	c.GameAutoTarget = false
	c.Normalize()
	if c.Version != Defaults().Version || !c.GameAutoTarget {
		t.Fatal("legacy manual selection blocked automatic capture")
	}
	c.GameAutoTarget = false
	c.Normalize()
	if c.GameAutoTarget {
		t.Fatal("explicit opt-out in current version was overwritten")
	}
}

func TestNewPickerStartsAt150AndKeepsExplicitChoices(t *testing.T) {
	if Defaults().QuickPresetScale != 150 {
		t.Fatal("new picker should open at 150%")
	}
	for _, pct := range []int{100, 125, 150, 200} {
		c := Defaults()
		c.QuickPresetScale = pct
		c.Normalize()
		if c.QuickPresetScale != pct {
			t.Fatalf("requested %d%% became %d%%", pct, c.QuickPresetScale)
		}
	}
}
