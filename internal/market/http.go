package market

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Clients are reused across quote, catalog and chart requests. Their timeout
// includes response-body reads, and a caller's context can cancel them sooner.
var (
	yahooClient  = &http.Client{Timeout: 10 * time.Second}
	twseClient   = &http.Client{Timeout: 7 * time.Second}
	krakenClient = &http.Client{Timeout: 10 * time.Second}
)

func getMarketJSON(ctx context.Context, client *http.Client, endpoint, provider, userAgent string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s HTTP %d", provider, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("%s回傳資料超出大小限制", provider)
	}
	return body, nil
}
