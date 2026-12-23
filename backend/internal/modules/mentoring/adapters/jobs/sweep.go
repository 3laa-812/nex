package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
)

// SweepNoShowKind is the River job kind.
const SweepNoShowKind = "mentoring.noshow.sweep"

// SweepNoShowArgs has no fields.
type SweepNoShowArgs struct{}

// Kind implements river.JobArgs.
func (SweepNoShowArgs) Kind() string { return SweepNoShowKind }

// NoShowSweeper marks no-shows.
type NoShowSweeper interface {
	SweepNoShow(ctx context.Context, cutoff time.Time) error
}

// SweepNoShowWorker runs one no-show sweep.
type SweepNoShowWorker struct {
	river.WorkerDefaults[SweepNoShowArgs]

	svc   NoShowSweeper
	grace time.Duration
	log   *slog.Logger
}

// NewSweepNoShowWorker builds the worker.
func NewSweepNoShowWorker(svc NoShowSweeper, grace time.Duration, log *slog.Logger) *SweepNoShowWorker {
	if grace <= 0 {
		grace = 15 * time.Minute
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &SweepNoShowWorker{svc: svc, grace: grace, log: log}
}

// Work implements river.Worker.
func (w *SweepNoShowWorker) Work(ctx context.Context, _ *river.Job[SweepNoShowArgs]) error {
	cutoff := time.Now().UTC().Add(-w.grace)
	if err := w.svc.SweepNoShow(ctx, cutoff); err != nil {
		return err
	}
	w.log.InfoContext(ctx, "mentoring: no-show sweep done", "cutoff", cutoff)
	return nil
}
