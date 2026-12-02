package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackgroundImportCopiesAndKeepsOriginal(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "photo.png")
	dstDir := filepath.Join(root, "settings", "backgrounds")
	if err := os.WriteFile(src, []byte("sample-image-bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	copied, err := importBackgroundCopy(src, dstDir)
	if err != nil {
		t.Fatal(err)
	}
	if copied == src {
		t.Fatal("background was not copied")
	}
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(copied)
	if err != nil || string(data) != "sample-image-bytes" {
		t.Fatalf("background missing after source removed: %s %v", data, err)
	}
}
func TestBackgroundImportRejectsUnsupported(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "a.txt")
	os.WriteFile(src, []byte("not image"), 0600)
	if _, err := importBackgroundCopy(src, filepath.Join(root, "target")); err == nil {
		t.Fatal("invalid extension accepted")
	}
}
