package market

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/model"

	loggergoModel "github.com/Alonza0314/logger-go/v2/model"
)

//go:embed twse_stock.py
var stockScript []byte

const (
	// daily bars change once a day, valuation and profile even less often
	stockDetailTTL = 30 * time.Minute
	// Yahoo's one-minute series gains a point a minute
	stockIntradayTTL = 30 * time.Second
)

type DetailRunner func(ctx context.Context, code string) (*model.StockDetail, error)
type IntradayRunner func(ctx context.Context, code, market string) (*model.StockIntraday, error)

type StockSourceIE struct {
	Python  string
	Timeout time.Duration

	// replace the Python script, for tests
	DetailRunner   DetailRunner
	IntradayRunner IntradayRunner

	Log loggergoModel.LoggerInterface
}

// StockSource serves the slower per-stock data behind the stock page.
type StockSource struct {
	detail   *keyedCache[*model.StockDetail]
	intraday *keyedCache[*model.StockIntraday]

	runDetail   DetailRunner
	runIntraday IntradayRunner
	timeout     time.Duration

	log loggergoModel.LoggerInterface
}

func NewStockSource(ie *StockSourceIE) *StockSource {
	s := &StockSource{
		detail:      newKeyedCache[*model.StockDetail](stockDetailTTL),
		intraday:    newKeyedCache[*model.StockIntraday](stockIntradayTTL),
		runDetail:   ie.DetailRunner,
		runIntraday: ie.IntradayRunner,
		timeout:     ie.Timeout,
		log:         ie.Log,
	}
	// the detail script makes several requests, spaced out for TWSE
	if s.timeout < 30*time.Second {
		s.timeout = 30 * time.Second
	}
	python := ie.Python
	if python == "" {
		python = "python3"
	}
	if s.runDetail == nil {
		s.runDetail = func(ctx context.Context, code string) (*model.StockDetail, error) {
			var d model.StockDetail
			if err := runScript(ctx, python, stockScript, &d, "detail", code); err != nil {
				return nil, fmt.Errorf("stock detail %w", err)
			}
			return &d, nil
		}
	}
	if s.runIntraday == nil {
		s.runIntraday = func(ctx context.Context, code, market string) (*model.StockIntraday, error) {
			var d model.StockIntraday
			if err := runScript(ctx, python, stockScript, &d, "intraday", code, market); err != nil {
				return nil, fmt.Errorf("stock intraday %w", err)
			}
			return &d, nil
		}
	}
	return s
}

// Detail returns daily bars, valuation and company facts. A code the exchange
// does not know comes back with Found false, and is cached like any other.
func (s *StockSource) Detail(ctx context.Context, code string) (*model.StockDetail, time.Time, error) {
	return s.detail.get(ctx, code, func(ctx context.Context) (*model.StockDetail, error) {
		runCtx, cancel := context.WithTimeout(ctx, s.timeout)
		defer cancel()
		d, err := s.runDetail(runCtx, code)
		if err != nil {
			return nil, err
		}
		if d.Daily == nil {
			d.Daily = []model.DailyBar{}
		}
		s.log.Debugf("Fetched detail of %s: %d daily bars", code, len(d.Daily))
		return d, nil
	})
}

// Intraday returns the latest session's one-minute closes. market is tse or otc.
func (s *StockSource) Intraday(ctx context.Context, code, market string) (*model.StockIntraday, time.Time, error) {
	return s.intraday.get(ctx, code, func(ctx context.Context) (*model.StockIntraday, error) {
		runCtx, cancel := context.WithTimeout(ctx, s.timeout)
		defer cancel()
		d, err := s.runIntraday(runCtx, code, market)
		if err != nil {
			return nil, err
		}
		if d.Series == nil {
			d.Series = []model.PricePoint{}
		}
		return d, nil
	})
}
