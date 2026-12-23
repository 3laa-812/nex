package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
)

// StreakRolloverKind is the River job kind.
const StreakRolloverKind = "learning.streak.rollover"

// StreakRolloverArgs has no fields.
type StreakRolloverArgs struct{}

// Kind implements river.JobArgs.
func (StreakRolloverArgs) Kind() string { return StreakRolloverKind }

// StreakRecomputer recomputes streak projections.
type StreakRecomputer interface {
	RecomputeStreaks(ctx context.Context) (int, error)
}

// StreakRolloverWorker refreshes streak projections every hour.
type StreakRolloverWorker struct {
	river.WorkerDefaults[StreakRolloverArgs]
	svc StreakRecomputer
	log *slog.Logger
}

// NewStreakRolloverWorker builds the worker.
func NewStreakRolloverWorker(svc StreakRecomputer, log *slog.Logger) *StreakRolloverWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &StreakRolloverWorker{svc: svc, log: log}
}

// Work implements river.Worker.
func (w *StreakRolloverWorker) Work(ctx context.Context, _ *river.Job[StreakRolloverArgs]) error {
	n, err := w.svc.RecomputeStreaks(ctx)
	if err != nil {
		return err
	}
	w.log.InfoContext(ctx, "learning: streaks recomputed", "count", n)
	return nil
}
