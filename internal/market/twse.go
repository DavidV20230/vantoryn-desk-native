package market

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func twseInstrument(symbol string) (code, exchange string) {
	code, board, ok := strings.Cut(strings.ToUpper(strings.TrimSpace(symbol)), ":")
	code = strings.TrimSpace(code)
	if !ok || code == "" {
		return "", ""
	}
	switch strings.TrimSpace(board) {
	case "TPE":
		if code == "IX0001" {
			return "t00", "tse" // TWSE weighted-index channel.
		}
		return code, "tse"
	case "TWO":
		return code, "otc"
	default:
		return "", ""
	}
}

// FetchTWSE uses exchange MIS trade snapshots when available. It is a quote, not a minute history.
func FetchTWSE(ctx context.Context, symbol string) Snapshot {
	s := Snapshot{Symbol: symbol, Source: "TWSE MIS", Fetched: time.Now()}
	code, ex := twseInstrument(symbol)
	if ex == "" {
		s.Err = errors.New("非台灣證交所／櫃買代碼")
		return s
	}
	channel := ex + "_" + code + ".tw"
	u := "https://mis.twse.com.tw/stock/api/getStockInfo.jsp?" +
		url.Values{"ex_ch": {channel}, "json": {"1"}, "delay": {"0"}}.Encode()
	b, err := getMarketJSON(ctx, twseClient, u, s.Source, "Mozilla/5.0 (Windows NT 10.0; Win64; x64)", 256<<10)
	if err != nil {
		s.Err = err
		return s
	}
	return DecodeTWSE(symbol, b)
}

// Ignore ancillary fields: MIS presently returns a nested trade object
// alongside the legacy quote fields for some instruments.
type twseQuote struct {
	Code          string `json:"c"`
	Exchange      string `json:"ex"`
	Channel       string `json:"ch"`
	Name          string `json:"n"`
	Price         string `json:"z"`
	PreviousClose string `json:"y"`
	Open          string `json:"o"`
	High          string `json:"h"`
	Low           string `json:"l"`
	Volume        string `json:"v"`
	UnixMillis    string `json:"tlong"`
	Date          string `json:"d"`
	Time          string `json:"t"`
}

func DecodeTWSE(symbol string, b []byte) Snapshot {
	s := Snapshot{Symbol: symbol, Source: "TWSE MIS", Fetched: time.Now(), Currency: "TWD"}
	var wire struct {
		MsgArray []*twseQuote `json:"msgArray"`
		Code     string       `json:"rtcode"`
	}
	if err := json.Unmarshal(b, &wire); err != nil {
		s.Err = err
		return s
	}
	if wire.Code != "" && wire.Code != "0000" {
		s.Err = errors.New("交易所暫時無法提供報價")
		return s
	}
	code, exchange := twseInstrument(symbol)
	var msg *twseQuote
	for _, row := range wire.MsgArray {
		// Select the requested instrument even if several rows are returned.
		if row == nil || (exchange != "" && row.Exchange != "" && !strings.EqualFold(row.Exchange, exchange)) {
			continue
		}
		if code != "" && !strings.EqualFold(row.Code, code) && !strings.EqualFold(row.Channel, code+".tw") &&
			!(code == "t00" && strings.EqualFold(row.Code, "IX0001")) {
			continue
		}
		msg = row
		break
	}
	if msg == nil {
		s.Err = errors.New("交易所沒有返回指定個股報價")
		return s
	}

	s.Name = msg.Name
	if code == "t00" && s.Name == "" {
		s.Name = "發行量加權股價指數"
	}
	parse := func(value string) float64 {
		v := strings.ReplaceAll(strings.TrimSpace(value), ",", "")
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0
		}
		return positive(f)
	}
	// z is the published trade price. Do not substitute a pz value when z
	// is absent; MIS can publish simulated order-matching information.
	s.Price = parse(msg.Price)
	s.PreviousClose = parse(msg.PreviousClose)
	s.Open = parse(msg.Open)
	s.High = parse(msg.High)
	s.Low = parse(msg.Low)
	s.Volume = parse(msg.Volume)
	if s.Price <= 0 {
		s.Err = errors.New("尚無有效的當盤成交價（可能尚未開盤）")
		return s
	}

	maxTime := s.Fetched.Add(5 * time.Minute)
	loc := time.FixedZone("TST", 8*3600)
	if parsed, err := time.ParseInLocation("20060102 15:04:05", msg.Date+" "+msg.Time, loc); err == nil &&
		parsed.Year() >= 2000 && !parsed.After(maxTime) {
		s.Updated = parsed
	} else if ms, err := strconv.ParseInt(msg.UnixMillis, 10, 64); err == nil && ms >= 946684800000 {
		if parsed := time.UnixMilli(ms); !parsed.After(maxTime) {
			s.Updated = parsed
		}
	}
	return s
}
