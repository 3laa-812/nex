//go:build integration

package retention

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/partitions"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

// captureLog returns a buffer and a logger that writes to it.
func captureLog() (*bytes.Buffer, *slog.Logger) {
	var buf bytes.Buffer
	return &buf, slog.New(slog.NewTextHandler(&buf, nil))
}

func count(t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, pool.QueryRow(context.Background(), query, args...).Scan(&n))
	return n
}

func TestIdempotencyCleaner(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	now := time.Now().UTC()
	old := now.Add(-72 * time.Hour)

	for range 3 {
		_, err := pool.Exec(ctx, `
			INSERT INTO platform.idempotency_keys (user_id, key, route, request_hash, state, response_status, created_at)
			VALUES ($1, $2, 'POST /v1/x', '\x00', 'completed', 201, $3)`,
			uuid.New(), uuid.NewString(), old)
		require.NoError(t, err)
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO platform.idempotency_keys (user_id, key, route, request_hash, state, response_status)
		VALUES ($1, $2, 'POST /v1/x', '\x00', 'completed', 201)`,
		uuid.New(), uuid.NewString())
	require.NoError(t, err)

	n, err := NewIdempotencyCleaner(pool, nil).CleanBefore(ctx, now.Add(-IdempotencyRetention))
	require.NoError(t, err)
	require.Equal(t, int64(3), n)
	require.Equal(t, 1, count(t, pool, `SELECT count(*) FROM platform.idempotency_keys`))
}

func TestProcessedCleaner(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	now := time.Now().UTC()
	old := now.Add(-20 * 24 * time.Hour)

	for range 2 {
		_, err := pool.Exec(ctx, `
			INSERT INTO platform.processed_events (consumer, event_id, processed_at)
			VALUES ('test.consumer', $1, $2)`, uuid.New(), old)
		require.NoError(t, err)
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO platform.processed_events (consumer, event_id)
		VALUES ('test.consumer', $1)`, uuid.New())
	require.NoError(t, err)

	n, err := NewProcessedCleaner(pool, nil).CleanBefore(ctx, now.Add(-ProcessedRetention))
	require.NoError(t, err)
	require.Equal(t, int64(2), n)
	require.Equal(t, 1, count(t, pool, `SELECT count(*) FROM platform.processed_events`))
}

func TestOutboxCleanerDeletesPublishedRows(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	now := time.Now().UTC()
	old := now.Add(-10 * 24 * time.Hour)

	insert := func(createdAt time.Time, published bool) {
		t.Helper()
		var publishedAt *time.Time
		if published {
			publishedAt = &now
		}
		_, err := pool.Exec(ctx, `
			INSERT INTO platform.outbox (event_id, aggregate, aggregate_id, type, payload, created_at, published_at)
			VALUES (gen_random_uuid(), 'user', gen_random_uuid(), 'user.registered', '{}', $1, $2)`,
			createdAt, publishedAt)
		require.NoError(t, err)
	}
	insert(old, true)  // deleted
	insert(old, false) // kept: an unpublished event is never dropped
	insert(now, true)  // kept: inside the window

	n, dropped, err := NewOutboxCleaner(pool, nil).CleanBefore(ctx, now.Add(-OutboxRetention))
	require.NoError(t, err)
	require.Equal(t, int64(1), n)
	require.Empty(t, dropped, "no month partition ends before the cutoff here")
	require.Equal(t, 2, count(t, pool, `SELECT count(*) FROM platform.outbox`))
}

func TestIdempotencyCleanerWorkUsesWindow(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	now := time.Now().UTC()

	insert := func(createdAt time.Time) {
		t.Helper()
		_, err := pool.Exec(ctx, `
			INSERT INTO platform.idempotency_keys (user_id, key, route, request_hash, state, response_status, created_at)
			VALUES ($1, $2, 'POST /v1/x', '\x00', 'completed', 201, $3)`,
			uuid.New(), uuid.NewString(), createdAt)
		require.NoError(t, err)
	}
	insert(now.Add(-3 * IdempotencyRetention)) // past the 48 h cutoff: deleted
	insert(now.Add(-time.Hour))                // inside the window: kept

	buf, log := captureLog()
	require.NoError(t, NewIdempotencyCleaner(pool, log).Work(ctx, &river.Job[IdempotencyArgs]{}))

	require.Equal(t, 1, count(t, pool, `SELECT count(*) FROM platform.idempotency_keys`))
	out := buf.String()
	require.Contains(t, out, "retention: idempotency keys deleted")
	require.Contains(t, out, "rows=1")
}

func TestProcessedCleanerWorkUsesWindow(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	now := time.Now().UTC()

	insert := func(processedAt time.Time) {
		t.Helper()
		_, err := pool.Exec(ctx, `
			INSERT INTO platform.processed_events (consumer, event_id, processed_at)
			VALUES ('test.consumer', $1, $2)`, uuid.New(), processedAt)
		require.NoError(t, err)
	}
	insert(now.Add(-2 * ProcessedRetention)) // past the 14 day cutoff: deleted
	insert(now.Add(-time.Hour))              // inside the window: kept

	buf, log := captureLog()
	require.NoError(t, NewProcessedCleaner(pool, log).Work(ctx, &river.Job[ProcessedArgs]{}))

	require.Equal(t, 1, count(t, pool, `SELECT count(*) FROM platform.processed_events`))
	out := buf.String()
	require.Contains(t, out, "retention: processed events deleted")
	require.Contains(t, out, "rows=1")
}

func TestOutboxCleanerWorkUsesWindow(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	now := time.Now().UTC()

	insert := func(createdAt time.Time, published bool) {
		t.Helper()
		var publishedAt *time.Time
		if published {
			publishedAt = &now
		}
		_, err := pool.Exec(ctx, `
			INSERT INTO platform.outbox (event_id, aggregate, aggregate_id, type, payload, created_at, published_at)
			VALUES (gen_random_uuid(), 'user', gen_random_uuid(), 'user.registered', '{}', $1, $2)`,
			createdAt, publishedAt)
		require.NoError(t, err)
	}
	insert(now.Add(-2*OutboxRetention), true)  // published and old: deleted
	insert(now.Add(-time.Hour), true)          // published, inside the window: kept
	insert(now.Add(-2*OutboxRetention), false) // unpublished: kept

	buf, log := captureLog()
	require.NoError(t, NewOutboxCleaner(pool, log).Work(ctx, &river.Job[OutboxArgs]{}))

	require.Equal(t, 2, count(t, pool, `SELECT count(*) FROM platform.outbox`))
	out := buf.String()
	require.Contains(t, out, "retention: outbox cleaned")
	require.Contains(t, out, "rows=1")
	require.Contains(t, out, "partitions=[]", "no month partition was old enough here")
}

func TestOutboxCleanerDropsOldPartitions(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()

	m := partitions.NewManager(pool)
	_, err := m.EnsureAt(ctx, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)

	insert := func(createdAt time.Time, published bool) {
		t.Helper()
		var publishedAt *time.Time
		if published {
			at := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
			publishedAt = &at
		}
		_, err := pool.Exec(ctx, `
			INSERT INTO platform.outbox (event_id, aggregate, aggregate_id, type, payload, created_at, published_at)
			VALUES (gen_random_uuid(), 'user', gen_random_uuid(), 'user.registered', '{}', $1, $2)`,
			createdAt, publishedAt)
		require.NoError(t, err)
	}
	// January is entirely published and old: the whole partition goes.
	insert(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), true)
	// February still holds an unpublished event: keep the partition.
	insert(time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC), false)

	cutoff := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	_, dropped, err := NewOutboxCleaner(pool, nil).CleanBefore(ctx, cutoff)
	require.NoError(t, err)
	require.Contains(t, dropped, "outbox_2026_01")
	require.NotContains(t, dropped, "outbox_2026_02", "an unpublished event keeps its partition")

	var found *string
	require.NoError(t, pool.QueryRow(ctx, `SELECT to_regclass('platform.outbox_2026_01')::text`).Scan(&found))
	require.Nil(t, found)
	require.NoError(t, pool.QueryRow(ctx, `SELECT to_regclass('platform.outbox_2026_02')::text`).Scan(&found))
	require.NotNil(t, found)
}
