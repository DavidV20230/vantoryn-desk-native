package weather

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGlobalWeatherLocalAndQualifiedPlaces(t *testing.T) {
	for _, tc := range []struct{ query, locale, name, tz string }{
		{"Taipei", "zh-TW", "台北", "Asia/Taipei"},
		{"紐約", "en", "New York", "America/New_York"},
		{"东京", "ja", "東京", "Asia/Tokyo"},
		{"東京", "zh-CN", "东京", "Asia/Tokyo"},
		{"London", "ja", "ロンドン", "Europe/London"},
		{"Los Angeles, California", "en", "Los Angeles", "America/Los_Angeles"},
	} {
		got := LocalPlacesLocale(tc.query, tc.locale)
		if len(got) == 0 || got[0].Name != tc.name || got[0].Timezone != tc.tz {
			t.Fatalf("%+v => %+v", tc, got)
		}
	}
	if match := LocalPlacesLocale("日本", "en"); len(match) < 3 || match[0].CountryCode != "JP" {
		t.Fatal("Country suggestions must allow city choice", match)
	}
	for _, p := range quickPlaces {
		for _, q := range []string{"California", "CA", "北海道", "Japan"} {
			if placeMatches(p, q, true) {
				t.Fatalf("broad region must not force %+v for %q", p, q)
			}
		}
	}
	p, attempted, err := resolveCoordinates("４０．７１２８， −７４．００６０")
	if err != nil || !attempted || p.Latitude != 40.7128 || p.Longitude != -74.006 {
		t.Fatal(p, attempted, err)
	}
	if _, attempted, err = resolveCoordinates("91, 182"); !attempted || err == nil {
		t.Fatal("must reject out of range coordinates")
	}
}

func TestGlobalWeatherGeocoderCountryAndSameNameCities(t *testing.T) {
	results := `{"results":[{"name":"Springfield","admin1":"Illinois","country":"United States","country_code":"US","latitude":39.78,"longitude":-89.64,"timezone":"America/Chicago"},{"name":"Springfield","admin1":"Massachusetts","country":"United States","country_code":"US","latitude":42.10,"longitude":-72.59,"timezone":"America/New_York"},{"name":"Invalid result","latitude":100,"longitude":80},{"name":"No longitude","latitude":0} ]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("language") != "ja" || q.Get("count") != "8" {
			t.Errorf("missing provider settings %v", q)
		}
		switch q.Get("name") {
		case "Springfield":
			if q.Get("countryCode") != "US" {
				t.Errorf("missing country filter: %v", q)
			}
		case "Springfield, Illinois":
			if q.Get("countryCode") != "" {
				t.Errorf("lost US state qualifier %v", q)
			}
		default:
			t.Errorf("bad location %v", q)
		}
		_, _ = fmt.Fprint(w, results)
	}))
	defer srv.Close()
	for _, q := range []string{"Springfield, 美國", "Springfield, Illinois"} {
		p, err := searchGeo(context.Background(), srv.Client(), srv.URL, q, "ja", 8)
		if err != nil || len(p) != 2 || p[0].Timezone == p[1].Timezone ||
			!strings.Contains(p[0].Label, "Illinois") || !strings.Contains(p[1].Label, "Massachusetts") {
			t.Fatalf("%s => %+v %v", q, p, err)
		}
	}
}

func TestGlobalWeatherFallbackTimezoneUsesCityOrExplicitUTC(t *testing.T) {
	now := time.Now().UTC().Add(time.Hour).Truncate(time.Hour)
	body := []byte(fmt.Sprintf(`{"properties":{"timeseries":[{"time":"%s","data":{"instant":{"details":{"air_temperature":12}}}},{"time":"%s","data":{"instant":{"details":{"air_temperature":13}}}}]}}`, now.Format(time.RFC3339), now.Add(time.Hour).Format(time.RFC3339)))
	for _, tz := range []string{"Asia/Tokyo", "America/New_York", "Europe/London", "UTC"} {
		local, err := time.LoadLocation(tz)
		if err != nil {
			t.Fatal(err)
		}
		s := decodeMET("remote", body, tz)
		want := now.In(local).Format("2006-01-02T15:04")
		if s.Err != nil || s.SourceTime != want || s.Timezone != tz {
			t.Fatalf("%s => %+v; want %s", tz, s, want)
		}
	}
}
