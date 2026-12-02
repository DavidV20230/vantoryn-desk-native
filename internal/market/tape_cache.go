package market

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Only persist validated equity prints. A fallback minute chart must not
// overwrite a finer tape from the same trading session.
func (s Snapshot) HasEquityTape() bool {
	switch s.Source {
	case "Cboe BZX", "Cboe BYX", "Cboe BZX／BYX", "Cboe EDGX", "Alpaca IEX", "東方財富", "富聯網":
		return true
	}
	return false
}

func validTape(s Snapshot, symbol string, now time.Time) bool {
	n := len(s.Times)
	if !s.HasEquityTape() || s.Err != nil || s.Range != "1S" || s.Symbol != symbol || n < 2 || n > 120 || len(s.Prices) != n || !validPrice(s.Price) {
		return false
	}
	first, last := s.Times[0], s.Times[n-1]
	if first < now.AddDate(0, 0, -10).Unix() || last-first > 119 || last > now.Add(2*time.Minute).Unix() || s.Updated.Unix() < last || s.Updated.Unix() > now.Add(2*time.Minute).Unix() {
		return false
	}
	for i, p := range s.Prices {
		if !validPrice(p) || (i > 0 && s.Times[i] <= s.Times[i-1]) {
			return false
		}
	}
	return true
}

func tapeFile(root, symbol string) string {
	sum := sha256.Sum256([]byte(symbol))
	return filepath.Join(root, "stock-tape", fmt.Sprintf("%x.json", sum[:12]))
}

func ReadEquityTape(root, symbol string) (Snapshot, bool) {
	f, err := os.Open(tapeFile(root, symbol))
	if err != nil {
		return Snapshot{}, false
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 64<<10))
	var s Snapshot
	if err != nil || len(b) >= 64<<10 || json.Unmarshal(b, &s) != nil || !validTape(s, symbol, time.Now()) {
		return Snapshot{}, false
	}
	s.Cached = true
	return s, true
}

var tapeWriteMu sync.Mutex

func SaveEquityTape(root string, s Snapshot) {
	if !validTape(s, s.Symbol, time.Now()) || s.Cached {
		return
	}
	tapeWriteMu.Lock()
	defer tapeWriteMu.Unlock()
	if prev, ok := ReadEquityTape(root, s.Symbol); ok {
		end, old := s.Times[len(s.Times)-1], prev.Times[len(prev.Times)-1]
		if old > end || (old == end && prev.Updated.Equal(s.Updated) && prev.Price == s.Price && slices.Equal(prev.Times, s.Times) && slices.Equal(prev.Prices, s.Prices)) {
			return
		}
	}
	path := tapeFile(root, s.Symbol)
	if os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tape-*")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(s)
	closeErr := f.Close()
	if err == nil && closeErr == nil {
		_ = os.Rename(f.Name(), path)
	}
}

// Compare the exchange date rather than the viewer's time zone.
func PreferSavedTape(saved, fresh Snapshot) bool {
	if !saved.HasEquityTape() || len(saved.Times) < 2 || fresh.HasEquityTape() {
		return false
	}
	if len(fresh.Times) == 0 {
		return true
	}
	zone := tapeZone
	if !strings.HasSuffix(saved.Symbol, ":TPE") && !strings.HasSuffix(saved.Symbol, ":TWO") {
		var err error
		zone, err = time.LoadLocation("America/New_York")
		if err != nil {
			return false
		}
	}
	old := saved.Updated.In(zone).Format("20060102")
	next := time.Unix(fresh.Times[len(fresh.Times)-1], 0).In(zone).Format("20060102")
	return old > next || (old == next && fresh.Times[len(fresh.Times)-1] <= saved.Updated.Add(3*time.Minute).Unix())
}
