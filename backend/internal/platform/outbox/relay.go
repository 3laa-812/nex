package outbox

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// Dispatcher turns claimed events into consumer jobs. The production
// implementation enqueues one River job per subscription inside tx (see
// platform/jobs). Tests use a recording dispatcher.
type Dispatcher interface {
	Dispatch(ctx context.Context, tx db.Tx, e events.Event, subs []events.Subscription) error
}

// RelayConfig tunes the relay loop.
type RelayConfig struct {
	// Batch is the maximum number of rows claimed per transaction.
	Batch int32
	// PollInterval is how long the relay sleeps when the outbox is empty.
	PollInterval time.Duration
}

// DefaultRelayConfig matches docs/BE/06-events-and-jobs.md §3 (batch 500,
// poll 500 ms).
func DefaultRelayConfig() RelayConfig {
	return RelayConfig{Batch: 500, PollInterval: 500 * time.Millisecond}
}

func (c RelayConfig) withDefaults() RelayConfig {
	if c.Batch < 1 || c.Batch > 5000 {
		c.Batch = 500
	}
	if c.PollInterval <= 0 {
		c.PollInterval = 500 * time.Millisecond
	}
	return c
}

// Relay claims unpublished outbox rows and hands them to the Dispatcher.
// Many relays may run at once: FOR UPDATE SKIP LOCKED plus the same
// transaction that marks rows published make a double dispatch impossible.
type Relay struct {
	pool     *pgxpool.Pool
	reg      *events.Registry
	dispatch Dispatcher
	log      *slog.Logger
	cfg      RelayConfig
}

// NewRelay builds a relay. log may be nil.
func NewRelay(pool *pgxpool.Pool, reg *events.Registry, dispatch Dispatcher, log *slog.Logger, cfg RelayConfig) *Relay {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Relay{pool: pool, reg: reg, dispatch: dispatch, log: log, cfg: cfg.withDefaults()}
}

// Run polls until ctx is cancelled. A failed batch is logged and retried after
// a short backoff; the rows stay unpublished, so nothing is lost.
func (r *Relay) Run(ctx context.Context) error {
	ticker := time.NewTicker(r.cfg.PollInterval)
	defer ticker.Stop()

	for {
		n, err := r.RunBatch(ctx)
		switch {
		case ctx.Err() != nil:
			return nil
		case err != nil:
			r.log.ErrorContext(ctx, "outbox relay: batch failed", "err", err)
			backoff := time.NewTimer(time.Second)
			select {
			case <-ctx.Done():
				backoff.Stop()
				return nil
			case <-backoff.C:
			}
		case n > 0:
			// The batch was full or non-empty: keep going without waiting.
		default:
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		}
	}
}

// RunBatch relays at most one batch and returns the number of events
// dispatched. A zero count means the outbox was empty.
func (r *Relay) RunBatch(ctx context.Context) (int, error) {
	var dispatched int
	err := db.WithTx(ctx, r.pool, func(tx db.Tx) error {
		q := platformdb.New(tx)
		rows, err := q.ClaimUnpublishedOutbox(ctx, r.cfg.Batch)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]int64, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
			e := fromRow(row)
			subs := r.reg.Consumers(e.Type)
			if len(subs) == 0 {
				// The startup check (Registry.Missing) should prevent this.
				// Mark it published anyway so one orphan cannot block the queue.
				r.log.WarnContext(ctx, "outbox relay: no consumer for event", "type", e.Type, "event_id", e.ID)
				continue
			}
			if err := r.dispatch.Dispatch(ctx, tx, e, subs); err != nil {
				return err
			}
			dispatched++
		}
		return q.MarkOutboxPublished(ctx, ids)
	})
	if err != nil {
		return 0, err
	}
	return dispatched, nil
}

func fromRow(row platformdb.ClaimUnpublishedOutboxRow) events.Event {
	e := events.Event{
		ID:          row.EventID,
		Type:        row.Type,
		Version:     int(row.SchemaVersion),
		OccurredAt:  row.CreatedAt.UTC(),
		Aggregate:   row.Aggregate,
		AggregateID: row.AggregateID,
		AggVersion:  int(row.AggVersion),
		Data:        row.Payload,
		Sequence:    row.ID,
	}
	if row.TraceID != nil {
		e.TraceID = *row.TraceID
	}
	return e
}
