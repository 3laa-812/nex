// Package db owns the PostgreSQL connection pool and the transaction helper.
//
// Rules (backend design §8):
//   - READ COMMITTED by default; invariants live in constraints, locks and
//     guarded UPDATEs, not in Go if-statements.
//   - Transactions are short and never contain a network call.
//   - lock_timeout 2s and statement_timeout 5s for API connections.
//   - PgBouncer runs in transaction mode, so only transaction-scoped advisory
//     locks (pg_advisory_xact_lock) are allowed, never session locks.
package db

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrTooManyRetries is returned when a transaction keeps hitting
// serialization failures or deadlocks.
var ErrTooManyRetries = errors.New("db: transaction retried too many times")

// Options configures the pool.
type Options struct {
	URL              string
	MaxConns         int32
	StatementTimeout time.Duration
	LockTimeout      time.Duration
	AppName          string
	Tracer           pgx.QueryTracer
}

// Open creates a pool and verifies connectivity.
func Open(ctx context.Context, o Options) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(o.URL)
	if err != nil {
		return nil, fmt.Errorf("db: parse url: %w", err)
	}
	cfg.MaxConns = o.MaxConns
	rp := cfg.ConnConfig.RuntimeParams
	rp["application_name"] = o.AppName
	rp["statement_timeout"] = strconv.FormatInt(o.StatementTimeout.Milliseconds(), 10)
	rp["lock_timeout"] = strconv.FormatInt(o.LockTimeout.Milliseconds(), 10)
	rp["timezone"] = "UTC"
	if o.Tracer != nil {
		cfg.ConnConfig.Tracer = o.Tracer
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: new pool: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: ping: %w", err)
	}
	return pool, nil
}

// WithTx runs fn in a transaction and retries on serialization failure
// (40001) and deadlock (40P01) with jittered backoff. Every write path uses it.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	const maxAttempts = 3
	for attempt := range maxAttempts {
		err := pgx.BeginFunc(ctx, pool, fn)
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
	return ErrTooManyRetries
}

func isRetryable(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (pgErr.Code == "40001" || pgErr.Code == "40P01")
}

func backoff(attempt int) time.Duration {
	base := time.Duration(20*(1<<attempt)) * time.Millisecond
	// Jitter only. This is not a secret and does not need a cryptographic source.
	return base + time.Duration(rand.Int64N(int64(base))) //nolint:gosec // G404: retry jitter, not a security boundary
}

// SQLSTATE codes the domain layer maps to API errors.
const (
	CodeUniqueViolation    = "23505"
	CodeExclusionViolation = "23P01" // e.g. double booking -> 409 slot_taken
	CodeCheckViolation     = "23514" // e.g. room full -> 409 room_full
	CodeForeignKey         = "23503"
)

// IsCode reports whether err is a PostgreSQL error with the given SQLSTATE.
func IsCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
