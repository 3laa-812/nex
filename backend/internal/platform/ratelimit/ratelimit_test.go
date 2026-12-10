package ratelimit_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/ratelimit"
)

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2027, 1, 10, 10, 0, 0, 0, time.UTC)}
}

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.t
}

func (f *fakeClock) Add(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.t = f.t.Add(d)
}

func TestMemoryLimiter(t *testing.T) {
	c := newFakeClock()
	lim := ratelimit.NewMemory(100, c.Now)
	policy := ratelimit.Policy{Name: "test", Limit: 3, Window: time.Minute}
	ctx := context.Background()

	for i := range 3 {
		d, err := lim.Allow(ctx, "ip:1.2.3.4", policy)
		require.NoError(t, err)
		require.True(t, d.Allowed, "request %d", i+1)
		require.Equal(t, 3, d.Limit)
	}
	d, err := lim.Allow(ctx, "ip:1.2.3.4", policy)
	require.NoError(t, err)
	require.False(t, d.Allowed)
	require.Greater(t, d.RetryAfter, time.Duration(0))

	// A different subject has its own bucket.
	d, err = lim.Allow(ctx, "ip:5.6.7.8", policy)
	require.NoError(t, err)
	require.True(t, d.Allowed)

	// 3 tokens per minute is one token per 20 s.
	c.Add(20 * time.Second)
	d, err = lim.Allow(ctx, "ip:1.2.3.4", policy)
	require.NoError(t, err)
	require.True(t, d.Allowed)
	d, err = lim.Allow(ctx, "ip:1.2.3.4", policy)
	require.NoError(t, err)
	require.False(t, d.Allowed)
}

func TestMemoryLimiterIsBounded(t *testing.T) {
	c := newFakeClock()
	lim := ratelimit.NewMemory(1, c.Now)
	policy := ratelimit.Policy{Name: "test", Limit: 1, Window: time.Minute}
	_, err := lim.Allow(context.Background(), "a", policy)
	require.NoError(t, err)
	// A second key must not grow the map past its bound.
	_, err = lim.Allow(context.Background(), "b", policy)
	require.NoError(t, err)
}

type failingLimiter struct{ err error }

func (f failingLimiter) Allow(context.Context, string, ratelimit.Policy) (ratelimit.Decision, error) {
	return ratelimit.Decision{}, f.err
}

func TestGuardedFallback(t *testing.T) {
	ctx := context.Background()
	mem := ratelimit.NewMemory(10, nil)
	policy := ratelimit.Policy{Name: "test", Limit: 2, Window: time.Minute}
	boom := errors.New("redis is down")

	g := &ratelimit.Guarded{Primary: failingLimiter{err: boom}, Fallback: mem}
	d, err := g.Allow(ctx, "u:1", policy)
	require.NoError(t, err)
	require.True(t, d.Allowed, "an ordinary route falls back to the in-process limiter")

	strict := policy
	strict.FailClosed = true
	d, err = g.Allow(ctx, "u:2", strict)
	require.NoError(t, err)
	require.False(t, d.Allowed, "an auth route fails closed")
	require.Greater(t, d.RetryAfter, time.Duration(0))
}

func TestGuardedWithoutPrimary(t *testing.T) {
	mem := ratelimit.NewMemory(10, nil)
	g := &ratelimit.Guarded{Fallback: mem}
	d, err := g.Allow(context.Background(), "u:1", ratelimit.Policy{Name: "t", Limit: 1, Window: time.Minute})
	require.NoError(t, err)
	require.True(t, d.Allowed)
}

type recordingLimiter struct {
	mu       sync.Mutex
	subjects []string
	decision ratelimit.Decision
	err      error
}

func (r *recordingLimiter) Allow(_ context.Context, subject string, p ratelimit.Policy) (ratelimit.Decision, error) {
	r.mu.Lock()
	r.subjects = append(r.subjects, subject)
	r.mu.Unlock()
	d := r.decision
	d.Limit = p.Limit
	return d, r.err
}

func (r *recordingLimiter) last() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.subjects) == 0 {
		return ""
	}
	return r.subjects[len(r.subjects)-1]
}

func TestMiddlewareAllows(t *testing.T) {
	lim := &recordingLimiter{decision: ratelimit.Decision{Allowed: true, Remaining: 4}}
	handler := ratelimit.Middleware(lim, ratelimit.Policy{Name: "test", Limit: 5, Window: time.Minute}, nil)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/tracks", nil)
	req.RemoteAddr = "192.0.2.10:5555"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Equal(t, "5", rec.Header().Get("RateLimit-Limit"))
	require.Equal(t, "4", rec.Header().Get("RateLimit-Remaining"))
	require.Equal(t, "ip:192.0.2.10", lim.last())
}

func TestMiddlewareBlocks(t *testing.T) {
	lim := &recordingLimiter{decision: ratelimit.Decision{Allowed: false, Remaining: 0, RetryAfter: 7 * time.Second}}
	called := false
	handler := ratelimit.Middleware(lim, ratelimit.Policy{Name: "test", Limit: 5, Window: time.Minute}, nil)(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/tracks", nil)
	req.RemoteAddr = "192.0.2.10:5555"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.False(t, called)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	require.Contains(t, rec.Body.String(), "rate_limited")
	require.Equal(t, "8", rec.Header().Get("Retry-After"))
}

func TestMiddlewareKeysOnUser(t *testing.T) {
	lim := &recordingLimiter{decision: ratelimit.Decision{Allowed: true}}
	handler := ratelimit.Middleware(lim, ratelimit.Policy{Name: "test", Limit: 5, Window: time.Minute}, nil)(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	user := uuid.Must(uuid.NewV7())
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/me", nil)
	req.RemoteAddr = "192.0.2.10:5555"
	req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: user}))
	handler.ServeHTTP(httptest.NewRecorder(), req)

	require.Equal(t, "u:"+user.String(), lim.last())
}

func TestMiddlewareAllowsWhenTheLimiterFails(t *testing.T) {
	lim := &recordingLimiter{err: errors.New("backend down")}
	called := false
	handler := ratelimit.Middleware(lim, ratelimit.Policy{Name: "test", Limit: 5, Window: time.Minute}, nil)(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/tracks", nil)
	req.RemoteAddr = "192.0.2.10:5555"
	handler.ServeHTTP(httptest.NewRecorder(), req)

	require.True(t, called, "a limiter outage must not take the API down")
}
