package processor

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/internal/market"
	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

const (
	intradayRefreshOpen   = 30
	intradayRefreshClosed = 600
)

func parseStockCode(raw string) (string, *model.ErrorDetail) {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if !stockCodePattern.MatchString(code) {
		return "", &model.ErrorDetail{HttpStatus: http.StatusBadRequest, Detail: "Invalid stock code: " + code}
	}
	return code, nil
}

func (p *Processor) GetStockDetail(ctx context.Context, rawCode string) (*model.ResponseStockDetail, *model.ErrorDetail) {
	code, errDetail := parseStockCode(rawCode)
	if errDetail != nil {
		return nil, errDetail
	}

	d, fetchedAt, err := p.stockSource.Detail(ctx, code)
	if err != nil {
		p.ProcLog.Errorf("Failed to fetch detail of %s: %v", code, err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadGateway, Detail: "Failed to fetch stock data from TWSE"}
	}
	if !d.Found {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusNotFound, Detail: "Stock not found: " + code}
	}

	return &model.ResponseStockDetail{
		Code:      d.Code,
		Name:      d.Name,
		Market:    d.Market,
		Industry:  d.Industry,
		Daily:     d.Daily,
		Valuation: d.Valuation,
		Profile:   d.Profile,
		FetchedAt: fetchedAt,
	}, nil
}

func (p *Processor) GetStockIntraday(ctx context.Context, rawCode string) (*model.ResponseStockIntraday, *model.ErrorDetail) {
	code, errDetail := parseStockCode(rawCode)
	if errDetail != nil {
		return nil, errDetail
	}

	// the live quote says which board the stock trades on, and its previous close
	quotes, err := p.quoteSource.Quotes(ctx, []string{code})
	if err != nil {
		p.ProcLog.Errorf("Failed to fetch quote of %s: %v", code, err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadGateway, Detail: "Failed to fetch quotes from TWSE"}
	}
	quote, ok := quotes[code]
	if !ok {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusNotFound, Detail: "Stock not found: " + code}
	}

	d, fetchedAt, err := p.stockSource.Intraday(ctx, code, quote.Market)
	if err != nil {
		p.ProcLog.Errorf("Failed to fetch intraday of %s: %v", code, err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadGateway, Detail: "Failed to fetch intraday prices"}
	}

	resp := &model.ResponseStockIntraday{
		Code:           code,
		Date:           d.Date,
		PrevClose:      quote.PrevClose,
		Series:         d.Series,
		MarketOpen:     market.SessionOpen(time.Now()),
		RefreshSeconds: intradayRefreshClosed,
		FetchedAt:      fetchedAt,
	}
	if resp.MarketOpen {
		resp.RefreshSeconds = intradayRefreshOpen
	}
	return resp, nil
}
