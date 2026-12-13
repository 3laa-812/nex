// Package jobs runs sim background jobs.
package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
)

// AbandonStaleKind is the River job kind.
const AbandonStaleKind = "sim.abandon.stale"

// AbandonStaleArgs has no fields.
type AbandonStaleArgs struct{}

// Kind implements river.JobArgs.
func (AbandonStaleArgs) Kind() string { return AbandonStaleKind }

// Abandoner marks stale runs as abandoned.
type Abandoner interface {
	AbandonStaleRuns(ctx context.Context, olderThan time.Time) (int64, error)
}

// AbandonStaleWorker abandons stale in-progress runs.
type AbandonStaleWorker struct {
	river.WorkerDefaults[AbandonStaleArgs]

	store     Abandoner
	olderThan time.Duration
	log       *slog.Logger
}

// NewAbandonStale builds the worker.
func NewAbandonStale(store Abandoner, olderThan time.Duration, log *slog.Logger) *AbandonStaleWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	if olderThan <= 0 {
		olderThan = 24 * time.Hour
	}
	return &AbandonStaleWorker{store: store, olderThan: olderThan, log: log}
}

// Work implements river.Worker.
func (w *AbandonStaleWorker) Work(ctx context.Context, _ *river.Job[AbandonStaleArgs]) error {
	n, err := w.store.AbandonStaleRuns(ctx, time.Now().Add(-w.olderThan))
	if err != nil {
		return err
	}
	w.log.InfoContext(ctx, "sim: abandoned stale runs", "count", n)
	return nil
}
