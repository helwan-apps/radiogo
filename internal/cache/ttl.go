// Package cache provides a tiny generic in-memory TTL cache.
package cache

import (
	"sync"
	"time"
)

type entry[V any] struct {
	val V
	exp time.Time
}

// TTL is a concurrency-safe cache whose entries expire after a fixed duration.
type TTL[V any] struct {
	mu    sync.Mutex
	items map[string]entry[V]
	ttl   time.Duration
	max   int
}

// New creates a cache holding at most max entries (0 = unlimited).
func New[V any](ttl time.Duration, max int) *TTL[V] {
	return &TTL[V]{items: make(map[string]entry[V]), ttl: ttl, max: max}
}

// Get returns the value if present and not expired.
func (c *TTL[V]) Get(key string) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok || time.Now().After(e.exp) {
		if ok {
			delete(c.items, key)
		}
		var zero V
		return zero, false
	}
	return e.val, true
}

// Set stores a value, evicting expired (then arbitrary) entries when full.
func (c *TTL[V]) Set(key string, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.max > 0 && len(c.items) >= c.max {
		now := time.Now()
		for k, e := range c.items {
			if now.After(e.exp) {
				delete(c.items, k)
			}
		}
		for k := range c.items {
			if len(c.items) < c.max {
				break
			}
			delete(c.items, k)
		}
	}
	c.items[key] = entry[V]{val: val, exp: time.Now().Add(c.ttl)}
}
