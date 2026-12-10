//go:build integration

package idempotency_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/idempotency"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func TestIdempotencyStore(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	store := idempotency.NewStore(pool, time.Minute)
	user := uuid.Must(uuid.NewV7())
	hash := []byte("hash-1")

	t.Run("first attempt proceeds", func(t *testing.T) {
		d, err := store.Reserve(ctx, user, "k1", "/v1/x", hash)
		require.NoError(t, err)
		require.Equal(t, idempotency.KindProceed, d.Kind)
	})

	t.Run("a completed key replays the stored response", func(t *testing.T) {
		require.NoError(t, store.Complete(ctx, user, "k1", 201, []byte(`{"id":"a"}`)))
		d, err := store.Reserve(ctx, user, "k1", "/v1/x", hash)
		require.NoError(t, err)
		require.Equal(t, idempotency.KindReplay, d.Kind)
		require.Equal(t, 201, d.Status)
		require.JSONEq(t, `{"id":"a"}`, string(d.Body))
	})

	t.Run("the same key with a different body is rejected", func(t *testing.T) {
		d, err := store.Reserve(ctx, user, "k1", "/v1/x", []byte("hash-2"))
		require.NoError(t, err)
		require.Equal(t, idempotency.KindReuse, d.Kind)
	})

	t.Run("a running attempt answers in progress", func(t *testing.T) {
		d, err := store.Reserve(ctx, user, "k2", "/v1/x", hash)
		require.NoError(t, err)
		require.Equal(t, idempotency.KindProceed, d.Kind)

		d, err = store.Reserve(ctx, user, "k2", "/v1/x", hash)
		require.NoError(t, err)
		require.Equal(t, idempotency.KindInProgress, d.Kind)
		require.GreaterOrEqual(t, d.RetryAfter, time.Second)
	})

	t.Run("an expired lock is taken over", func(t *testing.T) {
		_, err := pool.Exec(ctx, `UPDATE platform.idempotency_keys SET locked_until = now() - interval '5 minutes'
			WHERE user_id = $1 AND key = 'k2'`, user)
		require.NoError(t, err)

		d, err := store.Reserve(ctx, user, "k2", "/v1/x", hash)
		require.NoError(t, err)
		require.Equal(t, idempotency.KindProceed, d.Kind)
	})

	t.Run("release frees the key", func(t *testing.T) {
		_, err := store.Reserve(ctx, user, "k3", "/v1/x", hash)
		require.NoError(t, err)
		require.NoError(t, store.Release(ctx, user, "k3"))

		d, err := store.Reserve(ctx, user, "k3", "/v1/x", hash)
		require.NoError(t, err)
		require.Equal(t, idempotency.KindProceed, d.Kind)
	})
}

func TestIdempotencyMiddleware(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := idempotency.NewStore(pool, time.Minute)
	user := uuid.Must(uuid.NewV7())

	var calls atomic.Int64
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	router := func() http.Handler {
		r := chi.NewRouter()
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				next.ServeHTTP(w, req.WithContext(auth.WithPrincipal(req.Context(),
					auth.Principal{UserID: user, Roles: []string{"student"}})))
			})
		})
		r.With(idempotency.Middleware(store, nil)).Post("/v1/x", handler.ServeHTTP)
		return r
	}

	newRequest := func(key, body string) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/v1/x", strings.NewReader(body))
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		return req
	}

	t.Run("missing key is rejected", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router().ServeHTTP(rec, newRequest("", `{}`))
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Contains(t, rec.Body.String(), "idempotency_key_required")
	})

	t.Run("malformed key is rejected", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router().ServeHTTP(rec, newRequest("not-a-uuid", `{}`))
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Contains(t, rec.Body.String(), "idempotency_key_invalid")
	})

	t.Run("second identical request is replayed without running the handler", func(t *testing.T) {
		key := uuid.Must(uuid.NewV7()).String()
		before := calls.Load()

		rec := httptest.NewRecorder()
		router().ServeHTTP(rec, newRequest(key, `{"a":1}`))
		require.Equal(t, http.StatusCreated, rec.Code)
		require.Empty(t, rec.Header().Get("Idempotent-Replayed"))

		rec = httptest.NewRecorder()
		router().ServeHTTP(rec, newRequest(key, `{"a":1}`))
		require.Equal(t, http.StatusCreated, rec.Code)
		require.Equal(t, "true", rec.Header().Get("Idempotent-Replayed"))
		require.JSONEq(t, `{"ok":true}`, rec.Body.String())
		require.Equal(t, before+1, calls.Load(), "handler ran once")
	})

	t.Run("same key with a different body is rejected", func(t *testing.T) {
		key := uuid.Must(uuid.NewV7()).String()
		rec := httptest.NewRecorder()
		router().ServeHTTP(rec, newRequest(key, `{"a":1}`))
		require.Equal(t, http.StatusCreated, rec.Code)

		rec = httptest.NewRecorder()
		router().ServeHTTP(rec, newRequest(key, `{"a":2}`))
		require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
		require.Contains(t, rec.Body.String(), "idempotency_key_reuse")
	})

	t.Run("concurrent requests with one key create one effect", func(t *testing.T) {
		key := uuid.Must(uuid.NewV7()).String()
		const n = 20
		before := calls.Load()

		var (
			wg      sync.WaitGroup
			mu      sync.Mutex
			replays int
			conflic int
			created int
			other   []int
		)
		for range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				rec := httptest.NewRecorder()
				router().ServeHTTP(rec, newRequest(key, `{"slow":true}`))
				mu.Lock()
				defer mu.Unlock()
				switch rec.Code {
				case http.StatusCreated:
					if rec.Header().Get("Idempotent-Replayed") == "true" {
						replays++
					} else {
						created++
					}
				case http.StatusConflict:
					conflic++
				default:
					other = append(other, rec.Code)
				}
			}()
		}
		wg.Wait()

		require.Equal(t, before+1, calls.Load(), "exactly one handler run")
		require.Equal(t, 1, created)
		require.Empty(t, other, "unexpected statuses: %v", other)
		require.Equal(t, n-1, replays+conflic)
	})
}
