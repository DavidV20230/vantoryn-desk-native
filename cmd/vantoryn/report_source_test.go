package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBundledSourceDirRequiresMatchingSourceTree(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "VantorynDesk.exe")
	if got := bundledSourceDir(exe); got != "" {
		t.Fatalf("missing source should not open: %q", got)
	}
	source := filepath.Join(dir, "Source")
	if err := os.Mkdir(source, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "go.mod"), []byte("module example.test/source\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := bundledSourceDir(exe); got != source {
		t.Fatalf("bundled source path = %q, want %q", got, source)
	}
}
