package market

import (
	"context"
	"errors"
	"github.com/Alonza0314/quant-tranc/web/backend/logger"
	"github.com/Alonza0314/quant-tranc/web/backend/model"
	"reflect"
	"sort"
	"testing"
	"time"
)

type fakeExchange struct {
	known map[string]model.Quote
	calls [][]string
	err   error
}

func (f *fakeExchange) run(_ context.Context, codes []string) ([]model.Quote, error) {
	f.calls = append(f.calls, append([]string(nil), codes...))
	if f.err != nil {
		return nil, f.err
	}
	out := []model.Quote{}
	for _, c := range codes {
		if q, ok := f.known[c]; ok {
			out = append(out, q)
		}
	}
	return out, nil
}

func newTestSource(f *fakeExchange, now *time.Time) *QuoteSource {
	s := NewQuoteSource(&QuoteSourceIE{
		CacheTTL: 5 * time.Second,
		Runner:   f.run,
		Log:      logger.NewBackendLogger("error", "", true).MktLog,
	})
	s.now = func() time.Time { return *now }
	return s
}

func keys(m map[string]model.Quote) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestQuotesCachesFoundAndMissingCodes(t *testing.T) {
	f := &fakeExchange{known: map[string]model.Quote{"2330": {Code: "2330"}, "0050": {Code: "0050"}}}
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, Taipei)
	s := newTestSource(f, &now)

	got, err := s.Quotes(context.Background(), []string{"2330", "9999"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(keys(got), []string{"2330"}) {
		t.Fatalf("got %v, want only 2330", keys(got))
	}

	// within the TTL only the new code is fetched; 9999 stays cached as missing
	now = now.Add(2 * time.Second)
	got, err = s.Quotes(context.Background(), []string{"2330", "9999", "0050"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(keys(got), []string{"0050", "2330"}) {
		t.Fatalf("got %v, want 0050 and 2330", keys(got))
	}
	if want := [][]string{{"2330", "9999"}, {"0050"}}; !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls %v, want %v", f.calls, want)
	}

	// after the TTL the stale codes are fetched again
	now = now.Add(4 * time.Second)
	if _, err := s.Quotes(context.Background(), []string{"2330"}); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 3 {
		t.Fatalf("expected a refetch after the TTL, calls %v", f.calls)
	}
}

func TestQuotesReturnsRunnerError(t *testing.T) {
	f := &fakeExchange{err: errors.New("exchange down")}
	now := time.Now()
	s := newTestSource(f, &now)

	if _, err := s.Quotes(context.Background(), []string{"2330"}); err == nil {
		t.Fatal("expected the runner's error")
	}
}
