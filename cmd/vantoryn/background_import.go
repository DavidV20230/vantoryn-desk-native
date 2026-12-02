package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Older test builds stored absolute links to the original image. Adopt every
// reachable image into the independent settings folder before any window opens.
func repairBackgroundAssets(s *state.Store) error {
	managed := filepath.Join(filepath.Dir(s.Path), "backgrounds")
	c := s.Snapshot()
	changed := false
	resolve := func(path string) string {
		if path == "" || path == "builtin" || path == "none" {
			return path
		}
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			if strings.EqualFold(filepath.Clean(filepath.Dir(path)), filepath.Clean(managed)) {
				return path
			}
			if adopted, err := importBackgroundCopy(path, managed); err == nil {
				changed = true
				return adopted
			}
			return path
		}
		fallback := filepath.Join(managed, filepath.Base(path))
		if info, err := os.Stat(fallback); err == nil && !info.IsDir() {
			changed = true
			return fallback
		}
		// A temporarily unavailable drive or cloud file may come back later.
		// Preserve its identity so reopening never commits a permanent plain background.
		return path
	}
	legacyName := state.LegacyPersonalBackgroundName(c.BackgroundPath)
	c.BackgroundPath = resolve(c.BackgroundPath)
	for i, item := range c.PersonalBackgrounds {
		next := resolve(item.Path)
		if next != item.Path && item.Name == "" {
			item.Name = state.LegacyPersonalBackgroundName(item.Path)
		}
		c.PersonalBackgrounds[i] = state.PersonalBackground{Path: next, Name: item.Name}
	}
	if state.IsPersonalBackgroundPath(c.BackgroundPath) {
		i := c.PersonalBackgroundIndex(c.BackgroundPath)
		if i < 0 || (c.PersonalBackgrounds[i].Name == "" && legacyName != "") {
			if _, err := c.AddPersonalBackground(state.PersonalBackground{Path: c.BackgroundPath, Name: legacyName}); err == nil {
				changed = true
			}
		}
	}
	if c.BackgroundPath != "" && c.BackgroundPath != "none" && c.BackgroundPath != "builtin" {
		// Protect the selected picker photo separately from the path stored in JSON.
		// Only restore bytes matching the content-addressed name of that very photo.
		recovery := filepath.Join(managed, "recovery", filepath.Base(c.BackgroundPath))
		if file, err := os.Stat(c.BackgroundPath); err == nil {
			if backup, err := os.Stat(recovery); err != nil || backup.Size() != file.Size() {
				_, _ = importBackgroundCopy(c.BackgroundPath, filepath.Dir(recovery))
			}
		} else {
			if p, e := importBackgroundCopy(recovery, managed); e == nil && filepath.Base(p) == filepath.Base(c.BackgroundPath) {
				c.BackgroundPath, changed = p, true
			}
		}
	}
	if c.BackgroundPath == "" {
		c.BackgroundPath = "none"
		changed = true
	}
	for id, w := range c.Widgets {
		w.BackgroundPath = resolve(w.BackgroundPath)
		c.Widgets[id] = w
	}
	if changed {
		return s.ReplaceConfig(c)
	}
	return nil
}

// importBackgroundCopy stores the selected original within the app's settings
// directory. A wallpaper must not disappear if the source photo is moved, and
// copying it must not change the original. Identical files share one copy.
func importBackgroundCopy(original, directory string, beforeSave ...func([]byte, string) error) (string, error) {
	ext := strings.ToLower(filepath.Ext(original))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
		return "", errors.New("背景僅支援 PNG、JPG")
	}
	file, err := os.Open(original)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if info.IsDir() || info.Size() <= 0 || info.Size() > 64<<20 {
		return "", errors.New("背景圖片超過 64 MB 或檔案無效")
	}
	data, err := io.ReadAll(io.LimitReader(file, 64<<20+1))
	if err != nil {
		return "", err
	}
	if len(data) == 0 || len(data) > 64<<20 {
		return "", errors.New("背景圖片大小無效")
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	dst := filepath.Join(directory, fmt.Sprintf("background-%x%s", sum[:12], ext))
	if len(beforeSave) > 0 {
		if err := beforeSave[0](data, dst); err != nil {
			return "", err
		}
	}
	if stored, err := os.Stat(dst); err == nil && stored.Size() == int64(len(data)) {
		return dst, nil
	}
	tmp, err := os.CreateTemp(directory, "background-import-*")
	if err != nil {
		return "", err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(0600); err == nil {
		_, err = tmp.Write(data)
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "", err
	}
	if err := os.Rename(name, dst); err != nil {
		return "", err
	}
	return dst, nil
}
