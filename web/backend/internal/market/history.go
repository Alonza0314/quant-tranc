package market

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

//go:embed twse_daily.py
var dailyScript []byte

// DayFetcher fetches the whole market for one date (YYYY-MM-DD).
type DayFetcher func(ctx context.Context, date string) (*model.MarketDay, error)

// NewDayFetcher runs the embedded twse_daily.py. A trading day takes about
// five seconds: four requests, spaced out so TWSE does not block us.
func NewDayFetcher(python string, timeout time.Duration) DayFetcher {
	if python == "" {
		python = "python3"
	}
	if timeout < time.Minute {
		timeout = time.Minute
	}
	return func(ctx context.Context, date string) (*model.MarketDay, error) {
		runCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		var day model.MarketDay
		if err := runScript(runCtx, python, dailyScript, &day, date); err != nil {
			return nil, fmt.Errorf("daily %s %w", date, err)
		}
		return &day, nil
	}
}
