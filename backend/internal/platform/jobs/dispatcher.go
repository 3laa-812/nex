package jobs

import (
	"context"
	"fmt"

	"github.com/riverqueue/river"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// Dispatcher inserts one River job per consumer inside the relay's
// transaction. If inserting fails, the transaction rolls back and the outbox
// rows stay unpublished.
type Dispatcher struct {
	client *Client
}

// NewDispatcher returns a Dispatcher that enqueues on client.
func NewDispatcher(client *Client) *Dispatcher {
	return &Dispatcher{client: client}
}

// Dispatch implements outbox.Dispatcher.
func (d *Dispatcher) Dispatch(ctx context.Context, tx db.Tx, e events.Event, subs []events.Subscription) error {
	for _, sub := range subs {
		args := EventArgs{
			Consumer:    sub.Consumer,
			EventID:     e.ID,
			Type:        e.Type,
			Version:     e.Version,
			OccurredAt:  e.OccurredAt,
			Aggregate:   e.Aggregate,
			AggregateID: e.AggregateID,
			AggVersion:  e.AggVersion,
			Data:        e.Data,
			TraceID:     e.TraceID,
		}
		if _, err := d.client.InsertTx(ctx, tx, args, &river.InsertOpts{Queue: QueueDefault}); err != nil {
			return fmt.Errorf("jobs: enqueue %s for %s: %w", e.Type, sub.Consumer, err)
		}
	}
	return nil
}
