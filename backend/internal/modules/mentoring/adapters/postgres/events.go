package postgres

import (
	"context"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/app"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	platformevents "github.com/3laa-812/nex/backend/internal/platform/events"
	"github.com/3laa-812/nex/backend/internal/platform/outbox"
)

// EventAppender adapts mentoring app events to the platform outbox.
type EventAppender struct {
	inner *outbox.Appender
}

// NewEventAppender returns an EventAppender.
func NewEventAppender() *EventAppender { return &EventAppender{inner: outbox.NewAppender()} }

// Append implements app.EventAppender.
func (a *EventAppender) Append(ctx context.Context, tx db.Tx, e app.Event) error {
	return a.inner.Append(ctx, tx, platformevents.Event{
		ID:          e.ID,
		Type:        e.Type,
		Version:     e.Version,
		OccurredAt:  e.OccurredAt,
		Aggregate:   e.Aggregate,
		AggregateID: e.AggregateID,
		AggVersion:  e.AggVersion,
		Data:        e.Data,
		TraceID:     e.TraceID,
	})
}
