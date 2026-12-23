package postgres

import (
	"context"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
	"github.com/3laa-812/nex/backend/internal/platform/outbox"
)

// EventAppender appends rooms events to the platform outbox.
type EventAppender struct {
	inner *outbox.Appender
}

// NewEventAppender returns an appender over platform.outbox.
func NewEventAppender() *EventAppender { return &EventAppender{inner: outbox.NewAppender()} }

// Append implements the rooms EventAppender port.
func (a *EventAppender) Append(ctx context.Context, tx db.Tx, e events.Event) error {
	return a.inner.Append(ctx, tx, e)
}
