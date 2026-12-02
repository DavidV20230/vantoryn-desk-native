package main

import (
	"testing"
	"time"
)

func TestStudioButtonTravelFitsAndVaries(t *testing.T) {
	r := pickerRect{11, 14, 108, 34}
	pressed := map[pickerRect]bool{}
	temps := map[time.Duration]bool{}
	for _, v := range studioThemes {
		tm := studioTiming(v.key)
		if tmp := tm.release; temps[tmp] || tmp <= tm.hover {
			t.Fatal(v.key, tm)
		}
		temps[tm.release] = true
		rest, down := studioCap(v.key, r, false, false, -1), studioCap(v.key, r, true, true, -1)
		if down == rest {
			t.Fatal(v.key, "no physical pressed response")
		}
		pressed[down] = true
		for _, box := range []pickerRect{r, {15, 20, 14, 12}, {0, 0, 28, 17}} {
			for i := -1; i <= 100; i++ {
				c := studioCap(v.key, box, true, false, float64(i)/100)
				if c.W < 1 || c.H < 1 || intersectComicRect(c, box) != c {
					t.Fatal(v.key, i, c)
				}
			}
		}
	}
	if len(pressed) < 7 {
		t.Fatal("physical cap response too similar", pressed)
	}
}
func TestStudioAnimStopsAndCancelClears(t *testing.T) {
	now := time.Now()
	tempo := studioTiming("mochi")
	if t0, ok := motionProgress(now.Add(tempo.release/2), now, tempo.release); !ok || t0 < .49 || t0 > .51 {
		t.Fatal(t0, ok)
	}
	if _, ok := motionProgress(now.Add(tempo.release), now, tempo.release); ok {
		t.Fatal("expired animation")
	}
	r := pickerRect{0, 0, 55, 34}
	m := comicMotion{hot: r, held: r, flash: r, start: now, hoverAt: now}
	m.cancel()
	if m.hot.W > 0 || m.held.W > 0 || m.flash.W > 0 || m.beat(now) > 0 || !m.hoverAt.IsZero() {
		t.Fatal(m)
	}
}
