package market

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/logger"
	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

func TestSnapshotIsCachedForTTL(t *testing.T) {
	calls := 0
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, Taipei)
	s := NewOverviewSource(&OverviewSourceIE{
		CacheTTL: 5 * time.Second,
		Runner: func(context.Context) (*model.MarketSnapshot, error) {
			calls++
			return &model.MarketSnapshot{Indexes: []model.MarketIndex{{Code: "t00"}}}, nil
		},
		Log: logger.NewBackendLogger("error", "", true).MktLog,
	})
	s.now = func() time.Time { return now }

	snap, _, err := s.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snap.Indexes[0].Series == nil {
		t.Error("a missing series should become an empty list, not null")
	}

	now = now.Add(3 * time.Second)
	if _, _, err := s.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("expected the cached snapshot within the TTL, got %d fetches", calls)
	}

	now = now.Add(3 * time.Second)
	if _, _, err := s.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("expected a refetch after the TTL, got %d fetches", calls)
	}
}

func TestSnapshotReturnsRunnerError(t *testing.T) {
	s := NewOverviewSource(&OverviewSourceIE{
		Runner: func(context.Context) (*model.MarketSnapshot, error) { return nil, errors.New("down") },
		Log:    logger.NewBackendLogger("error", "", true).MktLog,
	})
	if _, _, err := s.Snapshot(context.Background()); err == nil {
		t.Fatal("expected the runner's error")
	}
}
