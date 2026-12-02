package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Hour struct {
	Time            string
	Temperature     float64
	RainProbability float64
	RainMM          float64
	Code            int
}
type Day struct {
	Date                                  string
	Max, Min, RainProbability, RainMM, UV float64
	Code                                  int
}
type Snapshot struct {
	Location                                                                                 string
	PlaceLabel                                                                               string
	Latitude, Longitude                                                                      float64
	Temperature, Humidity, Precipitation, Wind, Apparent, Pressure, DewPoint, UV, Visibility float64
	WindDirection                                                                            float64
	Code                                                                                     int
	Hourly                                                                                   []Hour
	Daily                                                                                    []Day
	SourceTime                                                                               string
	Timezone                                                                                 string
	Source                                                                                   string
	HasApparent                                                                              bool
	HasHumidity, HasWind, HasPrecipitation, HasPressure, HasDewPoint, HasVisibility          bool
	Updated                                                                                  time.Time
	Err                                                                                      error
}
type location struct{ lat, lon float64 }

var cities = map[string]location{
	"台北": {25.0330, 121.5654}, "臺北": {25.0330, 121.5654}, "新北": {25.0139, 121.4653}, "基隆": {25.1276, 121.7392}, "桃園": {24.9937, 121.3010}, "新竹": {24.8138, 120.9675}, "苗栗": {24.5602, 120.8214}, "台中": {24.1477, 120.6736}, "臺中": {24.1477, 120.6736}, "彰化": {24.0751, 120.5418}, "南投": {23.9609, 120.9719}, "雲林": {23.7092, 120.4313}, "嘉義": {23.4801, 120.4491}, "台南": {22.9999, 120.2269}, "臺南": {22.9999, 120.2269}, "高雄": {22.6273, 120.3014}, "屏東": {22.6690, 120.4867}, "宜蘭": {24.7570, 121.7530}, "花蓮": {23.9929, 121.6016}, "台東": {22.7583, 121.1444}, "臺東": {22.7583, 121.1444},
}

func Description(code int) string {
	switch {
	case code < 0:
		return "未知天氣"
	case code == 0:
		return "晴朗"
	case code <= 3:
		return "多雲"
	case code <= 48:
		return "有霧"
	case code <= 55:
		return "毛毛雨"
	case code <= 67:
		return "下雨"
	case code <= 77:
		return "降雪"
	case code <= 82:
		return "陣雨"
	case code <= 86:
		return "陣雪"
	case code <= 99:
		return "雷雨"
	default:
		return "未知天氣"
	}
}
func resolveLocation(ctx context.Context, client *http.Client, name string) (location, error) {
	p, err := resolvePlace(ctx, client, name, "zh-TW")
	return location{p.Latitude, p.Longitude}, err
}

func resolvePlace(ctx context.Context, client *http.Client, city, locale string) (Place, error) {
	if p, attempted, err := resolveCoordinates(city); attempted {
		return p, err
	}
	for _, p := range quickPlaces {
		if placeMatches(p, city, true) {
			return p.place(locale), nil
		}
	}
	clean := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(city), "市"), "縣"), "县")
	if geo, ok := cities[clean]; ok {
		return Place{Name: clean, Label: clean, Latitude: geo.lat, Longitude: geo.lon, Timezone: "Asia/Taipei", CountryCode: "TW"}, nil
	}
	results, err := searchGeo(ctx, client, geocoderURL, city, locale, 1)
	if err != nil {
		return Place{}, err
	}
	if len(results) == 0 {
		return Place{}, errors.New("找不到此地點，請輸入城市名")
	}
	return results[0], nil
}

// Fetch always requests model data. If the primary service cannot be reached,
// a separate global forecast provider is used, never invented observations.
func Fetch(ctx context.Context, city string) Snapshot {
	return FetchLocale(ctx, city, "zh-TW")
}

func FetchLocale(ctx context.Context, city, locale string) Snapshot {
	city = strings.TrimSpace(city)
	if city == "" {
		return Snapshot{Err: errors.New("請輸入地點")}
	}
	p, err := resolvePlace(ctx, &http.Client{Timeout: 8 * time.Second}, city, locale)
	if err != nil {
		return Snapshot{Location: city, Err: err}
	}
	p.Name = city
	return FetchPlace(ctx, p)
}

func FetchPlace(ctx context.Context, place Place) Snapshot {
	if !validCoordinates(place.Latitude, place.Longitude) {
		return Snapshot{Location: place.Name, Err: errors.New("座標無效：緯度需為 −90 至 90，經度需為 −180 至 180")}
	}
	s := fetchAt(ctx, place.Name, location{place.Latitude, place.Longitude}, place.Timezone)
	s.PlaceLabel = place.Label
	s.Latitude, s.Longitude = place.Latitude, place.Longitude
	return s
}

func fetchAt(ctx context.Context, city string, geo location, timezone string) Snapshot {
	client := &http.Client{Timeout: 8 * time.Second}
	primaryContext, cancel := context.WithTimeout(ctx, 7*time.Second)
	first := fetchOpenMeteo(primaryContext, client, city, geo, "https://api.open-meteo.com/v1/forecast")
	cancel()
	if first.Err == nil {
		return first
	}
	second := fetchMETCached(ctx, client, city, geo, timezone)
	if second.Err == nil {
		return second
	}
	return Snapshot{Location: city, Err: fmt.Errorf("主要來源：%v；備援來源：%v", first.Err, second.Err)}
}

func fetchOpenMeteo(ctx context.Context, client *http.Client, city string, geo location, baseURL string) Snapshot {
	s := Snapshot{Location: city, Source: "Open-Meteo"}
	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%.5f", geo.lat))
	params.Set("longitude", fmt.Sprintf("%.5f", geo.lon))
	params.Set("current", "temperature_2m,relative_humidity_2m,apparent_temperature,precipitation,weather_code,wind_speed_10m,wind_direction_10m,pressure_msl")
	params.Set("hourly", "temperature_2m,precipitation_probability,precipitation,weather_code,dew_point_2m,uv_index,visibility")
	params.Set("daily", "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,precipitation_sum,uv_index_max")
	params.Set("forecast_days", "5")
	params.Set("timezone", "auto")
	req, err := http.NewRequestWithContext(ctx, "GET", baseURL+"?"+params.Encode(), nil)
	if err != nil {
		s.Err = err
		return s
	}
	req.Header.Set("User-Agent", "VantorynDesk-Weather/1.0")
	rsp, err := client.Do(req)
	if err != nil {
		s.Err = err
		return s
	}
	defer rsp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(rsp.Body, 1<<20))
	if err != nil {
		s.Err = err
		return s
	}
	if rsp.StatusCode != http.StatusOK {
		var apiErr struct {
			Reason string `json:"reason"`
		}
		_ = json.Unmarshal(body, &apiErr)
		s.Err = fmt.Errorf("Open-Meteo HTTP %d: %s", rsp.StatusCode, apiErr.Reason)
		return s
	}
	return Decode(city, body)
}

func Decode(city string, b []byte) Snapshot {
	s := Snapshot{Location: city, Source: "Open-Meteo"}
	var d struct {
		Timezone string `json:"timezone"`
		Current  struct {
			Temperature   *float64 `json:"temperature_2m"`
			Humidity      *float64 `json:"relative_humidity_2m"`
			Apparent      *float64 `json:"apparent_temperature"`
			Precipitation *float64 `json:"precipitation"`
			Code          *int     `json:"weather_code"`
			Wind          *float64 `json:"wind_speed_10m"`
			WindDirection float64  `json:"wind_direction_10m"`
			Pressure      *float64 `json:"pressure_msl"`
			Time          string   `json:"time"`
		} `json:"current"`
		Hourly struct {
			Times        []string  `json:"time"`
			Temperatures []float64 `json:"temperature_2m"`
			Rain         []float64 `json:"precipitation_probability"`
			RainMM       []float64 `json:"precipitation"`
			Codes        []int     `json:"weather_code"`
			DewPoint     []float64 `json:"dew_point_2m"`
			UV           []float64 `json:"uv_index"`
			Visibility   []float64 `json:"visibility"`
		} `json:"hourly"`
		Daily struct {
			Times  []string  `json:"time"`
			Max    []float64 `json:"temperature_2m_max"`
			Min    []float64 `json:"temperature_2m_min"`
			Rain   []float64 `json:"precipitation_probability_max"`
			RainMM []float64 `json:"precipitation_sum"`
			Codes  []int     `json:"weather_code"`
			UV     []float64 `json:"uv_index_max"`
		} `json:"daily"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		s.Err = err
		return s
	}
	if d.Current.Time == "" {
		s.Err = errors.New("天氣服務缺少觀測時間")
		return s
	}
	if d.Current.Temperature == nil {
		s.Err = errors.New("天氣服務缺少氣溫")
		return s
	}
	s.Temperature = *d.Current.Temperature
	if d.Current.Humidity != nil {
		s.Humidity, s.HasHumidity = *d.Current.Humidity, true
	}
	if d.Current.Apparent != nil {
		s.Apparent, s.HasApparent = *d.Current.Apparent, true
	}
	if d.Current.Precipitation != nil {
		s.Precipitation, s.HasPrecipitation = *d.Current.Precipitation, true
	}
	if d.Current.Wind != nil {
		s.Wind, s.HasWind = *d.Current.Wind, true
	}
	s.WindDirection = d.Current.WindDirection
	if d.Current.Pressure != nil {
		s.Pressure, s.HasPressure = *d.Current.Pressure, true
	}
	s.Code = -1
	if d.Current.Code != nil {
		s.Code = *d.Current.Code
	}
	s.SourceTime = d.Current.Time
	s.Timezone = d.Timezone
	// Open-Meteo hourly entries have minute precision. Compare the complete
	// local time string, never only the hour prefix (which picked midnight).
	idx := 0
	for idx < len(d.Hourly.Times) && d.Hourly.Times[idx] < d.Current.Time {
		idx++
	}
	for i := idx; i < len(d.Hourly.Times) && len(s.Hourly) < 12; i++ {
		if i >= len(d.Hourly.Temperatures) || i >= len(d.Hourly.Rain) || i >= len(d.Hourly.Codes) {
			break
		}
		rainMM := 0.0
		if i < len(d.Hourly.RainMM) {
			rainMM = d.Hourly.RainMM[i]
		}
		s.Hourly = append(s.Hourly, Hour{Time: d.Hourly.Times[i], Temperature: d.Hourly.Temperatures[i], RainProbability: d.Hourly.Rain[i], RainMM: rainMM, Code: d.Hourly.Codes[i]})
	}
	if idx >= len(d.Hourly.Times) {
		idx = 0
	}
	if idx < len(d.Hourly.DewPoint) {
		s.DewPoint = d.Hourly.DewPoint[idx]
		s.HasDewPoint = true
	}
	if idx < len(d.Hourly.UV) {
		s.UV = d.Hourly.UV[idx]
	}
	if idx < len(d.Hourly.Visibility) {
		s.Visibility = d.Hourly.Visibility[idx]
		s.HasVisibility = true
	}
	for i := 0; i < len(d.Daily.Times) && i < 5; i++ {
		if i >= len(d.Daily.Max) || i >= len(d.Daily.Min) || i >= len(d.Daily.Rain) || i >= len(d.Daily.Codes) {
			break
		}
		day := Day{Date: d.Daily.Times[i], Max: d.Daily.Max[i], Min: d.Daily.Min[i], RainProbability: d.Daily.Rain[i], Code: d.Daily.Codes[i]}
		if i < len(d.Daily.RainMM) {
			day.RainMM = d.Daily.RainMM[i]
		}
		if i < len(d.Daily.UV) {
			day.UV = d.Daily.UV[i]
		}
		s.Daily = append(s.Daily, day)
	}
	s.Updated = time.Now()
	return s
}
