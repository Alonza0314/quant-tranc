package history

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/internal/market"
	"github.com/Alonza0314/quant-tranc/web/backend/logger"
	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

type memStore struct {
	mu   sync.Mutex
	days map[string]*model.MarketDay
}

func (m *memStore) SaveMarketDay(day *model.MarketDay) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.days[day.Date] = day
	return nil
}

func (m *memStore) StoredMarketDates() (map[string]bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string]bool{}
	for d := range m.days {
		out[d] = true
	}
	return out, nil
}

func (m *memStore) LoadMarketDays() ([]*model.MarketDay, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []*model.MarketDay{}
	for _, d := range m.days {
		if d.Trading {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out, nil
}

func TestSyncOnce(t *testing.T) {
	store := &memStore{days: map[string]*model.MarketDay{}}
	fetched := []string{}
	fetch := func(_ context.Context, date string) (*model.MarketDay, error) {
		fetched = append(fetched, date)
		switch date {
		case "2026-12-09": // today, TPEx not in yet
			return &model.MarketDay{Date: date, Trading: true, Rows: []model.DayRow{{Code: "2330", Close: 2130}}}, nil
		case "2026-12-07":
			return nil, errors.New("TWSE refused")
		case "2026-12-01": // older than a week and still empty: a holiday
			return &model.MarketDay{Date: date}, nil
		}
		return &model.MarketDay{Date: date, Trading: true, Complete: true, Rows: []model.DayRow{{Code: "2330", Close: 2100}}}, nil
	}
	s := NewSyncer(&SyncerIE{Store: store, Fetch: market.DayFetcher(fetch), HistoryDays: 10, Log: logger.NewBackendLogger("error", "", true).MktLog})
	s.now = func() time.Time { return time.Date(2026, 12, 9, 15, 0, 0, 0, market.Taipei) }

	s.SyncOnce(context.Background())

	// weekdays from 12-09 back to 11-29, newest first
	want := []string{"2026-12-09", "2026-12-08", "2026-12-07", "2026-12-04", "2026-12-03", "2026-12-02", "2026-12-01", "2026-11-30"}
	if len(fetched) != len(want) || fetched[0] != want[0] || fetched[7] != want[7] {
		t.Fatalf("fetched %v, want %v", fetched, want)
	}
	stored, _ := store.StoredMarketDates()
	if stored["2026-12-09"] || stored["2026-12-07"] {
		t.Errorf("an incomplete or failed recent day must be fetched again later: %v", stored)
	}
	if !stored["2026-12-01"] || !stored["2026-12-08"] {
		t.Errorf("settled days should be stored: %v", stored)
	}
	st := s.Status()
	if st.Syncing || st.TradingDays != 5 || st.LastDate != "2026-12-08" || st.LastError == "" {
		t.Errorf("unexpected status %+v", st)
	}

	// before the close is published, today is not asked for
	fetched = nil
	s.now = func() time.Time { return time.Date(2026, 12, 9, 10, 0, 0, 0, market.Taipei) }
	s.SyncOnce(context.Background())
	for _, d := range fetched {
		if d == "2026-12-09" {
			t.Errorf("today should wait for the close: %v", fetched)
		}
	}
}
