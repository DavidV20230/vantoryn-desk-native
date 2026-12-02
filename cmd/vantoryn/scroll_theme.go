package main

import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"

func scrollbarSelection(c state.Config) string {
	if c.ScrollbarHex != "" {
		return c.ScrollbarHex
	}
	return c.AccentHex
}
