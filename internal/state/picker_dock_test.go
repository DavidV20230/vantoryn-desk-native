package state

import (
	"path/filepath"
	"testing"
)

func TestC163DockIsRequiredThroughLoaderAndBulkUpdates(t *testing.T) {
	cfg := Defaults()
	disable := func(c *Config) {
		for id, w := range c.Widgets {
			w.Visible = false
			c.Widgets[id] = w
		}
	}
	disable(&cfg)
	cfg.Normalize()
	if !cfg.Widgets["dock"].Visible || cfg.Widgets["clock"].Visible {
		t.Fatal("legacy clear did not preserve exactly the dock")
	}
	s := &Store{Config: cfg, Path: filepath.Join(t.TempDir(), "config.json")}
	s.Mutate(disable)
	if !s.Snapshot().Widgets["dock"].Visible {
		t.Fatal("in-memory clear hid the required dock")
	}
	if err := s.Update(disable); err != nil {
		t.Fatal(err)
	}
	saved, err := ReadJSON(s.Path)
	if err != nil || !saved.Widgets["dock"].Visible || saved.Widgets["gaming"].Visible {
		t.Fatalf("bulk update: %v %v", saved.Widgets["dock"].Visible, err)
	}
}
