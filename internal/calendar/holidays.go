package calendar

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"strings"
	"sync"
	"time"
)

// Official office-calendar CSVs, published by Taiwan's Directorate-General
// of Personnel Administration under the Open Government Data License v1.0:
// https://data.gov.tw/dataset/14718
// The files include observed dates and replacement days, which cannot safely
// be inferred from a fixed annual rule.
//
//go:embed holidays2026.csv
var official2026 []byte

//go:embed holidays2027.csv
var official2027 []byte

type Festival struct {
	Name     string
	DayOff   bool
	Official bool
}

var loaded sync.Once
var official map[string]Festival

func load() {
	official = make(map[string]Festival, 730)
	for _, data := range [][]byte{official2026, official2027} {
		rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
		if err != nil || len(rows) == 0 {
			continue
		}
		for _, row := range rows[1:] {
			if len(row) < 4 || len(row[0]) != 8 {
				continue
			}
			official[row[0]] = Festival{Name: strings.TrimSpace(row[3]), DayOff: row[2] == "2", Official: true}
		}
	}
}

// OnRegion never presents Taiwan's government calendar as another region's
// public holidays. Personal calendar entries are independent of this table.
func OnRegion(date time.Time, region string) Festival {
	if !strings.EqualFold(strings.TrimSpace(region), "TW") {
		return Festival{}
	}
	return On(date)
}

func On(date time.Time) Festival {
	loaded.Do(load)
	key := date.Format("20060102")
	if result, ok := official[key]; ok && result.Name != "" {
		return result
	}
	// General celebrations, not claims that a future office has a day off.
	if name := observance(date); name != "" {
		result := official[key]
		result.Name = name
		return result
	}
	return official[key]
}

func observance(date time.Time) string {
	switch date.Format("01-02") {
	case "01-01":
		return "元旦"
	case "02-14":
		return "情人節"
	case "02-28":
		return "和平紀念日"
	case "04-04":
		return "兒童節"
	case "05-01":
		return "勞動節"
	case "08-08":
		return "父親節"
	case "09-28":
		return "教師節"
	case "10-10":
		return "國慶日"
	case "10-31":
		return "萬聖節"
	case "11-11":
		return "雙十一"
	case "12-25":
		return "聖誕節"
	}
	if date.Month() == time.May && date.Weekday() == time.Sunday && (date.Day()-1)/7 == 1 {
		return "母親節"
	}
	return ""
}

func Short(name string) string {
	name = strings.Split(name, "/")[0]
	name = strings.TrimPrefix(name, "農曆")
	name = strings.TrimSuffix(name, "紀念日")
	chars := []rune(name)
	if len(chars) > 3 {
		chars = chars[:3]
	}
	return string(chars)
}
