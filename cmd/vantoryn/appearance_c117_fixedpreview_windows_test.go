//go:build windows

package main

import "testing"

func TestC117ButtonPreviewAnchored(t *testing.T) {
	r := pickerRect{14, 30, 150, 44}
	for _, theme := range studioThemes {
		rest := studioButtonStateCap(theme.key, r, studioInput{enter: 1, release: -1}, true)
		for _, s := range []studioInput{{hot: true, enter: .4, release: .6}, {hot: true, down: true, enter: .2, release: .8}} {
			if got := studioButtonStateCap(theme.key, r, s, true); got != rest {
				t.Fatalf("%s preview jumps: %+v -> %+v", theme.key, rest, got)
			}
		}
	}
}
