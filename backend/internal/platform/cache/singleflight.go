package cache

import (
	"context"
	"time"

	"golang.org/x/sync/singleflight"
)

// SingleFlight deduplicates concurrent loads for the same key.
type SingleFlight[T any] struct {
	group   singleflight.Group
	timeout time.Duration
}

// NewSingleFlight builds a wrapper with the given load timeout.
func NewSingleFlight[T any](timeout time.Duration) *SingleFlight[T] {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	return &SingleFlight[T]{timeout: timeout}
}

// Do runs load for key once even if several callers ask at the same time.
// The shared load uses a detached context with the configured timeout, so one
// caller's cancellation cannot cancel the others' load.
func (s *SingleFlight[T]) Do(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error) {
	res, err, _ := s.group.Do(key, func() (any, error) {
		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.timeout)
		defer cancel()
		return load(lctx)
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return res.(T), nil
}

// Cache combines a Local cache with singleflight loading, as in 12 §3.4.
type Cache[T any] struct {
	local       *Local[T]
	sf          *SingleFlight[T]
	loadTimeout time.Duration
}

// CacheOptions configure a Cache.
type CacheOptions struct {
	LocalOptions
	LoadTimeout time.Duration
}

// NewCache builds a Cache.
func NewCache[T any](opts CacheOptions) *Cache[T] {
	if opts.LoadTimeout <= 0 {
		opts.LoadTimeout = 3 * time.Second
	}
	return &Cache[T]{
		local:       NewLocal[T](opts.LocalOptions),
		sf:          NewSingleFlight[T](opts.LoadTimeout),
		loadTimeout: opts.LoadTimeout,
	}
}

// Get returns the cached value or loads it once on a miss.
func (c *Cache[T]) Get(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error) {
	if v, ok := c.local.Get(key); ok {
		return v, nil
	}
	res, err := c.sf.Do(ctx, key, func(lctx context.Context) (T, error) {
		v, err := load(lctx)
		if err == nil {
			c.local.Set(key, v)
		}
		return v, err
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return res, nil
}

// Local returns the underlying in-process cache.
func (c *Cache[T]) Local() *Local[T] { return c.local }
