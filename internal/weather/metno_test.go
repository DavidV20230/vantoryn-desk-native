package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMETDecodeAndNoInventedRainProbability(t *testing.T) {
	now := time.Now().UTC().Add(time.Hour).Truncate(time.Hour)
	t1 := now.Format(time.RFC3339)
	t2 := now.Add(time.Hour).Format(time.RFC3339)
	body := `{"properties":{"meta":{"updated_at":"2026-11-12T20:00:00Z"},"timeseries":[{"time":"` + t1 + `","data":{"instant":{"details":{"air_temperature":24,"relative_humidity":70,"wind_speed":4,"air_pressure_at_sea_level":1014}},"next_1_hours":{"summary":{"symbol_code":"rain"},"details":{"precipitation_amount":1.3}}}},{"time":"` + t2 + `","data":{"instant":{"details":{"air_temperature":22,"relative_humidity":80,"wind_speed":3,"air_pressure_at_sea_level":1013}},"next_1_hours":{"summary":{"symbol_code":"partlycloudy_day"},"details":{"precipitation_amount":0.1}}}}]}}`
	got := decodeMET("彰化", []byte(body))
	if got.Err != nil || len(got.Hourly) != 2 || got.Hourly[0].RainProbability != -1 || got.Hourly[0].RainMM != 1.3 || got.Source != "MET Norway" || got.Wind != 14.4 {
		t.Fatalf("MET parsing %+v", got)
	}
}
func TestMETFallbackIdentifiableUserAgent(t *testing.T) {
	now := time.Now().UTC().Add(time.Hour).Truncate(time.Hour)
	t1 := now.Format(time.RFC3339)
	t2 := now.Add(time.Hour).Format(time.RFC3339)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("User-Agent"), "VantorynDesk") {
			t.Error("required User-Agent missing")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"properties":{"timeseries":[{"time":"` + t1 + `","data":{"instant":{"details":{"air_temperature":23}}}},{"time":"` + t2 + `","data":{"instant":{"details":{"air_temperature":24}}}}]}}`))
	}))
	defer server.Close()
	got := fetchMET(context.Background(), server.Client(), "彰化", location{24.0751, 120.5418}, server.URL)
	if got.Err != nil || len(got.Hourly) != 2 {
		t.Fatalf("fallback: %+v", got)
	}
}

func TestMETMissingPeriodDataIsNotClearAndDry(t *testing.T) {
	now := time.Now().UTC().Add(time.Hour).Truncate(time.Hour)
	t1 := now.Format(time.RFC3339)
	t2 := now.Add(time.Hour).Format(time.RFC3339)
	body := `{"properties":{"timeseries":[{"time":"` + t1 + `","data":{"instant":{"details":{"air_temperature":23}}}},{"time":"` + t2 + `","data":{"instant":{"details":{"air_temperature":24}}}}]}}`
	got := decodeMET("彰化", []byte(body))
	if got.Err != nil || len(got.Hourly) != 2 || len(got.Daily) == 0 {
		t.Fatalf("missing period fixture: %+v", got)
	}
	if got.Hourly[0].RainMM != -1 || got.Daily[0].RainMM != -1 || got.Code != -1 || Description(got.Code) != "未知天氣" {
		t.Fatalf("missing data was shown as clear or dry: %+v", got)
	}
	if got.HasHumidity || got.HasWind || got.HasPrecipitation || got.HasPressure || got.HasDewPoint {
		t.Fatalf("missing instant metrics were shown as available: %+v", got)
	}
}
