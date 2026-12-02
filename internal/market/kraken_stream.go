package market

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// StreamKrakenTrades subscribes only to the requested public USD spot market.
// The same exchange timestamps are used for REST backfill and live trades.
func StreamKrakenTrades(ctx context.Context, symbol string, receive func(time.Time, float64)) error {
	if _, err := KrakenPair(symbol); err != nil {
		return err
	}
	pair := strings.TrimSuffix(symbol, ":CRYPTO") + "/USD"
	dial, cancel := context.WithTimeout(ctx, 9*time.Second)
	conn, _, err := websocket.Dial(dial, "wss://ws.kraken.com/v2", nil)
	cancel()
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	payload, err := json.Marshal(map[string]any{"method": "subscribe", "params": map[string]any{"channel": "trade", "symbol": []string{pair}, "snapshot": true}})
	if err != nil {
		return err
	}
	write, end := context.WithTimeout(ctx, 5*time.Second)
	err = conn.Write(write, websocket.MessageText, payload)
	end()
	if err != nil {
		return err
	}
	for {
		read, stop := context.WithTimeout(ctx, 30*time.Second)
		_, data, err := conn.Read(read)
		stop()
		if err != nil {
			return err
		}
		if err := readTradeEvent(data, pair, receive); err != nil {
			return err
		}
	}
}

func readTradeEvent(data []byte, pair string, receive func(time.Time, float64)) error {
	var event struct {
		Channel, Error string
		Data           []struct {
			Symbol    string
			Price     float64
			Timestamp time.Time
		}
	}
	if err := json.Unmarshal(data, &event); err != nil {
		return err
	}
	if event.Error != "" {
		return errors.New(event.Error)
	}
	if event.Channel != "trade" {
		return nil
	}
	for _, v := range event.Data {
		if v.Symbol == pair && validPrice(v.Price) && !v.Timestamp.IsZero() {
			receive(v.Timestamp, v.Price)
		}
	}
	return nil
}
