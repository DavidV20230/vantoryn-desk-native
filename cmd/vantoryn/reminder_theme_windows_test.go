//go:build windows

package main

import (
	"strings"
	"testing"
)

func TestEveryReminderThemeHasDistinctEngraving(t *testing.T) {
	if len(reminderStamps) != len(studioThemes) {
		t.Fatalf("%d reminder stamps for %d desktop presets", len(reminderStamps), len(studioThemes))
	}
	seen := map[string]string{}
	for _, th := range studioThemes {
		if _, ok := reminderStamps[th.key]; !ok {
			t.Errorf("missing %s", th.key)
		}
		s := reminderThemeStamp(th.key)
		for _, row := range s {
			if len(row) != 9 || strings.Trim(row, ".#o") != "" {
				t.Errorf("%s: invalid row %q", th.key, row)
			}
		}
		silhouette := strings.ReplaceAll(strings.Join(s[:], ""), "o", "#")
		if last := seen[silhouette]; last != "" {
			t.Errorf("same geometry for %s and %s", last, th.key)
		}
		seen[silhouette] = th.key
	}
	if reminderThemeStamp("unrecognized") != reminderThemeStamp("ink") {
		t.Error("invalid theme must use ink")
	}
}
