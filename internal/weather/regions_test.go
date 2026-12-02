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

func TestInternationalCountryRouting(t *testing.T) {
	seen := map[string]bool{}
	for _, cc := range strings.Fields(countryFilterCodes) {
		if seen[cc] || weatherCountryFilter("country:"+strings.ToLower(cc)) != cc {
			t.Fatal(cc)
		}
		seen[cc] = true
	}
	if len(seen) != 249 {
		t.Fatalf("country/territory codes: %d", len(seen))
	}
	for _, cc := range []string{"XX", "ZZ", "EU", "WA", "UK", "123"} {
		if cc != "UK" && weatherCountryFilter("country:"+cc) != "" {
			t.Fatal(cc)
		}
	}
	for _, q := range []string{"CA", "IN", "IL", "California"} {
		if weatherCountryFilter(q) != "" {
			t.Fatalf("state alias changed: %q", q)
		}
	}
	for _, pair := range [][3]string{{"São Paulo", "BR", "America/Sao_Paulo"}, {"München", "DE", "Europe/Berlin"}, {"Delhi", "IN", "Asia/Kolkata"}, {"Dubai", "AE", "Asia/Dubai"}, {"Nairobi", "KE", "Africa/Nairobi"}, {"Auckland", "NZ", "Pacific/Auckland"}, {"Toronto", "CA", "America/Toronto"}, {"Lima", "PE", "America/Lima"}, {"Johannesburg", "ZA", "Africa/Johannesburg"}, {"Bangkok", "TH", "Asia/Bangkok"}, {"Jakarta", "ID", "Asia/Jakarta"}, {"Mexico City", "MX", "America/Mexico_City"}, {"Stockholm", "SE", "Europe/Stockholm"}, {"Helsinki", "FI", "Europe/Helsinki"}, {"Singapore", "SG", "Asia/Singapore"}, {"Tokyo", "JP", "Asia/Tokyo"}, {"Reykjavík", "IS", "Atlantic/Reykjavik"}, {"Riyadh", "SA", "Asia/Riyadh"}} {
		t.Run(pair[1], func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if q.Get("countryCode") != pair[1] || q.Get("name") != pair[0] {
					t.Error(q)
				}
				fmt.Fprintf(w, `{"results":[{"name":%q,"country_code":%q,"latitude":10,"longitude":10,"timezone":%q}]}`, pair[0], pair[1], pair[2])
			}))
			defer srv.Close()
			got, err := searchGeo(context.Background(), srv.Client(), srv.URL, pair[0]+", country:"+pair[1], "en", 8)
			if err != nil || len(got) != 1 || got[0].CountryCode != pair[1] || got[0].Timezone != pair[2] {
				t.Fatal(got, err)
			}
			if _, err := time.LoadLocation(got[0].Timezone); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestInternationalCoordinateEntry(t *testing.T) {
	for _, q := range []string{"48.8566, 2.3522", "48,8566; 2,3522", "４８，８５６６；２，３５２２"} {
		p, a, e := resolveCoordinates(q)
		if e != nil || !a || p.Latitude != 48.8566 || p.Longitude != 2.3522 {
			t.Fatal(q, p, a, e)
		}
	}
	if len(LocalPlacesLocale("Tokyo, country:JP", "en")) == 0 {
		t.Fatal("explicit offline country search lost")
	}
}
