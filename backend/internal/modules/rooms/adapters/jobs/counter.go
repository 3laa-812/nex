package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
)

// CounterReconcileKind is the River job kind for member counter repair.
const CounterReconcileKind = "rooms.counter.reconcile"

// CounterService is the subset of the rooms app service the reconcile job needs.
type CounterService interface {
	ReconcileCounters(ctx context.Context, batchSize int) (int, error)
}

// ReconcileCountersArgs has no fields: the nightly schedule decides when to run.
type ReconcileCountersArgs struct{}

// Kind implements river.JobArgs.
func (ReconcileCountersArgs) Kind() string { return CounterReconcileKind }

// ReconcileCountersWorker repairs member_count drift in keyset batches.
type ReconcileCountersWorker struct {
	river.WorkerDefaults[ReconcileCountersArgs]

	svc       CounterService
	batchSize int
	log       *slog.Logger
}

// NewReconcileCountersWorker builds the worker.
func NewReconcileCountersWorker(svc CounterService, log *slog.Logger) *ReconcileCountersWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &ReconcileCountersWorker{svc: svc, batchSize: 500, log: log}
}

// Work implements river.Worker.
func (w *ReconcileCountersWorker) Work(ctx context.Context, _ *river.Job[ReconcileCountersArgs]) error {
	repaired, err := w.svc.ReconcileCounters(ctx, w.batchSize)
	if err != nil {
		return err
	}
	if repaired > 0 {
		w.log.InfoContext(ctx, "rooms: member counters reconciled", "repaired", repaired)
	}
	return nil
}
