package main

import "testing"

func TestNewsLayoutHitRowsNoOverlaps(t *testing.T) {
	for _, height := range []int{245, 325, 475, 620} {
		rows := newsVisibleRows(height)
		for i := 0; i < rows; i++ {
			y := newsListTop + i*newsRowStep + newsCardHeight/2
			if y < height-newsFooter && newsRowAt(y, height) != i {
				t.Fatalf("news row %d height %d not clickable", i, height)
			}
		}
		if newsRowAt(99, height) != -1 {
			t.Fatal("search region must not click news")
		}
	}
}

func TestFloatingWindowsStableAndClamped(t *testing.T) {
	x, y := clampFloatingPosition(120, 235, 400, 300, 0, 0, 1024, 768)
	if x != 120 || y != 235 {
		t.Fatal("valid saved coordinates changed")
	}
	x, y = clampFloatingPosition(3000, -250, 400, 300, 0, 0, 1024, 768)
	if x != 624 || y != 0 {
		t.Fatalf("unexpected clamp %d,%d", x, y)
	}
}
