package cache_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/cache"
)

func TestLocalGetSetAndExpiry(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := cache.NewLocal[string](cache.LocalOptions{TTL: time.Minute, Now: func() time.Time { return now }})

	c.Set("k", "v")
	got, ok := c.Get("k")
	require.True(t, ok)
	require.Equal(t, "v", got)

	now = now.Add(2 * time.Minute)
	_, ok = c.Get("k")
	require.False(t, ok, "expired entry must be evicted")
}

func TestLocalCustomTTL(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := cache.NewLocal[int](cache.LocalOptions{TTL: time.Hour, Now: func() time.Time { return now }})
	c.Set("k", 42, 10*time.Second)
	now = now.Add(20 * time.Second)
	_, ok := c.Get("k")
	require.False(t, ok)
}

func TestLocalDelete(t *testing.T) {
	c := cache.NewLocal[string](cache.LocalOptions{})
	c.Set("k", "v")
	c.Delete("k")
	_, ok := c.Get("k")
	require.False(t, ok)
}

func TestLocalBoundedEvicts(t *testing.T) {
	c := cache.NewLocal[int](cache.LocalOptions{MaxEntries: 2})
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)
	require.LessOrEqual(t, c.Len(), 2)
	_, ok := c.Get("c")
	require.True(t, ok)
}

func TestLocalJitterRange(t *testing.T) {
	c := cache.NewLocal[int](cache.LocalOptions{TTL: time.Minute, Jitter: 5 * time.Second})
	for range 100 {
		got := c.TTLWithJitter()
		require.GreaterOrEqual(t, got, time.Minute-5*time.Second)
		require.Less(t, got, time.Minute+5*time.Second)
	}
}

func TestLocalConcurrent(t *testing.T) {
	c := cache.NewLocal[int](cache.LocalOptions{TTL: time.Minute})
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			c.Set("k", n)
			c.Get("k")
		}(i)
	}
	wg.Wait()
}

func TestCacheDedupesLoads(t *testing.T) {
	c := cache.NewCache[string](cache.CacheOptions{LocalOptions: cache.LocalOptions{TTL: time.Minute}})
	var calls int
	var mu sync.Mutex
	load := func(ctx context.Context) (string, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		return "loaded", nil
	}

	var wg sync.WaitGroup
	results := make([]string, 5)
	for i := range 5 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			v, err := c.Get(context.Background(), "k", load)
			require.NoError(t, err)
			results[i] = v
		}(i)
	}
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 1, calls, "singleflight must dedupe concurrent loads")
	for _, r := range results {
		require.Equal(t, "loaded", r)
	}
}

func TestCacheCachesResult(t *testing.T) {
	c := cache.NewCache[int](cache.CacheOptions{LocalOptions: cache.LocalOptions{TTL: time.Minute}})
	calls := 0
	load := func(ctx context.Context) (int, error) { calls++; return 7, nil }

	v, err := c.Get(context.Background(), "k", load)
	require.NoError(t, err)
	require.Equal(t, 7, v)

	v, err = c.Get(context.Background(), "k", load)
	require.NoError(t, err)
	require.Equal(t, 7, v)
	require.Equal(t, 1, calls, "second Get must hit the cache")
}

func TestCacheDoesNotCacheError(t *testing.T) {
	c := cache.NewCache[int](cache.CacheOptions{LocalOptions: cache.LocalOptions{TTL: time.Minute}})
	calls := 0
	load := func(ctx context.Context) (int, error) { calls++; return 0, errors.New("boom") }

	_, err := c.Get(context.Background(), "k", load)
	require.Error(t, err)
	_, err = c.Get(context.Background(), "k", load)
	require.Error(t, err)
	require.Equal(t, 2, calls, "errors must not be cached")
}

func TestSingleFlightDo(t *testing.T) {
	sf := cache.NewSingleFlight[int](time.Second)
	var calls int
	var mu sync.Mutex
	load := func(ctx context.Context) (int, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		return 99, nil
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := sf.Do(context.Background(), "k", load)
			require.NoError(t, err)
			require.Equal(t, 99, v)
		}()
	}
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 1, calls)
}

// --- Redis cache-aside ---

type fakeStore struct {
	mu    sync.Mutex
	items map[string]string
	gets  int
	sets  int
}

func newFakeStore() *fakeStore { return &fakeStore{items: make(map[string]string)} }

func (f *fakeStore) Get(ctx context.Context, key string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.gets++
	v, ok := f.items[key]
	if !ok {
		return "", errors.New("redis: nil")
	}
	return v, nil
}

func (f *fakeStore) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sets++
	f.items[key] = value
	return nil
}

func (f *fakeStore) Del(ctx context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.items, key)
	return nil
}

func TestRedisCacheHit(t *testing.T) {
	store := newFakeStore()
	c := cache.NewRedis[int](store, cache.RedisOptions{TTL: time.Minute})
	raw, _ := json.Marshal(5)
	store.items["cache:k"] = string(raw)

	calls := 0
	v, err := c.Get(context.Background(), "k", func(ctx context.Context) (int, error) { calls++; return 0, nil })
	require.NoError(t, err)
	require.Equal(t, 5, v)
	require.Equal(t, 0, calls, "cache hit must not call load")
}

func TestRedisCacheMissLoadsAndStores(t *testing.T) {
	store := newFakeStore()
	c := cache.NewRedis[int](store, cache.RedisOptions{TTL: time.Minute})
	calls := 0
	v, err := c.Get(context.Background(), "k", func(ctx context.Context) (int, error) { calls++; return 42, nil })
	require.NoError(t, err)
	require.Equal(t, 42, v)
	require.Equal(t, 1, calls)
	require.Equal(t, 1, store.sets, "miss must store the loaded value")

	v2, err := c.Get(context.Background(), "k", func(ctx context.Context) (int, error) { calls++; return 0, nil })
	require.NoError(t, err)
	require.Equal(t, 42, v2)
	require.Equal(t, 1, calls, "second Get must not reload")
}

func TestRedisCacheErrorNotStored(t *testing.T) {
	store := newFakeStore()
	c := cache.NewRedis[int](store, cache.RedisOptions{TTL: time.Minute})
	_, err := c.Get(context.Background(), "k", func(ctx context.Context) (int, error) { return 0, errors.New("boom") })
	require.Error(t, err)
	require.Equal(t, 0, store.sets)
}

func TestRedisSetDelete(t *testing.T) {
	store := newFakeStore()
	c := cache.NewRedis[string](store, cache.RedisOptions{TTL: time.Minute})
	require.NoError(t, c.Set(context.Background(), "k", "v"))
	got, err := store.Get(context.Background(), "cache:k")
	require.NoError(t, err)
	require.NotEmpty(t, got)
	require.NoError(t, c.Delete(context.Background(), "k"))
	_, err = store.Get(context.Background(), "cache:k")
	require.Error(t, err)
}
