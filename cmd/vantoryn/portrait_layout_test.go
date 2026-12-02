package main

import "testing"

func TestCenteredArtworkAndSeparatePreviewButton(t *testing.T) {
	for _, s := range [][3]int{{660, 400, 75}, {900, 510, 100}, {1350, 765, 150}, {1680, 860, 125}} {
		g := pickerLayout(s[0], s[1], float64(s[2]), 17)
		card := g.mimiCardRect()
		pill := mimiCardTogglePill(card)
		message := pill.Y
		r := mimiCardArtwork(card, message)
		if absPortraitDelta((2*r.X+r.W)-(2*card.X+card.W)) > 1 || r.Y+r.H > message-8 {
			t.Fatalf("%v %+v %+v", s, card, r)
		}
		p := g.studioPhotoRect()
		if s[0] == 900 && p.W == 0 {
			t.Fatal("missing standard preview")
		}
		lang := g.languageButtonRect()
		if !card.contains(pill.X, pill.Y) || !card.contains(pill.X+pill.W-1, pill.Y+pill.H-1) || card.Y+card.H > lang.Y {
			t.Fatal("right rail overlap", card, pill, lang)
		}
		if p.W > 0 && (card.Y+card.H > p.Y || p.Y+p.H > lang.Y || studioPhotoButton(p).Y <= p.Y) {
			t.Fatal(card, p)
		}
	}
}
func absPortraitDelta(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
