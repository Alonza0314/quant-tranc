package market

import (
	"context"
	_ "embed"
	"fmt"
	"github.com/Alonza0314/quant-tranc/web/backend/model"
	"sync"
	"time"

	loggergoModel "github.com/Alonza0314/logger-go/v2/model"
)

//go:embed twse_quote.py
var quoteScript []byte

// Runner fetches raw quotes for codes; the default runs the embedded Python script.
type Runner func(ctx context.Context, codes []string) ([]model.Quote, error)

type QuoteSourceIE struct {
	Python   string
	Timeout  time.Duration
	CacheTTL time.Duration

	// Runner replaces the Python script, for tests
	Runner Runner

	Log loggergoModel.LoggerInterface
}

type cachedQuote struct {
	quote     model.Quote
	found     bool
	fetchedAt time.Time
}

// QuoteSource serves quotes from a short-lived cache so that every open page
// polling at once costs the exchange one request per cache period.
type QuoteSource struct {
	mu    sync.Mutex
	cache map[string]cachedQuote

	run     Runner
	timeout time.Duration
	ttl     time.Duration
	now     func() time.Time

	log loggergoModel.LoggerInterface
}

func NewQuoteSource(ie *QuoteSourceIE) *QuoteSource {
	s := &QuoteSource{
		cache:   map[string]cachedQuote{},
		run:     ie.Runner,
		timeout: ie.Timeout,
		ttl:     ie.CacheTTL,
		now:     time.Now,
		log:     ie.Log,
	}
	if s.timeout <= 0 {
		s.timeout = 10 * time.Second
	}
	if s.run == nil {
		python := ie.Python
		if python == "" {
			python = "python3"
		}
		if err := checkPython(python); err != nil {
			s.log.Warnf("%s not found, quotes will fail until it is installed: %v", python, err)
		}
		s.run = pythonRunner(python)
	}
	return s
}

// Quotes returns the latest quote for each code it can find. Codes the
// exchange does not know are missing from the map.
func (s *QuoteSource) Quotes(ctx context.Context, codes []string) (map[string]model.Quote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	stale := make([]string, 0, len(codes))
	for _, code := range codes {
		if c, ok := s.cache[code]; !ok || now.Sub(c.fetchedAt) >= s.ttl {
			stale = append(stale, code)
		}
	}

	if len(stale) > 0 {
		runCtx, cancel := context.WithTimeout(ctx, s.timeout)
		defer cancel()

		quotes, err := s.run(runCtx, stale)
		if err != nil {
			return nil, err
		}
		got := make(map[string]model.Quote, len(quotes))
		for _, q := range quotes {
			got[q.Code] = q
		}
		for _, code := range stale {
			q, found := got[code]
			s.cache[code] = cachedQuote{quote: q, found: found, fetchedAt: now}
		}
		s.log.Debugf("Fetched %d of %d quotes from TWSE", len(quotes), len(stale))
	}

	out := make(map[string]model.Quote, len(codes))
	for _, code := range codes {
		if c := s.cache[code]; c.found {
			out[code] = c.quote
		}
	}
	return out, nil
}

func pythonRunner(python string) Runner {
	return func(ctx context.Context, codes []string) ([]model.Quote, error) {
		var result struct {
			Quotes []model.Quote `json:"quotes"`
		}
		if err := runScript(ctx, python, quoteScript, &result, codes...); err != nil {
			return nil, fmt.Errorf("quote %w", err)
		}
		return result.Quotes, nil
	}
}
