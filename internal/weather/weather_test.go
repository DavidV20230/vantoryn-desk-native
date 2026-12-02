package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCodeDescriptions(t *testing.T) {
	if Description(0) != "晴朗" || Description(95) != "雷雨" || Description(-1) != "未知天氣" {
		t.Fatal("bad description")
	}
}

func TestDecodeMissingCurrentMetrics(t *testing.T) {
	missingTemp := Decode("台北", []byte(`{"current":{"time":"2026-11-15T12:00"}}`))
	if missingTemp.Err == nil {
		t.Fatal("missing temperature must not appear as 0°C")
	}
	zeroTemp := Decode("台北", []byte(`{"current":{"time":"2026-11-15T12:00","temperature_2m":0}}`))
	if zeroTemp.Err != nil || zeroTemp.Temperature != 0 || zeroTemp.HasHumidity || zeroTemp.HasWind || zeroTemp.HasPrecipitation || zeroTemp.HasPressure || zeroTemp.HasApparent || zeroTemp.Code != -1 {
		t.Fatalf("valid zero temperature or missing optional fields decoded incorrectly: %+v", zeroTemp)
	}
}
func TestDecodeForecast(t *testing.T) {
	fixture := `{"current":{"temperature_2m":25,"relative_humidity_2m":78,"apparent_temperature":27,"precipitation":0.1,"weather_code":3,"wind_speed_10m":7,"wind_direction_10m":30,"pressure_msl":1009,"time":"2026-11-12T20:00"},"hourly":{"time":["2026-11-12T19:00","2026-11-12T20:00","2026-11-12T21:00"],"temperature_2m":[25,26,27],"precipitation_probability":[10,20,30],"weather_code":[2,3,3],"dew_point_2m":[21,22,23],"uv_index":[0,0,0],"visibility":[8000,9000,10000]},"daily":{"time":["2026-11-12","2026-11-13"],"temperature_2m_max":[30,31],"temperature_2m_min":[20,21],"precipitation_probability_max":[50,60],"precipitation_sum":[1.0,2.0],"weather_code":[3,61],"uv_index_max":[5,6]}}`
	s := Decode("彰化", []byte(fixture))
	if s.Err != nil {
		t.Fatal(s.Err)
	}
	if len(s.Hourly) != 2 || len(s.Daily) != 2 || s.DewPoint != 22 || s.Hourly[0].RainProbability != 20 {
		t.Fatalf("bad decode %+v", s)
	}
	if s.Location != "彰化" {
		t.Fatal("wrong city")
	}
}
func TestMalformed(t *testing.T) {
	s := Decode("台北", []byte("{"))
	if s.Err == nil || !strings.Contains(s.Err.Error(), "unexpected") {
		t.Fatalf("expected error %+v", s)
	}
}

// Real endpoints are unavailable in the build container. An HTTP 400 must
// report its precise cause instead of disappearing into a blank widget.
func TestOpenMeteoBadRequestHasReason(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":true,"reason":"unsupported weather field"}`))
	}))
	defer server.Close()
	s := fetchOpenMeteo(context.Background(), server.Client(), "彰化", location{24.0751, 120.5418}, server.URL)
	if s.Err == nil || !strings.Contains(s.Err.Error(), "unsupported weather field") {
		t.Fatalf("hidden upstream reason: %+v", s)
	}
}
func TestTaiwanLocationSuffixesDoNotRequireGeocodeNetwork(t *testing.T) {
	client := &http.Client{Timeout: time.Second}
	for _, name := range []string{"台北市", "彰化縣", "臺中市"} {
		got, err := resolveLocation(context.Background(), client, name)
		if err != nil || got.lat == 0 {
			t.Fatalf("failed offline resolve %q: %+v %v", name, got, err)
		}
	}
}
