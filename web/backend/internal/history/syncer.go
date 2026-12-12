// Package history keeps the stored market history up to date in the
// background and serves it to the strategies as an in-memory panel.
package history

import (
	"context"
	"sync"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/internal/market"
	"github.com/Alonza0314/quant-tranc/web/backend/internal/quant"
	"github.com/Alonza0314/quant-tranc/web/backend/model"

	loggergoModel "github.com/Alonza0314/logger-go/v2/model"
)

type Store interface {
	SaveMarketDay(day *model.MarketDay) error
	StoredMarketDates() (map[string]bool, error)
	LoadMarketDays() ([]*model.MarketDay, error)
}

type SyncerIE struct {
	Store       Store
	Fetch       market.DayFetcher
	HistoryDays int           // calendar days to keep
	Interval    time.Duration // between passes
	Pause       time.Duration // between two fetched dates
	Log         loggergoModel.LoggerInterface
}

type Syncer struct {
	store       Store
	fetch       market.DayFetcher
	historyDays int
	interval    time.Duration
	pause       time.Duration
	now         func() time.Time
	log         loggergoModel.LoggerInterface

	mu     sync.RWMutex
	panel  *quant.Panel
	status model.HistoryStatus

	cancel context.CancelFunc
	done   chan struct{}
}

const (
	// recent days are refetched until both exchanges and the P/E tables are in
	settleDays = 7
	// rebuild the panel every this many new days while backfilling
	rebuildEvery = 40
	// data for today is published after the close; do not ask before this
	publishHour, publishMinute = 14, 30
)

func NewSyncer(ie *SyncerIE) *Syncer {
	s := &Syncer{
		store: ie.Store, fetch: ie.Fetch, historyDays: ie.HistoryDays,
		interval: ie.Interval, pause: ie.Pause, now: time.Now, log: ie.Log,
		panel: quant.BuildPanel(nil),
	}
	if s.historyDays <= 0 {
		s.historyDays = 1095
	}
	if s.interval <= 0 {
		s.interval = 30 * time.Minute
	}
	return s
}

// Panel is the latest built history; never nil.
func (s *Syncer) Panel() *quant.Panel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.panel
}

func (s *Syncer) Status() model.HistoryStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.status
}

// Start loads what is stored, then syncs in the background until Stop.
func (s *Syncer) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.done = make(chan struct{})
	go func() {
		defer close(s.done)
		s.rebuild()
		for {
			s.SyncOnce(ctx)
			select {
			case <-ctx.Done():
				return
			case <-time.After(s.interval):
			}
		}
	}()
}

func (s *Syncer) Stop() {
	if s.cancel != nil {
		s.cancel()
		<-s.done
	}
}

// pendingDates lists the weekdays in the window that still need fetching, newest first.
func (s *Syncer) pendingDates(stored map[string]bool) []string {
	now := s.now().In(market.Taipei)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, market.Taipei)
	day := today
	if now.Hour()*60+now.Minute() < publishHour*60+publishMinute {
		day = day.AddDate(0, 0, -1)
	}
	oldest := today.AddDate(0, 0, -s.historyDays)
	out := []string{}
	for ; !day.Before(oldest); day = day.AddDate(0, 0, -1) {
		if wd := day.Weekday(); wd == time.Saturday || wd == time.Sunday {
			continue
		}
		if date := day.Format("2006-01-02"); !stored[date] {
			out = append(out, date)
		}
	}
	return out
}

// SyncOnce fetches every missing date, newest first, so recent data is usable early.
func (s *Syncer) SyncOnce(ctx context.Context) {
	stored, err := s.store.StoredMarketDates()
	if err != nil {
		s.setError(err)
		return
	}
	dates := s.pendingDates(stored)
	s.mu.Lock()
	s.status.Syncing, s.status.Done, s.status.Total, s.status.LastError = len(dates) > 0, 0, len(dates), ""
	s.mu.Unlock()
	if len(dates) == 0 {
		s.finish()
		return
	}
	s.log.Infof("Syncing %d market days, %s back to %s", len(dates), dates[0], dates[len(dates)-1])

	settled := s.now().In(market.Taipei).AddDate(0, 0, -settleDays).Format("2006-01-02")
	added := 0
	for i, date := range dates {
		if ctx.Err() != nil {
			return
		}
		if i > 0 && s.pause > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(s.pause):
			}
		}
		day, err := s.fetch(ctx, date)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			s.log.Warnf("Failed to fetch %s: %v", date, err)
			s.setError(err)
		} else if day.Complete || date < settled {
			if err := s.store.SaveMarketDay(day); err != nil {
				s.setError(err)
			} else if day.Trading {
				added++
			}
		}
		s.mu.Lock()
		s.status.Done = i + 1
		s.mu.Unlock()
		if added > 0 && added%rebuildEvery == 0 {
			s.rebuild()
		}
	}
	if added > 0 {
		s.rebuild()
	}
	s.finish()
}

func (s *Syncer) finish() {
	s.mu.Lock()
	s.status.Syncing = false
	s.status.LastSyncAt = s.now().Format(time.RFC3339)
	s.mu.Unlock()
}

func (s *Syncer) setError(err error) {
	s.mu.Lock()
	s.status.LastError = err.Error()
	s.mu.Unlock()
}

func (s *Syncer) rebuild() {
	days, err := s.store.LoadMarketDays()
	if err != nil {
		s.log.Errorf("Failed to load market history: %v", err)
		s.setError(err)
		return
	}
	panel := quant.BuildPanel(days)
	s.mu.Lock()
	s.panel = panel
	s.status.TradingDays, s.status.Stocks = len(panel.Dates), len(panel.Stocks)
	if len(panel.Dates) > 0 {
		s.status.FirstDate, s.status.LastDate = panel.Dates[0], panel.Dates[len(panel.Dates)-1]
	}
	s.mu.Unlock()
	s.log.Infof("Market history ready: %d trading days, %d stocks", len(panel.Dates), len(panel.Stocks))
}
