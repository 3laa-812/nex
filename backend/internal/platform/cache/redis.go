package cache

import (
	"context"
	"encoding/json"
	"math/rand"
	"time"

	"github.com/redis/go-redis/v9"
)

// KeyValueStore is the small surface the Redis cache needs. *redis.Client is
// adapted by RedisClientAdapter.
type KeyValueStore interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Del(ctx context.Context, key string) error
}

// RedisClientAdapter adapts *redis.Client to KeyValueStore.
type RedisClientAdapter struct{ C *redis.Client }

// Get reads one key.
func (a RedisClientAdapter) Get(ctx context.Context, key string) (string, error) {
	return a.C.Get(ctx, key).Result()
}

// Set writes one key with a TTL.
func (a RedisClientAdapter) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	return a.C.Set(ctx, key, value, ttl).Err()
}

// Del removes one key.
func (a RedisClientAdapter) Del(ctx context.Context, key string) error {
	return a.C.Del(ctx, key).Err()
}

// RedisOptions configure a Redis cache.
type RedisOptions struct {
	TTL    time.Duration
	Jitter time.Duration
	Prefix string
}

// Redis is a cache-aside wrapper over a KeyValueStore.
type Redis[T any] struct {
	store KeyValueStore
	opts  RedisOptions
}

// NewRedis builds a wrapper around store.
func NewRedis[T any](store KeyValueStore, opts RedisOptions) *Redis[T] {
	if opts.Prefix == "" {
		opts.Prefix = "cache"
	}
	return &Redis[T]{store: store, opts: opts}
}

// NewRedisFromClient builds a wrapper around a *redis.Client.
func NewRedisFromClient[T any](client *redis.Client, opts RedisOptions) *Redis[T] {
	return NewRedis[T](RedisClientAdapter{C: client}, opts)
}

func (r *Redis[T]) key(k string) string { return r.opts.Prefix + ":" + k }

func (r *Redis[T]) jitter(base time.Duration) time.Duration {
	if base <= 0 || r.opts.Jitter <= 0 {
		return base
	}
	// Reuse a simple deterministic-ish jitter via time; good enough for cache TTLs.
	delta := time.Duration(rand.Int63n(int64(r.opts.Jitter)*2)) - r.opts.Jitter //nolint:gosec // G404: jitter is not secret
	out := base + delta
	if out <= 0 {
		out = time.Millisecond
	}
	return out
}

// Get returns the cached value or loads and stores it on a miss.
func (r *Redis[T]) Get(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error) {
	if raw, err := r.store.Get(ctx, r.key(key)); err == nil {
		var v T
		if json.Unmarshal([]byte(raw), &v) == nil {
			return v, nil
		}
	}
	v, err := load(ctx)
	if err != nil {
		var zero T
		return zero, err
	}
	if raw, err := json.Marshal(v); err == nil {
		_ = r.store.Set(ctx, r.key(key), string(raw), r.jitter(r.opts.TTL))
	}
	return v, nil
}

// Set stores value under key.
func (r *Redis[T]) Set(ctx context.Context, key string, value T) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return r.store.Set(ctx, r.key(key), string(raw), r.jitter(r.opts.TTL))
}

// Delete removes key.
func (r *Redis[T]) Delete(ctx context.Context, key string) error {
	return r.store.Del(ctx, r.key(key))
}
