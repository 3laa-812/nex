// Package idempotency makes unsafe POSTs safe to retry (backend design §6,
// ADR-0016). The first attempt claims the key; a replay returns the stored
// response instead of running the handler again.
package idempotency

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
)

// Kind is what the store decided about a request.
type Kind int

const (
	// KindProceed means this request is the first attempt (or took over a
	// crashed one) and must run the handler.
	KindProceed Kind = iota
	// KindReplay means the key was completed: return the stored response.
	KindReplay
	// KindReuse means the same key arrived with a different request body.
	KindReuse
	// KindInProgress means another attempt is still running.
	KindInProgress
)

// Decision is the store's answer for one request.
type Decision struct {
	Kind Kind
	// Status and Body are set for KindReplay.
	Status int
	Body   []byte
	// RetryAfter is set for KindInProgress.
	RetryAfter time.Duration
}

// Store reads and writes platform.idempotency_keys.
type Store struct {
	pool *pgxpool.Pool
	// LockTTL bounds how long an unfinished attempt blocks a retry. A crashed
	// attempt is taken over after it passes.
	LockTTL time.Duration
}

// NewStore returns a store. lockTTL defaults to 30 seconds when zero.
func NewStore(pool *pgxpool.Pool, lockTTL time.Duration) *Store {
	if lockTTL <= 0 {
		lockTTL = 30 * time.Second
	}
	return &Store{pool: pool, LockTTL: lockTTL}
}

// Reserve claims the key or reports what happened before.
func (s *Store) Reserve(ctx context.Context, userID uuid.UUID, key, route string, requestHash []byte) (Decision, error) {
	return s.reserveWith(ctx, platformdb.New(s.pool), userID, key, route, requestHash)
}

// ReserveTx claims the key inside the caller's database transaction so the
// idempotency reservation, business effect, outbox event, and completion
// commit atomically (D-18).
func (s *Store) ReserveTx(ctx context.Context, tx db.Tx, userID uuid.UUID, key, route string, requestHash []byte) (Decision, error) {
	return s.reserveWith(ctx, platformdb.New(tx), userID, key, route, requestHash)
}

func (s *Store) reserveWith(ctx context.Context, q *platformdb.Queries, userID uuid.UUID, key, route string, requestHash []byte) (Decision, error) {
	now := time.Now().UTC()
	lockedUntil := pgtype.Timestamptz{Time: now.Add(s.LockTTL), Valid: true}

	reserved, err := q.ReserveIdempotencyKey(ctx, platformdb.ReserveIdempotencyKeyParams{
		UserID:      userID,
		Key:         key,
		Route:       route,
		RequestHash: requestHash,
		LockedUntil: lockedUntil,
	})
	switch {
	case err == nil && reserved:
		return Decision{Kind: KindProceed}, nil
	case err != nil && !errors.Is(err, pgx.ErrNoRows):
		return Decision{}, fmt.Errorf("idempotency: reserve: %w", err)
	}

	row, err := q.GetIdempotencyKey(ctx, platformdb.GetIdempotencyKeyParams{UserID: userID, Key: key})
	if errors.Is(err, pgx.ErrNoRows) {
		// The row was released between the insert and the read.
		return Decision{Kind: KindProceed}, nil
	}
	if err != nil {
		return Decision{}, fmt.Errorf("idempotency: get: %w", err)
	}

	// A different payload under the same key is a client bug, in any state.
	if !bytes.Equal(row.RequestHash, requestHash) {
		return Decision{Kind: KindReuse}, nil
	}

	if row.State == "completed" {
		status := 0
		if row.ResponseStatus != nil {
			status = int(*row.ResponseStatus)
		}
		return Decision{Kind: KindReplay, Status: status, Body: row.ResponseBody}, nil
	}

	if row.LockedUntil.Valid && row.LockedUntil.Time.After(now) {
		retryAfter := row.LockedUntil.Time.Sub(now)
		if retryAfter < time.Second {
			retryAfter = time.Second
		}
		return Decision{Kind: KindInProgress, RetryAfter: retryAfter}, nil
	}

	// The lock expired: the earlier attempt crashed. Take the key over.
	taken, err := q.TakeOverIdempotencyKey(ctx, platformdb.TakeOverIdempotencyKeyParams{
		RequestHash: requestHash,
		Route:       route,
		LockedUntil: lockedUntil,
		UserID:      userID,
		Key:         key,
	})
	if err != nil {
		return Decision{}, fmt.Errorf("idempotency: take over: %w", err)
	}
	if taken == 0 {
		// Another request completed or took it over first; let the client retry.
		return Decision{Kind: KindInProgress, RetryAfter: time.Second}, nil
	}
	return Decision{Kind: KindProceed}, nil
}

// Complete stores the final response and releases the lock.
func (s *Store) Complete(ctx context.Context, userID uuid.UUID, key string, status int, body []byte) error {
	return s.completeWith(ctx, platformdb.New(s.pool), userID, key, status, body)
}

// CompleteTx stores the final response and releases the lock inside the
// caller's database transaction so the business effect and replay payload
// commit together (D-18).
func (s *Store) CompleteTx(ctx context.Context, tx db.Tx, userID uuid.UUID, key string, status int, body []byte) error {
	return s.completeWith(ctx, platformdb.New(tx), userID, key, status, body)
}

func (s *Store) completeWith(ctx context.Context, q *platformdb.Queries, userID uuid.UUID, key string, status int, body []byte) error {
	var stored []byte
	if len(bytes.TrimSpace(body)) > 0 && json.Valid(body) {
		stored = body
	}
	status32 := int32(status) // #nosec G115 -- callers pass an HTTP status code
	n, err := q.CompleteIdempotencyKey(ctx, platformdb.CompleteIdempotencyKeyParams{
		ResponseStatus: &status32,
		ResponseBody:   stored,
		UserID:         userID,
		Key:            key,
	})
	if err != nil {
		return fmt.Errorf("idempotency: complete: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("idempotency: complete %s: key is no longer in progress", key)
	}
	return nil
}

// Release deletes an in-progress key so the client can retry immediately.
// It is used when the handler failed with 5xx and stored nothing useful.
func (s *Store) Release(ctx context.Context, userID uuid.UUID, key string) error {
	err := platformdb.New(s.pool).ReleaseIdempotencyKey(ctx, platformdb.ReleaseIdempotencyKeyParams{
		UserID: userID,
		Key:    key,
	})
	if err != nil {
		return fmt.Errorf("idempotency: release: %w", err)
	}
	return nil
}
