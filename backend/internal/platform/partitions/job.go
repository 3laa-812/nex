package partitions

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

// EnsureJobKind is the River job kind for the partition maintenance job. Do not
// rename it: stored jobs carry the name.
const EnsureJobKind = "platform.partitions.ensure"

// EnsureArgs has no fields: the schedule decides when to run.
type EnsureArgs struct{}

// Kind implements river.JobArgs.
func (EnsureArgs) Kind() string { return EnsureJobKind }

// EnsureWorker creates partitions and reports default-partition rows.
type EnsureWorker struct {
	river.WorkerDefaults[EnsureArgs]

	mgr *Manager
	log *slog.Logger
}

// NewEnsureWorker builds the worker for EnsureArgs.
func NewEnsureWorker(pool *pgxpool.Pool, log *slog.Logger) *EnsureWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &EnsureWorker{mgr: NewManager(pool), log: log}
}

// Work implements river.Worker.
func (w *EnsureWorker) Work(ctx context.Context, _ *river.Job[EnsureArgs]) error {
	report, err := w.mgr.Ensure(ctx)
	if err != nil {
		return err
	}
	if len(report.Created) > 0 {
		w.log.InfoContext(ctx, "partitions: created", "count", len(report.Created), "tables", report.Created)
	}
	for table, n := range report.DefaultRows {
		if n > 0 {
			// The design asks for an alert here: rows in a DEFAULT partition
			// mean a partition was missing when they were written. Logging at
			// error level is the alert hook until M14 adds the metric.
			w.log.ErrorContext(ctx, "partitions: rows in the DEFAULT partition",
				"table", table, "rows", n)
		}
	}
	return nil
}
