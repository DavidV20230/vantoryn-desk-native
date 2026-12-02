package main

import (
	"reflect"
	"testing"
)

func TestMarketPageSymbols(t *testing.T) {
	watch := []string{"A", "B", "C", "", "D", "A"}
	for _, tc := range []struct {
		selected   string
		page, size int
		want       []string
	}{
		{"D", 0, 2, []string{"D", "A", "B"}},
		{"C", 1, 2, []string{"C"}},
		{"A", 99, 2, []string{"A", "D"}},
		{"A", -5, 0, []string{"A"}},
	} {
		if got := marketPageSymbols(tc.selected, watch, tc.page, tc.size); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("got %v, want %v", got, tc.want)
		}
	}
	if got := marketPageSymbols("", nil, 500, 16); len(got) != 0 {
		t.Fatalf("empty list polled: %v", got)
	}
}
