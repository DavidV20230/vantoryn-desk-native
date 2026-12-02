package weather

import "testing"

func TestLocalPlacesSingleCharacterOffersNearbyChoices(t *testing.T) {
	choices := LocalPlaces("彰")
	if len(choices) < 4 {
		t.Fatalf("expected Changhua-area suggestions, got %d", len(choices))
	}
	for _, choice := range choices {
		if choice.Name == "台北" {
			t.Fatal("unrelated place in Changhua suggestions")
		}
	}
}
