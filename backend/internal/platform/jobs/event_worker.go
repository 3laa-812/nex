package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
	"github.com/3laa-812/nex/backend/internal/platform/outbox"
)

// EventWorker runs one consumer for one event. The processed-events row and
// the consumer's effect commit together, so a retried job does nothing.
type EventWorker struct {
	river.WorkerDefaults[EventArgs]

	reg    *events.Registry
	runner db.TxRunner
	log    *slog.Logger
}

// NewEventWorker builds the worker registered for EventArgs.
func NewEventWorker(reg *events.Registry, runner db.TxRunner, log *slog.Logger) *EventWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &EventWorker{reg: reg, runner: runner, log: log}
}

// Work implements river.Worker.
func (w *EventWorker) Work(ctx context.Context, job *river.Job[EventArgs]) error {
	handler, ok := w.handler(job.Args.Type, job.Args.Consumer)
	if !ok {
		// The subscription was removed after the job was enqueued. Dropping the
		// job is correct: no consumer wants this event anymore.
		w.log.WarnContext(ctx, "jobs: no handler for event",
			"type", job.Args.Type, "consumer", job.Args.Consumer, "event_id", job.Args.EventID)
		return nil
	}
	e := events.Event{
		ID:          job.Args.EventID,
		Type:        job.Args.Type,
		Version:     job.Args.Version,
		OccurredAt:  job.Args.OccurredAt,
		Aggregate:   job.Args.Aggregate,
		AggregateID: job.Args.AggregateID,
		AggVersion:  job.Args.AggVersion,
		Data:        job.Args.Data,
		TraceID:     job.Args.TraceID,
	}
	return w.runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		first, err := outbox.Processed(ctx, tx, job.Args.Consumer, e.ID)
		if err != nil || !first {
			return err
		}
		return handler(ctx, tx, e)
	})
}

func (w *EventWorker) handler(eventType, consumer string) (events.Handler, bool) {
	for _, sub := range w.reg.Consumers(eventType) {
		if sub.Consumer == consumer {
			return sub.Handler, true
		}
	}
	return nil, false
}
