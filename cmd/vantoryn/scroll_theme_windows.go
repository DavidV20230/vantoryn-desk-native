package main

import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"

func scrollbarThumb(c state.Config, fallback uintptr) uintptr {
	if c.ScrollbarHex == "" {
		return fallback
	}
	return colorhex(c.ScrollbarHex)
}
