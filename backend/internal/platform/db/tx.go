package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Tx is the transaction handle passed to repositories and the outbox appender.
// One transaction belongs to one goroutine; never share it.
type Tx = pgx.Tx

// TxRunner runs fn in one transaction and commits when fn returns nil.
// It retries on serialization failure (40001) and deadlock (40P01).
// Use cases start their transaction through this interface so tests can
// substitute it.
type TxRunner interface {
	Run(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// Runner is the production TxRunner.
type Runner struct {
	pool        *pgxpool.Pool
	maxAttempts int
}

// NewRunner returns a Runner that retries a failed transaction up to
// maxAttempts times (3 by default).
func NewRunner(pool *pgxpool.Pool) *Runner {
	return &Runner{pool: pool, maxAttempts: 3}
}

// Run implements TxRunner.
func (r *Runner) Run(ctx context.Context, fn func(context.Context, Tx) error) error {
	return runWithRetry(ctx, r.pool, r.maxAttempts, fn)
}

// Pool returns the underlying pool. Workers and batch jobs use it to size
// their own pools; request paths must go through Run.
func (r *Runner) Pool() *pgxpool.Pool { return r.pool }

func runWithRetry(ctx context.Context, pool *pgxpool.Pool, maxAttempts int, fn func(context.Context, Tx) error) error {
	var err error
	for attempt := range maxAttempts {
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return fn(ctx, tx) })
		if !isRetryable(err) {
			return err
		}
		timer := time.NewTimer(backoff(attempt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return err
}
