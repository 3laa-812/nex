// Package jobs runs scheduled mentoring jobs: hold expiry and no-show sweep.
package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
)

// FlipExpiredHoldsKind is the River job kind.
const FlipExpiredHoldsKind = "mentoring.holds.expiry"

// FlipExpiredHoldsArgs has no fields.
type FlipExpiredHoldsArgs struct{}

// Kind implements river.JobArgs.
func (FlipExpiredHoldsArgs) Kind() string { return FlipExpiredHoldsKind }

// HoldFlipper flips expired holds.
type HoldFlipper interface {
	FlipExpiredHolds(ctx context.Context) error
}

// FlipExpiredHoldsWorker runs one hold-expiry pass.
type FlipExpiredHoldsWorker struct {
	river.WorkerDefaults[FlipExpiredHoldsArgs]

	svc HoldFlipper
	log *slog.Logger
}

// NewFlipExpiredHoldsWorker builds the worker.
func NewFlipExpiredHoldsWorker(svc HoldFlipper, log *slog.Logger) *FlipExpiredHoldsWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &FlipExpiredHoldsWorker{svc: svc, log: log}
}

// Work implements river.Worker.
func (w *FlipExpiredHoldsWorker) Work(ctx context.Context, _ *river.Job[FlipExpiredHoldsArgs]) error {
	if err := w.svc.FlipExpiredHolds(ctx); err != nil {
		return err
	}
	w.log.InfoContext(ctx, "mentoring: expired holds flipped")
	return nil
}
