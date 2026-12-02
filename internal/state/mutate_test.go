package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAnimationMutationDoesNotWriteSynchronously(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := &Store{Path: path, Config: Defaults()}
	store.Mutate(func(c *Config) { c.QuickPresetScale = 125 })
	if store.Snapshot().QuickPresetScale != 125 {
		t.Fatal("in-memory zoom not applied")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("animation write blocked UI thread")
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("final zoom not persisted", err)
	}
}

func TestFailedNoteSaveKeepsDraftForRetry(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-directory")
	if err := os.WriteFile(blocker, []byte("block"), 0600); err != nil {
		t.Fatal(err)
	}
	store := &Store{Path: filepath.Join(blocker, "config.json"), Config: Defaults()}
	if err := store.Update(func(c *Config) { c.NoteText = "未保存的筆記" }); err == nil {
		t.Fatal("expected save failure")
	}
	if store.Snapshot().NoteText != "未保存的筆記" {
		t.Fatal("draft disappeared after save failure")
	}
	store.Path = filepath.Join(dir, "config.json")
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	got, err := ReadJSON(store.Path)
	if err != nil || got.NoteText != "未保存的筆記" {
		t.Fatalf("retry did not persist draft: %+v, %v", got, err)
	}
}
