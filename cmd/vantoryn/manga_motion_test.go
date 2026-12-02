package main

import (
	"testing"
	"time"
)

func TestComicInputTransitions(t *testing.T) {
	a := pickerRect{10, 20, 70, 30}
	b := pickerRect{90, 20, 34, 30}
	m := comicMotion{zones: []pickerRect{a, b}}
	now := time.Now()
	if !m.move(15, 25) || m.hot != a || m.move(19, 26) {
		t.Fatal("hover redraw must be scoped to the target")
	}
	if !m.press(18, 26) || m.held != a {
		t.Fatal("press target")
	}
	if draw, animate := m.release(91, 27, now, true); !draw || animate || m.held.W != 0 {
		t.Fatal("released different target")
	}
	m.press(91, 27)
	if _, animate := m.release(91, 27, now, true); !animate || m.flash != b || m.beat(now) != 12 || m.beat(now.Add(comicBeatDuration)) != 0 {
		t.Fatal("release accent")
	}
	m = comicMotion{zones: []pickerRect{a}}
	m.press(16, 25)
	if _, animate := m.release(16, 25, now, false); animate || m.beat(now) != 0 {
		t.Fatal("reduced animation")
	}
}
func TestComicClipUsesViewport(t *testing.T) {
	r := intersectComicRect(pickerRect{96, 50, 30, 30}, pickerRect{0, 60, 110, 180})
	if r != (pickerRect{96, 60, 14, 20}) || r.contains(100, 59) || !r.contains(109, 79) {
		t.Fatal(r)
	}
}
