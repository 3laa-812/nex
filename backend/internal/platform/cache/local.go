// Package cache provides small, bounded, TTL-based caches for hot reads.
//
// Three helpers live here:
//   - Local: an in-process map with TTL and jitter, sharded locks.
//   - Cache: a Local cache wrapped in singleflight loading (see 12 §3.4).
//   - Redis: a Redis cache-aside wrapper.
package cache

import (
	"hash/fnv"
	"math/rand"
	"sync"
	"time"
)

// LocalOptions configure a Local cache.
type LocalOptions struct {
	// TTL is the base time-to-live for entries. Zero means no expiry.
	TTL time.Duration
	// Jitter is the maximum random jitter added to or subtracted from TTL.
	Jitter time.Duration
	// MaxEntries bounds the number of entries. Zero means unbounded.
	MaxEntries int
	// Shards is the number of lock shards. Zero or negative means one.
	Shards int
	// Now overrides the clock; useful in tests. Defaults to time.Now.
	Now func() time.Time
}

// Local is a sharded in-process cache.
type Local[T any] struct {
	opts   LocalOptions
	shards []localShard[T]
	now    func() time.Time
}

type localShard[T any] struct {
	mu    sync.Mutex
	items map[string]localEntry[T]
}

type localEntry[T any] struct {
	value   T
	expires time.Time
}

// NewLocal builds a Local cache.
func NewLocal[T any](opts LocalOptions) *Local[T] {
	if opts.Shards <= 0 {
		opts.Shards = 1
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	shards := make([]localShard[T], opts.Shards)
	for i := range shards {
		shards[i].items = make(map[string]localEntry[T])
	}
	return &Local[T]{opts: opts, shards: shards, now: opts.Now}
}

func (c *Local[T]) shardFor(key string) *localShard[T] {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	// The shard count is small and positive, so the conversion is safe.
	return &c.shards[h.Sum32()%uint32(len(c.shards))] //nolint:gosec // G115: bounded by the shard count
}

func (c *Local[T]) nowTime() time.Time { return c.now().UTC() }

// Get returns the value for key if it exists and has not expired.
func (c *Local[T]) Get(key string) (T, bool) {
	sh := c.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	e, ok := sh.items[key]
	if !ok {
		var zero T
		return zero, false
	}
	if !e.expires.IsZero() && c.nowTime().After(e.expires) {
		delete(sh.items, key)
		var zero T
		return zero, false
	}
	return e.value, true
}

// Set stores value under key. An optional ttl overrides the configured TTL.
func (c *Local[T]) Set(key string, value T, ttl ...time.Duration) {
	base := c.opts.TTL
	if len(ttl) > 0 {
		base = ttl[0]
	}
	expiry := time.Time{}
	if base > 0 {
		expiry = c.nowTime().Add(c.jitter(base))
	}
	sh := c.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if c.opts.MaxEntries > 0 {
		if _, exists := sh.items[key]; !exists && len(sh.items) >= c.opts.MaxEntries {
			c.evictOne(sh)
		}
	}
	sh.items[key] = localEntry[T]{value: value, expires: expiry}
}

// Delete removes key.
func (c *Local[T]) Delete(key string) {
	sh := c.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	delete(sh.items, key)
}

// Len returns the number of stored entries (including not-yet-evicted expired).
func (c *Local[T]) Len() int {
	total := 0
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		total += len(sh.items)
		sh.mu.Unlock()
	}
	return total
}

func (c *Local[T]) evictOne(sh *localShard[T]) {
	// The shard is already locked by the caller. Drop an expired entry first,
	// then any single entry.
	now := c.nowTime()
	for k, e := range sh.items {
		if !e.expires.IsZero() && now.After(e.expires) {
			delete(sh.items, k)
			return
		}
	}
	for k := range sh.items {
		delete(sh.items, k)
		return
	}
}

// TTLWithJitter returns the configured TTL with jitter applied.
func (c *Local[T]) TTLWithJitter() time.Duration {
	return c.jitter(c.opts.TTL)
}

func (c *Local[T]) jitter(base time.Duration) time.Duration {
	if base <= 0 || c.opts.Jitter <= 0 {
		return base
	}
	// Random value in [-Jitter, +Jitter). Jitter spreads cache expiry; it is
	// not a security value, so the fast generator is the right one.
	delta := time.Duration(rand.Int63n(int64(c.opts.Jitter)*2)) - c.opts.Jitter //nolint:gosec // G404: jitter is not secret
	out := base + delta
	if out <= 0 {
		out = time.Millisecond
	}
	return out
}
