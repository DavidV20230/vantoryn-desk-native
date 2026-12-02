package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"reflect"
	"testing"
	"time"
)

func TestC30TodoPriorityMatchesCompactAndDetailed(t *testing.T) {
	x := []state.Todo{{Title: "ordinary"}, {Title: "done", Done: true, Priority: true}, {Title: "star", Priority: true}, {Title: "another star", Priority: true}}
	for _, v := range []struct {
		filter int
		want   []int
	}{{0, []int{2, 3, 0, 1}}, {1, []int{2, 3, 0}}, {2, []int{1}}, {3, []int{2, 3}}} {
		if got := todoOrderedIndices(x, v.filter); !reflect.DeepEqual(got, v.want) {
			t.Fatalf("filter %d: %v", v.filter, got)
		}
	}
	if nextTodoIndex(x) != 2 || nextTodoIndex(x[1:2]) != -1 || nextTodoIndex(x[:1]) != 0 {
		t.Fatal("wrong compact row")
	}
	for i := 0; i < 4; i++ {
		r := todoTabRect(296, i)
		if r.W < 53 || r.X < 15 || r.X+r.W > 281 || (i > 0 && r.X < todoTabRect(296, i-1).X+todoTabRect(296, i-1).W) {
			t.Fatalf("%+v", r)
		}
	}
}
func TestC30DailyFocusRollover(t *testing.T) {
	d := time.Date(2026, 11, 26, 23, 55, 0, 0, time.FixedZone("TW", 8*3600))
	cfg := state.Config{FocusCompleted: 7}
	recordFocusFinish(&cfg, d, 1500)
	recordFocusFinish(&cfg, d.Add(time.Minute), 900)
	if got := dailyFocusLabel(cfg, d); got != "今日 2 輪 · 40 分" || cfg.FocusCompleted != 9 {
		t.Fatal(got, cfg.FocusCompleted)
	}
	tomorrow := d.Add(10 * time.Minute)
	if got := dailyFocusLabel(cfg, tomorrow); got != "今日 0 輪 · 0 分" {
		t.Fatal(got)
	}
	recordFocusFinish(&cfg, tomorrow, 3000)
	if got := dailyFocusLabel(cfg, tomorrow); got != "今日 1 輪 · 50 分" || cfg.FocusCompleted != 10 {
		t.Fatal(got, cfg.FocusCompleted)
	}
}
