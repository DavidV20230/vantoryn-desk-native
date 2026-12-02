package state

import "testing"

func TestNormalizeUIFontPercent(t *testing.T) {
	for in, want := range map[int]int{-200: 100, 0: 100, 100: 100, 115: 115, 130: 130, 400: 100} {
		c := Defaults()
		c.UIFontPercent = in
		c.Normalize()
		if c.UIFontPercent != want {
			t.Errorf("%d => %d, want %d", in, c.UIFontPercent, want)
		}
	}
}
