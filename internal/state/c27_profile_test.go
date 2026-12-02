package state

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOpenSourceProfileDoesNotImportPriorSettings(t *testing.T) {
	home := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", home)
	} else if runtime.GOOS == "darwin" {
		t.Setenv("HOME", home)
		home = filepath.Join(home, "Library", "Application Support")
	} else {
		t.Setenv("XDG_CONFIG_HOME", home)
	}
	old := filepath.Join(home, previousTestProfile, "config.json")
	if err := os.MkdirAll(filepath.Dir(old), 0700); err != nil {
		t.Fatal(err)
	}
	original := []byte(`{"version":70,"weatherQuery":"彰化市","noteText":"保留我的配置"}`)
	if err := os.WriteFile(old, original, 0600); err != nil {
		t.Fatal(err)
	}
	s, imported, err := Open()
	if err != nil || imported {
		t.Fatalf("Open: imported=%v err=%v", imported, err)
	}
	if filepath.Dir(s.Path) != filepath.Join(home, testProfile) || s.Snapshot().NoteText == "保留我的配置" {
		t.Fatalf("wrong test profile: %s %q", s.Path, s.Snapshot().NoteText)
	}
	if err := s.Update(func(c *Config) { c.NoteText = "新版" }); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(old)
	if err != nil || string(got) != string(original) {
		t.Fatalf("old settings changed: %s %v", got, err)
	}
}
