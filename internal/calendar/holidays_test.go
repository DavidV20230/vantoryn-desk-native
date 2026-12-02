package calendar

import (
	"testing"
	"time"
)

func TestOfficialLunarDatesAndReplacement(t *testing.T) {
	for _, tc := range []struct {
		date, name string
		off        bool
	}{
		{"2026-02-17", "春節", true},
		{"2026-06-19", "端午節", true},
		{"2027-09-15", "中秋節", true},
		{"2027-10-11", "補假", true},
	} {
		date, _ := time.Parse("2006-01-02", tc.date)
		got := On(date)
		if got.Name != tc.name || got.DayOff != tc.off || !got.Official {
			t.Fatalf("%s: %+v", tc.date, got)
		}
	}
}

func TestUnpublishedYearDoesNotInventLunarHoliday(t *testing.T) {
	date, _ := time.Parse("2006-01-02", "2028-02-17")
	if got := On(date); got.Name != "" || got.DayOff {
		t.Fatalf("invented 2028 holiday: %+v", got)
	}
	date, _ = time.Parse("2006-01-02", "2028-10-10")
	if got := On(date); got.Name != "國慶日" || got.DayOff || got.Official {
		t.Fatalf("fixed observance should not imply a day off: %+v", got)
	}
}
