package processor

import (
	"context"
	"fmt"
	"github.com/Alonza0314/quant-tranc/web/backend/internal/market"
	"github.com/Alonza0314/quant-tranc/web/backend/model"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	maxQuoteCodes        = 50
	refreshSecondsOpen   = 5
	refreshSecondsClosed = 60
)

// four digits, then up to two more digits or letters: 2330, 00631L, 00400A
var stockCodePattern = regexp.MustCompile(`^[0-9]{4}[0-9A-Z]{0,2}$`)

// parseStockCodes turns "2330, 0050,2330" into ["2330", "0050"].
func parseStockCodes(raw string) ([]string, *model.ErrorDetail) {
	seen := map[string]bool{}
	codes := []string{}
	for _, part := range strings.Split(raw, ",") {
		code := strings.ToUpper(strings.TrimSpace(part))
		if code == "" || seen[code] {
			continue
		}
		if !stockCodePattern.MatchString(code) {
			return nil, &model.ErrorDetail{HttpStatus: http.StatusBadRequest, Detail: fmt.Sprintf("Invalid stock code: %s", code)}
		}
		seen[code] = true
		codes = append(codes, code)
	}
	if len(codes) == 0 {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadRequest, Detail: "At least one stock code is required"}
	}
	if len(codes) > maxQuoteCodes {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadRequest, Detail: fmt.Sprintf("At most %d stock codes per request", maxQuoteCodes)}
	}
	return codes, nil
}

func (p *Processor) GetQuotes(ctx context.Context, rawCodes string) (*model.ResponseQuotes, *model.ErrorDetail) {
	codes, errDetail := parseStockCodes(rawCodes)
	if errDetail != nil {
		return nil, errDetail
	}

	found, err := p.quoteSource.Quotes(ctx, codes)
	if err != nil {
		p.ProcLog.Errorf("Failed to fetch quotes for %v: %v", codes, err)
		// the exchange is another service: never answer 401 for it
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadGateway, Detail: "Failed to fetch quotes from TWSE"}
	}

	now := time.Now()
	resp := &model.ResponseQuotes{
		Quotes:         make([]model.Quote, 0, len(found)),
		NotFound:       []string{},
		MarketOpen:     market.SessionOpen(now),
		RefreshSeconds: refreshSecondsClosed,
		FetchedAt:      now,
	}
	if resp.MarketOpen {
		resp.RefreshSeconds = refreshSecondsOpen
	}
	for _, code := range codes {
		if q, ok := found[code]; ok {
			resp.Quotes = append(resp.Quotes, q)
		} else {
			resp.NotFound = append(resp.NotFound, code)
		}
	}
	sort.Strings(resp.NotFound)
	return resp, nil
}
