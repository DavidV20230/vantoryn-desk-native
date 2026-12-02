package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

// MET Norway Locationforecast is used only when the primary Open-Meteo
// endpoint fails. It is a model forecast, not a live station observation.
// Global forecasts may refresh only every six hours; respect the provider's
// minimum three-hour request interval on repeated fallback attempts.
type metCacheEntry struct {
	attempted time.Time
	snapshot  Snapshot
	err       error
}

var metCache = struct {
	sync.Mutex
	entries map[string]metCacheEntry
}{entries: map[string]metCacheEntry{}}

func fetchMETCached(ctx context.Context, client *http.Client, city string, geo location, timezone ...string) Snapshot {
	tz := ""
	if len(timezone) > 0 {
		tz = timezone[0]
	}
	key := fmt.Sprintf("%.4f,%.4f|%s", geo.lat, geo.lon, tz)
	metCache.Lock()
	cache, present := metCache.entries[key]
	if present && time.Since(cache.attempted) < 3*time.Hour {
		metCache.Unlock()
		if cache.err != nil {
			return Snapshot{Location: city, Err: cache.err}
		}
		s := cache.snapshot
		s.Location = city
		return s
	}
	metCache.entries[key] = metCacheEntry{attempted: time.Now(), err: errors.New("備援來源暫時不可用")}
	metCache.Unlock()
	s := fetchMET(ctx, client, city, geo, "https://api.met.no/weatherapi/locationforecast/2.0/compact", tz)
	metCache.Lock()
	metCache.entries[key] = metCacheEntry{attempted: time.Now(), snapshot: s, err: s.Err}
	metCache.Unlock()
	return s
}

func fetchMET(ctx context.Context, client *http.Client, city string, geo location, endpoint string, timezone ...string) Snapshot {
	u := fmt.Sprintf("%s?lat=%.4f&lon=%.4f", endpoint, geo.lat, geo.lon)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Snapshot{Location: city, Err: err}
	}
	// A unique, identifiable User-Agent is mandatory under MET Norway's terms.
	req.Header.Set("User-Agent", "VantorynDesk-Weather/1.0 (+https://github.com/DavidV20230/vantoryn-desk)")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return Snapshot{Location: city, Err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Snapshot{Location: city, Err: fmt.Errorf("MET Norway HTTP %d", resp.StatusCode)}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Snapshot{Location: city, Err: err}
	}
	return decodeMET(city, body, timezone...)
}

type metInstant struct {
	AirTemperature   *float64 `json:"air_temperature"`
	RelativeHumidity *float64 `json:"relative_humidity"`
	WindSpeed        *float64 `json:"wind_speed"`
	Pressure         *float64 `json:"air_pressure_at_sea_level"`
	DewPoint         *float64 `json:"dew_point_temperature"`
	UV               float64  `json:"ultraviolet_index_clear_sky"`
}
type metEntry struct {
	Time string `json:"time"`
	Data struct {
		Instant struct {
			Details metInstant `json:"details"`
		} `json:"instant"`
		Next1 struct {
			Summary struct {
				Symbol string `json:"symbol_code"`
			} `json:"summary"`
			Details struct {
				Rain *float64 `json:"precipitation_amount"`
			} `json:"details"`
		} `json:"next_1_hours"`
	} `json:"data"`
}

func metSymbolWMO(symbol string) int {
	switch {
	case strings.Contains(symbol, "clearsky"):
		return 0
	case strings.Contains(symbol, "fair"):
		return 1
	case strings.Contains(symbol, "thunder"):
		return 95
	case strings.Contains(symbol, "snow"):
		return 73
	case strings.Contains(symbol, "sleet"):
		return 67
	case strings.Contains(symbol, "rain") && strings.Contains(symbol, "heavy"):
		return 65
	case strings.Contains(symbol, "rain"):
		return 61
	case strings.Contains(symbol, "fog"):
		return 45
	case strings.Contains(symbol, "partlycloudy"):
		return 2
	case strings.Contains(symbol, "cloudy"):
		return 3
	default:
		return -1
	}
}
func decodeMET(city string, body []byte, timezone ...string) Snapshot {
	s := Snapshot{Location: city, Source: "MET Norway"}
	var d struct {
		Properties struct {
			Meta struct {
				UpdatedAt string `json:"updated_at"`
			} `json:"meta"`
			Timeseries []metEntry `json:"timeseries"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(body, &d); err != nil {
		s.Err = err
		return s
	}
	if len(d.Properties.Timeseries) == 0 {
		s.Err = errors.New("備援預報沒有資料")
		return s
	}
	loc := time.UTC
	if len(timezone) > 0 && timezone[0] != "" {
		if tz, err := time.LoadLocation(timezone[0]); err == nil {
			loc = tz
		}
	}
	s.Timezone = loc.String()
	now := time.Now()
	var firstTime time.Time
	type dailyAgg struct {
		lo, hi, rain float64
		n            int
		code         int
		rainComplete bool
	}
	dailyOrder := []string{}
	daily := map[string]*dailyAgg{}
	for _, e := range d.Properties.Timeseries {
		tm, err := time.Parse(time.RFC3339, e.Time)
		if err != nil {
			continue
		}
		if tm.Before(now.Add(-2 * time.Hour)) {
			continue
		}
		local := tm.In(loc)
		v := e.Data.Instant.Details
		if v.AirTemperature == nil {
			continue
		}
		sym := metSymbolWMO(e.Data.Next1.Summary.Symbol)
		rain := -1.0
		if e.Data.Next1.Details.Rain != nil {
			rain = *e.Data.Next1.Details.Rain
		}
		if firstTime.IsZero() {
			firstTime = tm
			s.SourceTime = local.Format("2006-01-02T15:04")
			s.Temperature = *v.AirTemperature
			s.HasApparent = false // no feels-like field in this compact API
			if v.RelativeHumidity != nil {
				s.Humidity, s.HasHumidity = *v.RelativeHumidity, true
			}
			if v.WindSpeed != nil {
				s.Wind, s.HasWind = *v.WindSpeed*3.6, true
			}
			if v.Pressure != nil {
				s.Pressure, s.HasPressure = *v.Pressure, true
			}
			if v.DewPoint != nil {
				s.DewPoint, s.HasDewPoint = *v.DewPoint, true
			}
			s.UV = v.UV
			if rain >= 0 {
				s.Precipitation, s.HasPrecipitation = rain, true
			}
			s.Code = sym
		}
		if len(s.Hourly) < 12 {
			s.Hourly = append(s.Hourly, Hour{Time: local.Format("2006-01-02T15:04"), Temperature: *v.AirTemperature, RainProbability: -1, RainMM: rain, Code: sym})
		}
		key := local.Format("2006-01-02")
		if daily[key] == nil {
			daily[key] = &dailyAgg{lo: math.Inf(1), hi: math.Inf(-1), rainComplete: true}
			dailyOrder = append(dailyOrder, key)
		}
		agg := daily[key]
		agg.lo = math.Min(agg.lo, *v.AirTemperature)
		agg.hi = math.Max(agg.hi, *v.AirTemperature)
		if rain < 0 {
			agg.rainComplete = false
		} else {
			agg.rain += rain
		}
		agg.n++
		if agg.n == 1 {
			agg.code = sym
		}
	}
	if firstTime.IsZero() {
		s.Err = errors.New("備援預報沒有有效時間")
		return s
	}
	for _, day := range dailyOrder {
		if len(s.Daily) == 5 {
			break
		}
		v := daily[day]
		rain := v.rain
		if !v.rainComplete {
			rain = -1
		}
		s.Daily = append(s.Daily, Day{Date: day, Max: v.hi, Min: v.lo, RainProbability: -1, RainMM: rain, Code: v.code})
	}
	if len(s.Hourly) < 2 {
		s.Err = errors.New("備援預報資料不足")
		return s
	}
	s.Updated = time.Now()
	return s
}
