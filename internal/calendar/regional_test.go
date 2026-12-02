package calendar

import (
	"testing"
	"time"
)

func TestTaiwanOfficeCalendarNotAppliedAbroad(t *testing.T) {
	d := time.Date(2026, 10, 10, 12, 0, 0, 0, time.UTC)
	if f := OnRegion(d, "TW"); f.Name == "" || !f.Official {
		t.Fatal(f)
	}
	for _, cc := range []string{"US", "JP", "CN", "GB", "DE", "FR", "KR", "ID", "IN", "BR", "ZA", "SG", "AU", "NZ", "SA", "SE", "MX", ""} {
		if OnRegion(d, cc) != (Festival{}) {
			t.Fatal(cc)
		}
	}
}
