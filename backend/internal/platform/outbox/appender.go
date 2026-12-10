// Package outbox appends domain events inside the caller's transaction and
// relays unpublished rows to consumer jobs (backend design §15, ADR-0002).
package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// Appender inserts outbox rows. It is stateless and safe to share.
type Appender struct{}

// NewAppender returns an Appender.
func NewAppender() *Appender { return &Appender{} }

// Append writes one event row inside tx. Call it in the same transaction as
// the state change so neither can commit alone.
func (a *Appender) Append(ctx context.Context, tx db.Tx, e events.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if len(e.Data) == 0 {
		e.Data = json.RawMessage(`{}`)
	}
	params := platformdb.InsertOutboxEventParams{
		EventID:     e.ID,
		Aggregate:   e.Aggregate,
		AggregateID: e.AggregateID,
		// Validate bounds both conversions to the column types.
		AggVersion:    int32(e.AggVersion), // #nosec G115 -- Validate keeps it in int4 range
		Type:          e.Type,
		SchemaVersion: int16(e.Version), // #nosec G115 -- Validate keeps it in int2 range
		Payload:       e.Data,
	}
	if e.TraceID != "" {
		params.TraceID = &e.TraceID
	}
	if !e.OccurredAt.IsZero() {
		params.CreatedAt = pgtype.Timestamptz{Time: e.OccurredAt.UTC(), Valid: true}
	}
	if _, err := platformdb.New(tx).InsertOutboxEvent(ctx, params); err != nil {
		return fmt.Errorf("outbox: append %s: %w", e.Type, err)
	}
	return nil
}

// Processed records that consumer handled eventID and reports whether this was
// the first time. Call it in the same transaction as the consumer's effect: a
// crash then rolls back both, and a replay is safe.
func Processed(ctx context.Context, tx db.Tx, consumer string, eventID uuid.UUID) (bool, error) {
	first, err := platformdb.New(tx).InsertProcessedEvent(ctx, platformdb.InsertProcessedEventParams{
		Consumer: consumer,
		EventID:  eventID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("outbox: mark %s/%s processed: %w", consumer, eventID, err)
	}
	return first, nil
}
