package processor

import (
	"context"
	"net/http"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/internal/market"
	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

func (p *Processor) GetMarketOverview(ctx context.Context) (*model.ResponseMarketOverview, *model.ErrorDetail) {
	snap, fetchedAt, err := p.overviewSource.Snapshot(ctx)
	if err != nil {
		p.ProcLog.Errorf("Failed to fetch market overview: %v", err)
		// the exchange is another service: never answer 401 for it
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadGateway, Detail: "Failed to fetch market data from TWSE"}
	}

	resp := &model.ResponseMarketOverview{
		MarketSnapshot: *snap,
		MarketOpen:     market.SessionOpen(time.Now()),
		RefreshSeconds: refreshSecondsClosed,
		FetchedAt:      fetchedAt,
	}
	if resp.MarketOpen {
		resp.RefreshSeconds = refreshSecondsOpen
	}
	return resp, nil
}
