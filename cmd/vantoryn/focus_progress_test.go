package main

import "testing"

func TestFocusProgressUsesCurrentPhaseLength(t *testing.T) {
	for _, tc := range []struct {
		remaining, phase int
		want             float64
	}{
		{1500, 1500, 0}, {750, 1500, .5}, {0, 1500, 1},
		{900, 900, 0}, {450, 900, .5}, {600, 300, 0}, {-1, 300, 1}, {10, 0, 0},
	} {
		if got := focusProgress(tc.remaining, tc.phase); got != tc.want {
			t.Fatalf("remaining=%d phase=%d got=%v want=%v", tc.remaining, tc.phase, got, tc.want)
		}
	}
}

func TestLongBreakCadence(t *testing.T) {
	for _, completed := range []int{1, 2, 3, 5} {
		if got := focusBreakMinutes(completed, 5, 15, 4); got != 5 {
			t.Fatalf("completion %d should use short break, got %d", completed, got)
		}
	}
	if got := focusBreakMinutes(4, 5, 15, 4); got != 15 {
		t.Fatalf("fourth completion should use long break, got %d", got)
	}
}
