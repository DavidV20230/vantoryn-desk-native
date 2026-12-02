package state

import (
	"errors"
	"path/filepath"
	"strings"
	"unicode"
)

const MaxPersonalBackgrounds = 36

type PersonalBackground struct {
	Path string `json:"path"`
	Name string `json:"name,omitempty"`
}

func IsPersonalBackgroundPath(path string) bool {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(path))) {
	case ".png", ".jpg", ".jpeg":
		return true
	}
	return false
}

func EqualPersonalBackground(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func personalBackgroundName(name string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name))
	if len([]rune(name)) > 120 {
		name = string([]rune(name)[:120])
	}
	return name
}

func LegacyPersonalBackgroundName(path string) string {
	name := filepath.Base(path)
	// Old content-addressed file names are implementation details, not labels.
	if strings.HasPrefix(strings.ToLower(name), "background-") {
		return ""
	}
	return personalBackgroundName(name)
}

func (c Config) PersonalBackgroundIndex(path string) int {
	for i, item := range c.PersonalBackgrounds {
		if EqualPersonalBackground(path, item.Path) {
			return i
		}
	}
	return -1
}

func (c *Config) AddPersonalBackground(item PersonalBackground) (int, error) {
	item.Path = strings.TrimSpace(item.Path)
	if !IsPersonalBackgroundPath(item.Path) {
		return -1, errors.New("invalid personal background path")
	}
	item.Name = personalBackgroundName(item.Name)
	if p := c.PersonalBackgroundIndex(item.Path); p >= 0 {
		if c.PersonalBackgrounds[p].Name == "" && item.Name != "" {
			c.PersonalBackgrounds[p].Name = item.Name
		}
		return p, nil
	}
	if len(c.PersonalBackgrounds) >= MaxPersonalBackgrounds {
		return -1, errors.New("personal background library is full")
	}
	c.PersonalBackgrounds = append(c.PersonalBackgrounds, item)
	return len(c.PersonalBackgrounds) - 1, nil
}

func (c *Config) SelectPersonalBackground(path string) bool {
	i := c.PersonalBackgroundIndex(path)
	if i < 0 {
		return false
	}
	c.BackgroundPath = c.PersonalBackgrounds[i].Path
	c.ComicBackdrop = ""
	return true
}

// Remove only a library entry. Other widgets may still use the same managed
// bytes; this is deliberately not a file operation or recursive cleanup.
func (c *Config) RemovePersonalBackground(path string) bool {
	i := c.PersonalBackgroundIndex(path)
	if i < 0 {
		return false
	}
	if EqualPersonalBackground(c.BackgroundPath, c.PersonalBackgrounds[i].Path) {
		c.BackgroundPath = "none"
		if c.ComicBackdrop == "" {
			c.ComicBackdrop = "match"
		}
	}
	c.PersonalBackgrounds = append(c.PersonalBackgrounds[:i], c.PersonalBackgrounds[i+1:]...)
	return true
}

func (c *Config) normalizePersonalBackgrounds() {
	items := c.PersonalBackgrounds
	c.PersonalBackgrounds = nil
	// Retain the remembered personal picture even if an older app or an
	// imported config has no library list (or that list is at capacity).
	if IsPersonalBackgroundPath(c.BackgroundPath) && len(items) >= MaxPersonalBackgrounds {
		c.AddPersonalBackground(PersonalBackground{Path: c.BackgroundPath, Name: LegacyPersonalBackgroundName(c.BackgroundPath)})
	}
	for _, item := range items {
		c.AddPersonalBackground(item)
	}
	if IsPersonalBackgroundPath(c.BackgroundPath) && c.PersonalBackgroundIndex(c.BackgroundPath) < 0 {
		c.AddPersonalBackground(PersonalBackground{Path: c.BackgroundPath, Name: LegacyPersonalBackgroundName(c.BackgroundPath)})
	}
}
