package market

import (
	"context"
	_ "embed"
	"fmt"
	"sync"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/model"

	loggergoModel "github.com/Alonza0314/logger-go/v2/model"
)

//go:embed twse_market.py
var marketScript []byte

// SnapshotRunner fetches the market snapshot; the default runs the embedded Python script.
type SnapshotRunner func(ctx context.Context) (*model.MarketSnapshot, error)

type OverviewSourceIE struct {
	Python   string
	Timeout  time.Duration
	CacheTTL time.Duration

	// Runner replaces the Python script, for tests
	Runner SnapshotRunner

	Log loggergoModel.LoggerInterface
}

// OverviewSource serves the index snapshot from a short-lived cache, shared by
// every open overview page.
type OverviewSource struct {
	mu        sync.Mutex
	snapshot  *model.MarketSnapshot
	fetchedAt time.Time

	run     SnapshotRunner
	timeout time.Duration
	ttl     time.Duration
	now     func() time.Time

	log loggergoModel.LoggerInterface
}

func NewOverviewSource(ie *OverviewSourceIE) *OverviewSource {
	s := &OverviewSource{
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
		s.run = func(ctx context.Context) (*model.MarketSnapshot, error) {
			var snap model.MarketSnapshot
			if err := runScript(ctx, python, marketScript, &snap); err != nil {
				return nil, fmt.Errorf("market %w", err)
			}
			return &snap, nil
		}
	}
	return s
}

// Snapshot returns the cached snapshot, refetching it once it is older than the TTL.
func (s *OverviewSource) Snapshot(ctx context.Context) (*model.MarketSnapshot, time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	if s.snapshot != nil && now.Sub(s.fetchedAt) < s.ttl {
		return s.snapshot, s.fetchedAt, nil
	}

	runCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	snap, err := s.run(runCtx)
	if err != nil {
		return nil, time.Time{}, err
	}
	if snap.Indexes == nil {
		snap.Indexes = []model.MarketIndex{}
	}
	for i := range snap.Indexes {
		if snap.Indexes[i].Series == nil {
			snap.Indexes[i].Series = []model.PricePoint{}
		}
	}
	s.snapshot, s.fetchedAt = snap, now
	s.log.Debugf("Fetched market snapshot with %d indexes", len(snap.Indexes))
	return snap, now, nil
}
