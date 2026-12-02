package main

import (
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestYouTubeOfficialDestinations(t *testing.T) {
	ok := map[string]string{
		"":               "",
		"文具 開箱 & review": "https://m.youtube.com/results?search_query=%E6%96%87%E5%85%B7+%E9%96%8B%E7%AE%B1+%26+review",
		"https://youtu.be/dQw4w9WgXcQ?si=tracking&t=9": "https://m.youtube.com/watch?t=9&v=dQw4w9WgXcQ",
		"youtube.com/shorts/dQw4w9WgXcQ":               "https://m.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://www.youtube.com/playlist?list=PLdemo": "https://m.youtube.com/playlist?list=PLdemo",
		"https://www.youtube.com/":                     state.YouTubeHome,
	}
	for raw, want := range ok {
		got, allowed := youtubeInputDestination(raw)
		if got != want || allowed != (want != "") {
			t.Errorf("%q: got %q/%t want %q", raw, got, allowed, want)
		}
	}
	for _, raw := range []string{"https://youtube.com.evil.example/watch?v=dQw4w9WgXcQ", "https://www.youtube.com@evil.example", "https://www.youtube.com:444/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/redirect?q=https://example.org", "file:///C:/private", "//evil.test/x", "https://youtu.be/not-valid", "http://youtu.be/dQw4w9WgXcQ"} {
		if got, yes := youtubeInputDestination(raw); yes {
			t.Errorf("unexpected route for %q: %q", raw, got)
		}
	}
}
func TestYouTubeNativeToolbarFitsMinAndFull(t *testing.T) {
	for _, w := range []int{270, 300, 400, 583, 584, 724, 1200} {
		for _, h := range []int{270, 500, 800} {
			g := youtubeLayout(w, h)
			rows := []pickerRect{g.home, g.reload, g.account, g.field, g.submit}
			for i, r := range rows {
				if r.X < 0 || r.X+r.W > w || r.Y < 60 || r.Y+r.H > g.body.Top || r.W < 1 || r.H < 1 {
					t.Errorf("%dx%d bad toolbar element %v", w, h, r)
				}
				for _, q := range rows[:i] {
					if rectsIntersect(r, q) {
						t.Errorf("%dx%d overlap %v %v", w, h, r, q)
					}
				}
			}
			if g.body.Left < 0 || g.body.Right > w || g.body.Bottom > h || g.body.Bottom-g.body.Top < 45 {
				t.Fatalf("%dx%d bad body %+v", w, h, g.body)
			}
		}
	}
}

func TestYouTubePlayerUsesOnlyLocalShellForPlayableLinks(t *testing.T) {
	checks := map[string]string{
		"https://youtu.be/dQw4w9WgXcQ?t=1m30s":         "https://vantoryndesk.example/index.html?lang=zh-Hant&start=90&v=dQw4w9WgXcQ",
		"https://www.youtube.com/playlist?list=PLdemo": "https://vantoryndesk.example/index.html?lang=zh-Hant&list=PLdemo",
		"https://youtube.com/shorts/dQw4w9WgXcQ":       "https://vantoryndesk.example/index.html?lang=zh-Hant&v=dQw4w9WgXcQ",
	}
	for raw, want := range checks {
		if got, ok := youtubePlayerDestination(raw, "zh-TW"); !ok || got != want {
			t.Fatalf("%s: %s/%t", raw, got, ok)
		}
	}
	for _, raw := range []string{state.YouTubeHome, "https://www.youtube.com/results?search_query=demo", "https://www.youtube.com/playlist?list=%3Cbad%3E", "https://youtube.com.evil.example/watch?v=dQw4w9WgXcQ"} {
		if got, ok := youtubePlayerDestination(raw, "ja"); ok {
			t.Fatalf("unexpected embedded route: %s", got)
		}
	}
}
