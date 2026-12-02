package market

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var tapeZone = time.FixedZone("UTC+8", 8*3600)

// US prints only carry a local clock. Require the provider's own dated session
// before combining NY trading across midnight in the provider's UTC+8 display.
func usTape(ctx context.Context, ticker, exchange string, s *Snapshot) bool {
	marketID := map[string]int{"NASDAQ": 105, "NYSE": 106, "AMEX": 107}[exchange]
	if marketID == 0 {
		return false
	}
	const base = "https://push2.eastmoney.com/api/qt/stock/"
	param := "?secid=" + url.QueryEscape(fmt.Sprintf("%d.%s", marketID, ticker))
	body, err := historyGET(ctx, base+"get"+param+"&fields=f43,f57,f58,f60,f86,f124,f59,f80")
	var q struct {
		Data struct {
			Ticker   string `json:"f57"`
			Sessions string `json:"f80"`
			Update   int64  `json:"f86"`
		}
	}
	if err != nil || json.Unmarshal(body, &q) != nil || q.Data.Ticker != ticker {
		return false
	}
	var periods []struct{ B, E int64 }
	if json.Unmarshal([]byte(q.Data.Sessions), &periods) != nil {
		return false
	}
	body, err = historyGET(ctx, base+"details/get"+param+"&fields1=f1,f2,f3,f4,f5&fields2=f51,f52,f53,f54,f55&pos=-10000")
	var result struct {
		Data struct {
			Code    string
			Market  int
			Details []string
		}
	}
	if err != nil || json.Unmarshal(body, &result) != nil || result.Data.Code != ticker || result.Data.Market != marketID {
		return false
	}
	anchor := time.Unix(q.Data.Update, 0)
	for i := len(periods) - 1; i >= 0; i-- {
		b, e := periods[i].B, periods[i].E
		open, err1 := time.ParseInLocation("200601021504", strconv.FormatInt(b, 10), tapeZone)
		closeTime, err2 := time.ParseInLocation("200601021504", strconv.FormatInt(e, 10), tapeZone)
		if err1 != nil || err2 != nil || closeTime.Before(open) || closeTime.Sub(open) > 24*time.Hour || anchor.Before(open) || anchor.After(closeTime.Add(15*time.Minute)) {
			continue
		}
		points := make(map[int64]float64)
		for _, row := range result.Data.Details {
			f := strings.Split(row, ",")
			if len(f) < 3 {
				continue
			}
			at, err := time.ParseInLocation("2006-01-02 15:04:05", open.Format("2006-01-02")+" "+f[0], tapeZone)
			if err != nil {
				continue
			}
			if at.Before(open) {
				at = at.AddDate(0, 0, 1)
			}
			price, err := strconv.ParseFloat(f[1], 64)
			size, es := strconv.ParseInt(f[2], 10, 64)
			if err == nil && es == nil && size > 0 && validPrice(price) && !at.Before(open) && !at.After(closeTime) && !at.After(anchor.Add(90*time.Second)) {
				points[at.Unix()] = price
			}
		}
		if len(points) > 1 && assignSecondHistory(s, points) == nil && len(s.Times) > 1 {
			s.Source, s.Interval, s.Currency = "東方財富", "逐筆明細（可能延遲）", "USD"
			return true
		}
	}
	return false
}

var (
	twTapeRow  = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	twTapeCell = regexp.MustCompile(`(?is)<td\b[^>]*>\s*([^<]*)\s*</td>`)
)

func taiwanTape(ctx context.Context, ticker string, s *Snapshot) bool {
	ref := FetchTWSE(ctx, s.Symbol)
	if ref.Err != nil || ref.Updated.IsZero() || ref.PreviousClose <= 0 {
		return false
	}
	date := ref.Updated.In(tapeZone).Format("20060102")
	address := "https://moneylink.com.tw/TWStock/StockTick.aspx?SymId=" + url.QueryEscape(ticker) + "&date=" + date
	body, err := historyGET(ctx, address)
	if err != nil {
		return false
	}
	return decodeTaiwanTape(string(body), ticker, ref, s)
}

func decodeTaiwanTape(body, ticker string, ref Snapshot, s *Snapshot) bool {
	// Some pages have a cached date in the header above a newer trade table.
	// Cross-check the requested instrument, actual exchange day, reference
	// close and trade clock. Closing auctions must also match the exchange price.
	if !strings.Contains(body, "/TWStock/StockChart.aspx?SymId="+ticker+"\"") {
		return false
	}
	_, table, ok := strings.Cut(body, `id="TickHeight"`)
	if !ok {
		return false
	}
	table, _, ok = strings.Cut(table, "</table>")
	if !ok {
		return false
	}
	date := ref.Updated.In(tapeZone).Format("20060102")
	points := make(map[int64]float64)
	confirmed := false
	var latestRegular int64
	for _, r := range twTapeRow.FindAllStringSubmatch(table, -1) {
		c := twTapeCell.FindAllStringSubmatch(r[1], -1)
		if len(c) != 6 {
			continue
		}
		at, err := time.ParseInLocation("20060102 15:04:05", date+" "+strings.TrimSpace(c[0][1]), tapeZone)
		price, ep := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(c[3][1]), ",", ""), 64)
		size, es := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(c[5][1]), ",", ""))
		if err != nil || ep != nil || es != nil || size <= 0 || !validPrice(price) || at.Hour() < 9 || at.Hour() > 13 || (at.Hour() == 13 && at.Minute() > 30) {
			continue
		}
		if latestRegular == 0 {
			latestRegular = at.Unix()
			delta := strings.Join(strings.Fields(c[4][1]), "")
			delta = strings.NewReplacer("▼", "-", "▲", "+", "▽", "-", "△", "+", "－", "-").Replace(delta)
			change, e := strconv.ParseFloat(delta, 64)
			if e != nil && (delta == "--" || delta == "平盤") {
				change, e = 0, nil
			}
			if e != nil || math.Abs(price-change-ref.PreviousClose) > .011 {
				return false
			}
			diff := ref.Updated.Sub(at)
			confirmed = diff >= -90*time.Second && diff <= 3*time.Minute
			if at.Hour() == 13 && at.Minute() == 30 {
				confirmed = math.Abs(price-ref.Price) < .011 && diff >= -time.Minute && diff <= 2*time.Hour
			}
			if !confirmed {
				return false
			}
		}
		if _, seen := points[at.Unix()]; !seen {
			points[at.Unix()] = price
		} // descending trade order
	}
	if !confirmed || len(points) < 2 {
		return false
	}
	// The close auction can be separated by five minutes of no trading.
	// Show the latest window containing a trend and retain the auction headline.
	if assignSessionHistory(s, points) != nil || len(s.Times) < 2 {
		return false
	}
	s.PreviousClose, s.Name = ref.PreviousClose, ref.Name
	s.Source, s.Interval, s.Currency = "富聯網", "成交明細（可能延遲）", "TWD"
	return true
}
