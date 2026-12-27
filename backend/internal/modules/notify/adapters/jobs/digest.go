package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	notifyapp "github.com/3laa-812/nex/backend/internal/modules/notify/app"
)

// WeeklyDigestKind is the River job kind for the MVP Weekly Digest (D-09).
const WeeklyDigestKind = "notify.digest.weekly"

// WeeklyDigestArgs schedules one weekly digest sweep.
type WeeklyDigestArgs struct{}

// Kind implements river.JobArgs.
func (WeeklyDigestArgs) Kind() string { return WeeklyDigestKind }

// DigestRunner runs one idempotent weekly digest pass.
type DigestRunner interface {
	RunWeeklyDigest(ctx context.Context, now time.Time) (int, error)
}

// WeeklyDigestWorker executes the weekly digest periodic job.
type WeeklyDigestWorker struct {
	river.WorkerDefaults[WeeklyDigestArgs]
	runner DigestRunner
	clock  func() time.Time
	log    *slog.Logger
}

// NewWeeklyDigestWorker constructs the weekly digest River worker.
func NewWeeklyDigestWorker(runner DigestRunner, log *slog.Logger) *WeeklyDigestWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &WeeklyDigestWorker{
		runner: runner,
		clock:  func() time.Time { return time.Now().UTC() },
		log:    log,
	}
}

// Work executes one idempotent weekly digest run.
func (w *WeeklyDigestWorker) Work(ctx context.Context, _ *river.Job[WeeklyDigestArgs]) error {
	if w.runner == nil {
		return nil
	}
	sent, err := w.runner.RunWeeklyDigest(ctx, w.clock())
	if err != nil {
		return err
	}
	w.log.InfoContext(ctx, "notify: weekly digest sweep completed", "sent", sent, "period", notifyapp.DigestDedupeKey("all", w.clock()))
	return nil
}
