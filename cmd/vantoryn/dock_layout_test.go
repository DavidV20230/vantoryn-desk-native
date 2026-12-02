package main

import "testing"

func TestDockExactlyThreeActionsAndNoScroll(t *testing.T) {
	for _, width := range []int{230, 238, 268, 340, 520} {
		g := makeDockGeometry(width)
		if g.DocHeight > 174 {
			t.Fatalf("dock taller than compact default: %d", g.DocHeight)
		}
		for i, r := range g.Actions {
			if r.X < 0 || r.X+r.W > max(238, width) || r.Y < 56 || r.Y+r.H > 174 {
				t.Fatalf("invalid action %d at width %d: %+v", i, width, r)
			}
			if kind, j := dockHit(g, r.X+r.W/2, r.Y+r.H/2); kind != "action" || j != i {
				t.Fatalf("hit action %d got %s %d", i, kind, j)
			}
			for k, other := range g.Actions {
				if i != k && r.Y < other.Y+other.H && other.Y < r.Y+r.H {
					t.Fatalf("action overlaps %d with %d", i, k)
				}
			}
		}
	}
}

func TestDockTitleIsNotClickable(t *testing.T) {
	g := makeDockGeometry(268)
	if kind, _ := dockHit(g, 40, 20); kind != "" {
		t.Fatal("title should drag, not activate")
	}
}
