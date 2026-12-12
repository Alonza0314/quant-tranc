package market

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestKeyedCacheReusesValueWithinTTL(t *testing.T) {
	c := newKeyedCache[int](time.Minute)
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, Taipei)
	c.now = func() time.Time { return now }

	calls := 0
	fetch := func(context.Context) (int, error) { calls++; return calls, nil }

	v, _, _ := c.get(context.Background(), "2330", fetch)
	v2, _, _ := c.get(context.Background(), "2330", fetch)
	if v != 1 || v2 != 1 {
		t.Fatalf("got %d then %d, want the cached 1 twice", v, v2)
	}
	if v3, _, _ := c.get(context.Background(), "0050", fetch); v3 != 2 {
		t.Fatalf("another key should fetch on its own, got %d", v3)
	}

	now = now.Add(time.Minute)
	if v4, _, _ := c.get(context.Background(), "2330", fetch); v4 != 3 {
		t.Fatalf("expected a refetch after the TTL, got %d", v4)
	}
}

func TestKeyedCacheDoesNotKeepErrors(t *testing.T) {
	c := newKeyedCache[int](time.Minute)
	if _, _, err := c.get(context.Background(), "k", func(context.Context) (int, error) { return 0, errors.New("down") }); err == nil {
		t.Fatal("expected the fetch error")
	}
	if v, _, err := c.get(context.Background(), "k", func(context.Context) (int, error) { return 7, nil }); err != nil || v != 7 {
		t.Fatalf("a failed fetch must not be cached, got %d, %v", v, err)
	}
}

func TestKeyedCacheSharesConcurrentFetch(t *testing.T) {
	c := newKeyedCache[int](time.Minute)
	var calls atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_, _, _ = c.get(context.Background(), "2330", func(context.Context) (int, error) {
				calls.Add(1)
				time.Sleep(20 * time.Millisecond)
				return 1, nil
			})
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("concurrent requests for one key should share a fetch, got %d", calls.Load())
	}
}
