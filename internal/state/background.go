package state

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Only remove the known blue test fixture during the one-time migration.
func legacyTestWallpaper(path string) bool {
	name := filepath.Base(path)
	if !strings.EqualFold(name, "background-42b18ba483ae1a1d8c1f46c9.png") && !strings.EqualFold(name, "qa-portrait.png") {
		return false
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 8192 {
		return false
	}
	b, err := os.ReadFile(path)
	return err == nil && fmt.Sprintf("%x", sha256.Sum256(b)) == "42b18ba483ae1a1d8c1f46c916a4b2e45b319a9cfabe85ec1139c96bc9353346"
}

// ApplySharedBackground replaces every explicit widget background: the owner
// defines shared as a single image used by ALL native utility widgets.
func (c *Config) ApplySharedBackground(path string) {
	c.BackgroundPath = path
	for id, w := range c.Widgets {
		w.BackgroundPath = ""
		c.Widgets[id] = w
	}
}
func (c *Config) ApplyWidgetBackground(id, path string) bool {
	w, found := c.Widgets[id]
	if !found || id == "web_add" {
		return false
	}
	w.BackgroundPath = path
	c.Widgets[id] = w
	return true
}
func (c Config) ResolvedBackground(id string) string {
	if w, found := c.Widgets[id]; found && w.BackgroundPath != "" {
		return w.BackgroundPath
	}
	return c.BackgroundPath
}

// BackgroundAlpha applies transparency to the wallpaper image layer only.
// Buttons, labels, charts and the native window itself remain fully opaque.
func (c Config) BackgroundAlpha(id string) uint8 {
	alpha := c.GlobalOpacity
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 255 {
		alpha = 255
	}
	if w, ok := c.Widgets[id]; ok && w.Opacity >= 0 && w.Opacity < alpha {
		alpha = w.Opacity
	}
	return uint8(alpha)
}
