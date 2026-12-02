package main

import (
	"strings"
	"testing"
	"time"
)

func TestClockControlsFitWithoutOverlap(t *testing.T) {
	for _, width := range []int{300, 350, 500} {
		editX, saveX, saveW, toggleX, toggleW := clockControlBounds(width)
		if editX+84 >= saveX || saveX+saveW >= toggleX || toggleX+toggleW > width-16 {
			t.Fatalf("clock controls overlap at width %d: %d %d %d %d %d", width, editX, saveX, saveW, toggleX, toggleW)
		}
	}
}

func TestNextAlarmLabel(t *testing.T) {
	now := time.Date(2026, 11, 16, 23, 30, 0, 0, time.Local)
	if got := nextAlarmLabel(now, "08:00"); !strings.HasPrefix(got, "明天") {
		t.Fatalf("expected next day: %q", got)
	}
	if got := nextAlarmLabel(now, "23:59"); !strings.HasPrefix(got, "今天") {
		t.Fatalf("expected same day: %q", got)
	}
}
