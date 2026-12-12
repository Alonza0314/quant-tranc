package market

import (
	"context"
	"sync"
	"time"
)

type cacheEntry[V any] struct {
	value     V
	fetchedAt time.Time
}

// keyedCache keeps one value per key for ttl. Each key has its own lock, so a
// slow fetch for one stock does not hold up requests for another, and
// concurrent requests for the same key share one fetch.
type keyedCache[V any] struct {
	mu      sync.Mutex
	entries map[string]*cacheEntry[V]
	locks   map[string]*sync.Mutex
	ttl     time.Duration
	now     func() time.Time
}

func newKeyedCache[V any](ttl time.Duration) *keyedCache[V] {
	return &keyedCache[V]{
		entries: map[string]*cacheEntry[V]{},
		locks:   map[string]*sync.Mutex{},
		ttl:     ttl,
		now:     time.Now,
	}
}

func (c *keyedCache[V]) get(ctx context.Context, key string, fetch func(context.Context) (V, error)) (V, time.Time, error) {
	c.mu.Lock()
	lock, ok := c.locks[key]
	if !ok {
		lock = &sync.Mutex{}
		c.locks[key] = lock
	}
	c.mu.Unlock()

	lock.Lock()
	defer lock.Unlock()

	c.mu.Lock()
	entry := c.entries[key]
	now := c.now()
	c.mu.Unlock()
	if entry != nil && now.Sub(entry.fetchedAt) < c.ttl {
		return entry.value, entry.fetchedAt, nil
	}

	value, err := fetch(ctx)
	if err != nil {
		var zero V
		return zero, time.Time{}, err
	}
	c.mu.Lock()
	c.entries[key] = &cacheEntry[V]{value: value, fetchedAt: now}
	c.mu.Unlock()
	return value, now, nil
}
