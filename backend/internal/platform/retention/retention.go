// Package retention runs the documented cleanup jobs (docs/BE/06-events-and-jobs.md
// §8). Every job deletes in bounded batches and is safe to run twice, so a
// retry after a partial run changes nothing.
package retention

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
	"github.com/3laa-812/nex/backend/internal/platform/partitions"
)

// Job kinds. Do not rename them: stored jobs carry the name.
const (
	IdempotencyJobKind = "platform.cleanup.idempotency"
	OutboxJobKind      = "platform.cleanup.outbox"
	ProcessedJobKind   = "platform.cleanup.processed"
)

// Retention windows from the design: idempotency keys 48 h, outbox rows 7 days,
// processed events 14 days.
const (
	IdempotencyRetention = 48 * time.Hour
	OutboxRetention      = 7 * 24 * time.Hour
	ProcessedRetention   = 14 * 24 * time.Hour
)

// BatchSize is the documented batch of 5,000 rows per delete.
const BatchSize int32 = 5000

// maxBatches bounds one run so a large backlog is spread over several runs
// instead of holding locks for minutes.
const maxBatches = 20

// IdempotencyArgs has no fields: the schedule decides when to run.
type IdempotencyArgs struct{}

// Kind implements river.JobArgs.
func (IdempotencyArgs) Kind() string { return IdempotencyJobKind }

// OutboxArgs has no fields.
type OutboxArgs struct{}

// Kind implements river.JobArgs.
func (OutboxArgs) Kind() string { return OutboxJobKind }

// ProcessedArgs has no fields.
type ProcessedArgs struct{}

// Kind implements river.JobArgs.
func (ProcessedArgs) Kind() string { return ProcessedJobKind }

func deleteBatches(ctx context.Context, del func() (int64, error)) (int64, error) {
	var total int64
	for range maxBatches {
		n, err := del()
		if err != nil {
			return total, err
		}
		total += n
		if n < int64(BatchSize) {
			return total, nil
		}
		if err := ctx.Err(); err != nil {
			return total, err
		}
	}
	return total, nil
}

// IdempotencyCleaner deletes idempotency keys past their 48 h window.
type IdempotencyCleaner struct {
	river.WorkerDefaults[IdempotencyArgs]

	pool *pgxpool.Pool
	log  *slog.Logger
}

// NewIdempotencyCleaner builds the worker for IdempotencyArgs.
func NewIdempotencyCleaner(pool *pgxpool.Pool, log *slog.Logger) *IdempotencyCleaner {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &IdempotencyCleaner{pool: pool, log: log}
}

// Work implements river.Worker.
func (c *IdempotencyCleaner) Work(ctx context.Context, _ *river.Job[IdempotencyArgs]) error {
	n, err := c.CleanBefore(ctx, time.Now().Add(-IdempotencyRetention))
	if err != nil {
		return err
	}
	c.log.InfoContext(ctx, "retention: idempotency keys deleted", "rows", n)
	return nil
}

// CleanBefore deletes keys created before cutoff, in batches.
func (c *IdempotencyCleaner) CleanBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	q := platformdb.New(c.pool)
	return deleteBatches(ctx, func() (int64, error) {
		return q.DeleteOldIdempotencyKeys(ctx, platformdb.DeleteOldIdempotencyKeysParams{
			Before:    cutoff.UTC(),
			BatchSize: BatchSize,
		})
	})
}

// ProcessedCleaner deletes consumer idempotency rows past 14 days.
type ProcessedCleaner struct {
	river.WorkerDefaults[ProcessedArgs]

	pool *pgxpool.Pool
	log  *slog.Logger
}

// NewProcessedCleaner builds the worker for ProcessedArgs.
func NewProcessedCleaner(pool *pgxpool.Pool, log *slog.Logger) *ProcessedCleaner {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &ProcessedCleaner{pool: pool, log: log}
}

// Work implements river.Worker.
func (c *ProcessedCleaner) Work(ctx context.Context, _ *river.Job[ProcessedArgs]) error {
	n, err := c.CleanBefore(ctx, time.Now().Add(-ProcessedRetention))
	if err != nil {
		return err
	}
	c.log.InfoContext(ctx, "retention: processed events deleted", "rows", n)
	return nil
}

// CleanBefore deletes rows processed before cutoff, in batches.
func (c *ProcessedCleaner) CleanBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	q := platformdb.New(c.pool)
	return deleteBatches(ctx, func() (int64, error) {
		return q.DeleteOldProcessedEvents(ctx, platformdb.DeleteOldProcessedEventsParams{
			Before:    cutoff.UTC(),
			BatchSize: BatchSize,
		})
	})
}

// OutboxCleaner keeps published outbox rows for 7 days and then drops whole
// month partitions that no longer hold anything.
type OutboxCleaner struct {
	river.WorkerDefaults[OutboxArgs]

	pool *pgxpool.Pool
	log  *slog.Logger
}

// NewOutboxCleaner builds the worker for OutboxArgs.
func NewOutboxCleaner(pool *pgxpool.Pool, log *slog.Logger) *OutboxCleaner {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &OutboxCleaner{pool: pool, log: log}
}

// Work implements river.Worker.
func (c *OutboxCleaner) Work(ctx context.Context, _ *river.Job[OutboxArgs]) error {
	rows, dropped, err := c.CleanBefore(ctx, time.Now().Add(-OutboxRetention))
	if err != nil {
		return err
	}
	c.log.InfoContext(ctx, "retention: outbox cleaned", "rows", rows, "partitions", dropped)
	return nil
}

// CleanBefore deletes published rows older than cutoff, then drops month
// partitions that end before it and hold no unpublished row. A partition with
// an unpublished event is kept, because a stuck relay must not lose events.
func (c *OutboxCleaner) CleanBefore(ctx context.Context, cutoff time.Time) (int64, []string, error) {
	rows, err := deleteBatches(ctx, func() (int64, error) {
		return platformdb.New(c.pool).DeletePublishedOutboxBefore(ctx, platformdb.DeletePublishedOutboxBeforeParams{
			Before:    cutoff.UTC(),
			BatchSize: BatchSize,
		})
	})
	if err != nil {
		return rows, nil, err
	}

	old, err := partitions.NewManager(c.pool).Old(ctx, partitions.Outbox, cutoff)
	if err != nil {
		return rows, nil, err
	}
	var dropped []string
	for _, name := range old {
		pending, err := c.hasUnpublished(ctx, name)
		if err != nil {
			return rows, dropped, err
		}
		if pending {
			c.log.WarnContext(ctx, "retention: outbox partition kept, it holds unpublished events", "partition", name)
			continue
		}
		stmt := "DROP TABLE IF EXISTS " + pgx.Identifier{"platform", name}.Sanitize()
		if _, err := c.pool.Exec(ctx, stmt); err != nil {
			return rows, dropped, err
		}
		dropped = append(dropped, name)
	}
	return rows, dropped, nil
}

func (c *OutboxCleaner) hasUnpublished(ctx context.Context, partition string) (bool, error) {
	// The name comes from partitions.Old, which accepts only the naming scheme
	// this package creates.
	stmt := "SELECT EXISTS (SELECT 1 FROM " + pgx.Identifier{"platform", partition}.Sanitize() + " WHERE published_at IS NULL)"
	var found bool
	if err := c.pool.QueryRow(ctx, stmt).Scan(&found); err != nil {
		return false, err
	}
	return found, nil
}
