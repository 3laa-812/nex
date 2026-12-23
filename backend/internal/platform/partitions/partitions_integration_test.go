//go:build integration

package partitions

import (
	"bytes"
	"context"
	"log/slog"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

// captureLog returns a buffer and a logger that writes to it.
func captureLog() (*bytes.Buffer, *slog.Logger) {
	var buf bytes.Buffer
	return &buf, slog.New(slog.NewTextHandler(&buf, nil))
}

// eventRow inserts one outbox row at createdAt, bypassing the appender so the
// test can place it in any partition.
func eventRow(t *testing.T, pool *pgxpool.Pool, createdAt time.Time) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO platform.outbox (event_id, aggregate, aggregate_id, type, payload, created_at)
		VALUES (gen_random_uuid(), 'user', gen_random_uuid(), 'user.registered', '{}', $1)`, createdAt.UTC())
	require.NoError(t, err)
}

func exists(t *testing.T, pool *pgxpool.Pool, qualified string) bool {
	t.Helper()
	var found *string
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT to_regclass($1)::text`, qualified).Scan(&found))
	return found != nil
}

func TestEnsureCreatesAhead(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	m := NewManager(pool)
	now := time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC)

	report, err := m.EnsureAt(ctx, now)
	require.NoError(t, err)
	// Current month plus three ahead for monthly tables, plus thirteen weeks
	// for the weekly rooms.messages table.
	require.Len(t, report.Created, (AheadMonths+1)*2+(AheadWeeks+1))
	for _, month := range []string{"2027_01", "2027_02", "2027_03", "2027_04"} {
		require.True(t, exists(t, pool, "platform.outbox_"+month), month)
		require.True(t, exists(t, pool, "platform.audit_log_"+month), month)
	}
	for i := 0; i <= AheadWeeks; i++ {
		name := "rooms." + WeekOf(now).Add(i).PartitionName(RoomsMessage.Prefix)
		require.True(t, exists(t, pool, name), name)
	}
	require.Equal(t, int64(0), report.DefaultRows["platform.outbox"])
	require.Equal(t, int64(0), report.DefaultRows["platform.audit_log"])

	// A second run creates nothing.
	report, err = m.EnsureAt(ctx, now)
	require.NoError(t, err)
	require.Empty(t, report.Created)
}

func TestEnsureReportsDefaultPartitionRows(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	m := NewManager(pool)

	// A month far beyond the ahead window lands in the DEFAULT partition.
	future := time.Date(2030, 6, 1, 0, 0, 0, 0, time.UTC)
	eventRow(t, pool, future)
	_, err := pool.Exec(ctx, `
		INSERT INTO platform.audit_log (id, action, created_at)
		VALUES (gen_random_uuid(), 'test.action', $1)`, future)
	require.NoError(t, err)

	report, err := m.EnsureAt(ctx, time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.Equal(t, int64(1), report.DefaultRows["platform.outbox"])
	require.Equal(t, int64(1), report.DefaultRows["platform.audit_log"])
}

func TestEnsureWorkerWorkCreatesCurrentMonths(t *testing.T) {
	pool := testkit.NewPostgres(t)
	buf, log := captureLog()

	require.NoError(t, NewEnsureWorker(pool, log).Work(context.Background(), &river.Job[EnsureArgs]{}))

	// The job runs for the real clock: current month plus three ahead.
	start := MonthOf(time.Now())
	partitionsWeek := WeekOf(time.Now())
	created := 0
	for i := 0; i <= AheadMonths; i++ {
		m := start.Add(i)
		require.True(t, exists(t, pool, "platform."+m.PartitionName(Outbox.Prefix)), "outbox month %d", i)
		require.True(t, exists(t, pool, "platform."+m.PartitionName(AuditLog.Prefix)), "audit_log month %d", i)
		created += 2
	}
	for i := 0; i <= AheadWeeks; i++ {
		m := partitionsWeek.Add(i)
		require.True(t, exists(t, pool, "rooms."+m.PartitionName(RoomsMessage.Prefix)), "messages week %d", i)
		created++
	}
	out := buf.String()
	require.Contains(t, out, "partitions: created")
	require.Contains(t, out, "count="+strconv.Itoa(created))
	require.NotContains(t, out, "DEFAULT partition", "an empty default partition is not an alert")
}

func TestEnsureWorkerWorkLogsDefaultPartitionRows(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()

	// A month far beyond the ahead window lands in the DEFAULT partition.
	future := time.Date(2030, 6, 1, 0, 0, 0, 0, time.UTC)
	eventRow(t, pool, future)
	_, err := pool.Exec(ctx, `
		INSERT INTO platform.audit_log (id, action, created_at)
		VALUES (gen_random_uuid(), 'test.action', $1)`, future)
	require.NoError(t, err)

	buf, log := captureLog()
	require.NoError(t, NewEnsureWorker(pool, log).Work(ctx, &river.Job[EnsureArgs]{}))

	out := buf.String()
	require.Contains(t, out, "level=ERROR", "default rows are the alert path")
	require.Contains(t, out, "rows in the DEFAULT partition")
	require.Contains(t, out, "table=platform.outbox")
	require.Contains(t, out, "table=platform.audit_log")
	require.Contains(t, out, "rows=1")
}

func TestOldListsFinishedPartitions(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	m := NewManager(pool)
	require.NoError(t, func() error {
		_, err := m.EnsureAt(ctx, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC))
		return err
	}())

	// Partitions 2026_01 and 2026_02 end before 20 March.
	old, err := m.Old(ctx, Outbox, time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.Equal(t, []string{"outbox_2026_01", "outbox_2026_02"}, old)

	old, err = m.Old(ctx, Outbox, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.Empty(t, old)
}
