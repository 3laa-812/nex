// Package ratelimit limits requests with a Redis token bucket and an
// in-process fallback (backend design §16).
//
// One Lua script does the whole decision, so concurrent requests on any
// number of API nodes cannot admit more than the bucket capacity.
package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Policy is one route class: how many requests per window, and what to do
// when Redis is unavailable.
type Policy struct {
	// Name is part of the bucket key, so classes never share a bucket.
	Name string
	// Limit is the bucket capacity and the number of refilled tokens per Window.
	Limit int
	// Window is the refill period.
	Window time.Duration
	// FailClosed denies the request when no limiter is reachable. Use it for
	// auth, OTP and payment routes.
	FailClosed bool
}

// Decision is the outcome of one check.
type Decision struct {
	Allowed    bool
	Limit      int
	Remaining  int
	RetryAfter time.Duration
}

// Limiter decides whether one request may proceed.
type Limiter interface {
	Allow(ctx context.Context, subject string, p Policy) (Decision, error)
}

// Lua token bucket. ARGV: capacity, refill_per_second, now_unix_seconds, cost, ttl_seconds.
// Returns {allowed (0|1), floor(remaining_tokens), retry_after_seconds}.
var tokenBucket = redis.NewScript(`
local key      = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill   = tonumber(ARGV[2])
local now      = tonumber(ARGV[3])
local cost     = tonumber(ARGV[4])
local ttl      = tonumber(ARGV[5])

local bucket = redis.call('HMGET', key, 'tokens', 'ts')
local tokens = tonumber(bucket[1])
local ts     = tonumber(bucket[2])
if tokens == nil or ts == nil then
  tokens = capacity
  ts = now
end

local delta = now - ts
if delta < 0 then delta = 0 end
tokens = math.min(capacity, tokens + delta * refill)

local allowed = 0
-- Epsilon absorbs float rounding: exactly one refilled token must pass.
if tokens >= cost - 1e-9 then
  tokens = math.max(0, tokens - cost)
  allowed = 1
end

redis.call('HSET', key, 'tokens', tokens, 'ts', now)
redis.call('EXPIRE', key, ttl)

local missing = cost - tokens
local retry = 0
if allowed == 0 and missing > 0 and refill > 0 then
  retry = math.ceil(missing / refill)
end
return {allowed, math.floor(tokens), retry}
`)

// Redis is the distributed limiter. It needs a reachable Redis.
type Redis struct {
	client redis.UniversalClient
	now    func() time.Time
}

// NewRedis returns a Redis limiter. now defaults to the wall clock; tests pass
// a controllable clock so refill is deterministic.
func NewRedis(client redis.UniversalClient, now func() time.Time) *Redis {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &Redis{client: client, now: now}
}

// Allow implements Limiter.
func (r *Redis) Allow(ctx context.Context, subject string, p Policy) (Decision, error) {
	if p.Limit <= 0 || p.Window <= 0 {
		return Decision{Allowed: true, Limit: p.Limit}, nil
	}
	now := r.now()
	refillPerSecond := float64(p.Limit) / p.Window.Seconds()
	ttl := int(math.Ceil(p.Window.Seconds())) + 60
	key := bucketKey(p.Name, subject)

	// -1 keeps full float precision: rounding here would under-refill a bucket.
	values, err := tokenBucket.Run(ctx, r.client, []string{key},
		p.Limit,
		strconv.FormatFloat(refillPerSecond, 'f', -1, 64),
		strconv.FormatFloat(float64(now.UnixNano())/1e9, 'f', -1, 64),
		1,
		ttl,
	).Slice()
	if err != nil {
		return Decision{}, fmt.Errorf("ratelimit: redis: %w", err)
	}
	if len(values) < 3 {
		return Decision{}, errors.New("ratelimit: redis returned an unexpected result")
	}
	allowed := asInt(values[0]) == 1
	remaining := int(asInt(values[1]))
	retry := time.Duration(asInt(values[2])) * time.Second
	return Decision{Allowed: allowed, Limit: p.Limit, Remaining: remaining, RetryAfter: retry}, nil
}

func bucketKey(policy, subject string) string {
	return "rl:" + policy + ":" + subject
}

func asInt(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case string:
		parsed, _ := strconv.ParseInt(n, 10, 64)
		return parsed
	case []byte:
		parsed, _ := strconv.ParseInt(string(n), 10, 64)
		return parsed
	default:
		return 0
	}
}

// Memory is the in-process fallback. It is per instance, so it is less strict
// than Redis; use it only when Redis is down.
type Memory struct {
	mu      sync.Mutex
	buckets map[string]*memoryBucket
	now     func() time.Time
}

type memoryBucket struct {
	tokens float64
	ts     time.Time
}

// NewMemory returns an in-process limiter bounded to maxBuckets keys. When the
// map is full, the oldest entries are dropped so memory cannot grow without a
// limit.
func NewMemory(maxBuckets int, now func() time.Time) *Memory {
	if maxBuckets <= 0 {
		maxBuckets = 10_000
	}
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &Memory{buckets: make(map[string]*memoryBucket, maxBuckets), now: now}
}

const defaultMaxBuckets = 10_000

// Allow implements Limiter.
func (m *Memory) Allow(_ context.Context, subject string, p Policy) (Decision, error) {
	if p.Limit <= 0 || p.Window <= 0 {
		return Decision{Allowed: true, Limit: p.Limit}, nil
	}
	now := m.now()
	refillPerSecond := float64(p.Limit) / p.Window.Seconds()
	key := bucketKey(p.Name, subject)

	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.buckets[key]
	if !ok {
		if len(m.buckets) >= defaultMaxBuckets {
			m.dropOldestLocked(now)
		}
		b = &memoryBucket{tokens: float64(p.Limit), ts: now}
		m.buckets[key] = b
	}
	if delta := now.Sub(b.ts).Seconds(); delta > 0 {
		b.tokens = math.Min(float64(p.Limit), b.tokens+delta*refillPerSecond)
		b.ts = now
	}
	allowed := b.tokens >= 1-1e-9
	if allowed {
		b.tokens = math.Max(0, b.tokens-1)
	}
	retry := time.Duration(0)
	if !allowed && refillPerSecond > 0 {
		retry = time.Duration(math.Ceil((1-b.tokens)/refillPerSecond)) * time.Second
	}
	return Decision{Allowed: allowed, Limit: p.Limit, Remaining: int(b.tokens), RetryAfter: retry}, nil
}

// dropOldestLocked removes the bucket with the oldest timestamp. Called only
// with the lock held and only when the map is full.
func (m *Memory) dropOldestLocked(now time.Time) {
	var oldestKey string
	var oldest time.Time
	for k, b := range m.buckets {
		idle := now.Sub(b.ts)
		if idle < 24*time.Hour {
			continue
		}
		if oldestKey == "" || b.ts.Before(oldest) {
			oldestKey, oldest = k, b.ts
		}
	}
	if oldestKey == "" {
		// Nothing is idle enough: drop an arbitrary entry to stay bounded.
		for k := range m.buckets {
			oldestKey = k
			break
		}
	}
	delete(m.buckets, oldestKey)
}

// Guarded prefers the Redis limiter and falls back to an in-process one when
// Redis fails. A FailClosed policy is denied instead of falling back.
type Guarded struct {
	Primary  Limiter
	Fallback Limiter
	OnError  func(error)
}

// Allow implements Limiter.
func (g *Guarded) Allow(ctx context.Context, subject string, p Policy) (Decision, error) {
	if g.Primary == nil {
		return g.fallback(ctx, subject, p, nil)
	}
	decision, err := g.Primary.Allow(ctx, subject, p)
	if err == nil {
		return decision, nil
	}
	if g.OnError != nil {
		g.OnError(err)
	}
	if p.FailClosed {
		return Decision{Allowed: false, Limit: p.Limit, RetryAfter: time.Second}, nil
	}
	return g.fallback(ctx, subject, p, err)
}

func (g *Guarded) fallback(ctx context.Context, subject string, p Policy, cause error) (Decision, error) {
	if g.Fallback == nil {
		if cause != nil {
			return Decision{}, cause
		}
		return Decision{Allowed: true, Limit: p.Limit}, nil
	}
	return g.Fallback.Allow(ctx, subject, p)
}
