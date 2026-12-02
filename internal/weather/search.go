package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Place struct {
	Name, Label, Timezone, CountryCode string
	Latitude, Longitude                float64
}

func LocalPlaces(query string) []Place { return LocalPlacesLocale(query, "zh-TW") }

// Offline suggestions are immediate while the global provider is searched.
func LocalPlacesLocale(query, locale string) []Place {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	if p, attempted, err := resolveCoordinates(query); attempted {
		if err != nil {
			return nil
		}
		return []Place{p}
	}
	result := make([]Place, 0, 8)
	for _, exact := range []bool{true, false} {
		for _, p := range quickPlaces {
			if placeMatches(p, query, exact) || !exact && placeRegionMatches(p, query) {
				result = appendUniquePlace(result, p.place(locale))
			}
		}
	}
	if len(result) >= 6 {
		return result[:6]
	}
	local := make([]Place, 0, len(cities)+3)
	for name, pos := range cities {
		local = append(local, Place{Name: name, Label: name, Latitude: pos.lat, Longitude: pos.lon, Timezone: "Asia/Taipei", CountryCode: "TW"})
	}
	local = append(local,
		Place{Name: "員林", Label: "彰化縣 · 員林", Latitude: 23.96, Longitude: 120.58, Timezone: "Asia/Taipei", CountryCode: "TW"},
		Place{Name: "鹿港", Label: "彰化縣 · 鹿港", Latitude: 24.06, Longitude: 120.43, Timezone: "Asia/Taipei", CountryCode: "TW"},
		Place{Name: "和美", Label: "彰化縣 · 和美", Latitude: 24.11, Longitude: 120.50, Timezone: "Asia/Taipei", CountryCode: "TW"},
	)
	sort.Slice(local, func(i, j int) bool { return local[i].Label < local[j].Label })
	for _, p := range local {
		if strings.Contains(p.Label, query) || strings.Contains(p.Name, query) {
			result = appendUniquePlace(result, p)
			if len(result) >= 6 {
				break
			}
		}
	}
	return result
}

func SearchPlaces(ctx context.Context, query string) ([]Place, error) {
	return SearchPlacesLocale(ctx, query, "zh-TW")
}

const geocoderURL = "https://geocoding-api.open-meteo.com/v1/search"

func SearchPlacesLocale(ctx context.Context, query, locale string) ([]Place, error) {
	query = strings.TrimSpace(query)
	local := LocalPlacesLocale(query, locale)
	if _, attempted, err := resolveCoordinates(query); attempted {
		return local, err
	}
	if utf8.RuneCountInString(query) < 2 {
		return local, nil
	}
	remote, err := searchGeo(ctx, &http.Client{Timeout: 4 * time.Second}, geocoderURL, query, locale, 8)
	if err != nil {
		return local, err
	}
	for _, p := range remote {
		local = appendUniquePlace(local, p)
		if len(local) >= 8 {
			break
		}
	}
	return local, nil
}

func appendUniquePlace(result []Place, p Place) []Place {
	for _, old := range result {
		if math.Abs(old.Latitude-p.Latitude) < 0.025 && math.Abs(old.Longitude-p.Longitude) < 0.025 {
			return result
		}
	}
	return append(result, p)
}

func searchGeo(ctx context.Context, client *http.Client, endpoint, query, locale string, count int) ([]Place, error) {
	query = strings.ReplaceAll(query, "，", ",")
	params := url.Values{"name": {query}, "count": {strconv.Itoa(count)}, "language": {GeoLanguage(locale)}, "format": {"json"}}
	if name, qualifier, ok := strings.Cut(query, ","); ok {
		if code := weatherCountryFilter(qualifier); code != "" {
			params.Set("countryCode", code)
			params.Set("name", strings.TrimSpace(name))
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("地點搜尋 HTTP %d", resp.StatusCode)
	}
	var data struct {
		Results []struct {
			Name, Admin1, Country, Timezone string
			CountryCode                     string `json:"country_code"`
			Latitude, Longitude             *float64
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 128<<10)).Decode(&data); err != nil {
		return nil, err
	}
	result := make([]Place, 0, min(len(data.Results), count))
	for _, e := range data.Results {
		if e.Name == "" || e.Latitude == nil || e.Longitude == nil || !validCoordinates(*e.Latitude, *e.Longitude) {
			continue
		}
		label := e.Name
		if e.Admin1 != "" && !strings.EqualFold(e.Admin1, e.Name) {
			label += " · " + e.Admin1
		}
		if e.Country != "" && !strings.EqualFold(e.Country, e.Name) {
			label += " · " + e.Country
		}
		result = appendUniquePlace(result, Place{Name: e.Name, Label: label, Latitude: *e.Latitude, Longitude: *e.Longitude, CountryCode: e.CountryCode, Timezone: e.Timezone})
		if len(result) >= count {
			break
		}
	}
	return result, nil
}
