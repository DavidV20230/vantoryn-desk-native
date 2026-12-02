package main

import (
	"reflect"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestC29RestoreTodoPreservesOrderAndFlags(t *testing.T) {
	a := state.Todo{Title: "甲"}
	b := state.Todo{Title: "乙", Done: true, Priority: true}
	c := state.Todo{Title: "丙"}
	if got := restoreDeletedTodo([]state.Todo{a, c}, todoDeletion{b, 1, true}); !reflect.DeepEqual(got, []state.Todo{a, b, c}) {
		t.Fatal(got)
	}
	if got := restoreDeletedTodo(nil, todoDeletion{b, 5, true}); !reflect.DeepEqual(got, []state.Todo{b}) {
		t.Fatal(got)
	}
}
func TestC29IndependentHitRegions(t *testing.T) {
	for _, w := range []int{296, 320, 360, 640} {
		g := noteToolbarLayout(w, 190)
		rs := append(g.colors[:], g.actions[:]...)
		prev := 0
		for _, r := range rs {
			if r.X < prev || r.X+r.W > w-10 || r.W < 18 || r.Y <= 130 || r.Y+r.H > 180 {
				t.Fatalf("w=%d, prev=%d, rect=%+v", w, prev, r)
			}
			prev = r.X + r.W
		}
		todo := todoRowLayout(w, 157)
		if todo.toggle.X+todo.toggle.W > todo.priority.X || todo.priority.X+todo.priority.W > todo.remove.X {
			t.Fatal(todo)
		}
		f := focusLayoutFor(w, 402)
		if f.taskEdit.X+f.taskEdit.W > f.preset.X || f.preset.X+f.preset.W > f.task.X+f.task.W {
			t.Fatal(f)
		}
	}
}
