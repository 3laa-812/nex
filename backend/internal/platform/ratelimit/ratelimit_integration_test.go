//go:build integration

package ratelimit_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/ratelimit"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

// TestRedisLimiter proves the bucket against a real Redis: capacity, refill
// and isolation between subjects.
func TestRedisLimiter(t *testing.T) {
	client := testkit.NewRedis(t)
	c := newFakeClock()
	lim := ratelimit.NewRedis(client, c.Now)
	ctx := context.Background()
	policy := ratelimit.Policy{Name: "it", Limit: 5, Window: time.Minute}

	t.Run("capacity then block then refill", func(t *testing.T) {
		for i := range 5 {
			d, err := lim.Allow(ctx, "ip:203.0.113.1", policy)
			require.NoError(t, err)
			require.True(t, d.Allowed, "request %d", i+1)
			require.Equal(t, 5-i-1, d.Remaining)
		}
		d, err := lim.Allow(ctx, "ip:203.0.113.1", policy)
		require.NoError(t, err)
		require.False(t, d.Allowed)
		require.Greater(t, d.RetryAfter, time.Duration(0))

		// 5 tokens per 60 s is one token every 12 s.
		c.Add(12 * time.Second)
		d, err = lim.Allow(ctx, "ip:203.0.113.1", policy)
		require.NoError(t, err)
		require.True(t, d.Allowed)
		d, err = lim.Allow(ctx, "ip:203.0.113.1", policy)
		require.NoError(t, err)
		require.False(t, d.Allowed)
	})

	t.Run("subjects have separate buckets", func(t *testing.T) {
		d, err := lim.Allow(ctx, "ip:203.0.113.2", policy)
		require.NoError(t, err)
		require.True(t, d.Allowed)
		require.Equal(t, 4, d.Remaining)
	})

	t.Run("policies have separate buckets", func(t *testing.T) {
		other := ratelimit.Policy{Name: "it-other", Limit: 2, Window: time.Minute}
		d, err := lim.Allow(ctx, "ip:203.0.113.1", other)
		require.NoError(t, err)
		require.True(t, d.Allowed)
	})

	t.Run("100 parallel requests on a limit of 10 admit exactly 10", func(t *testing.T) {
		const (
			requests = 100
			limit    = 10
		)
		tight := ratelimit.Policy{Name: "race", Limit: limit, Window: time.Minute}
		var allowed atomic.Int64
		var wg sync.WaitGroup
		for range requests {
			wg.Add(1)
			go func() {
				defer wg.Done()
				d, err := lim.Allow(ctx, "ip:198.51.100.9", tight)
				if err != nil {
					t.Errorf("allow: %v", err)
					return
				}
				if d.Allowed {
					allowed.Add(1)
				}
			}()
		}
		wg.Wait()
		require.Equal(t, int64(limit), allowed.Load())
	})
}
