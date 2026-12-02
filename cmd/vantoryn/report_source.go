package main

import (
	"os"
	"path/filepath"
)

func bundledSourceDir(executable string) string {
	if executable == "" {
		return ""
	}
	dir := filepath.Join(filepath.Dir(executable), "Source")
	info, err := os.Stat(filepath.Join(dir, "go.mod"))
	if err != nil || info.IsDir() {
		return ""
	}
	return dir
}
