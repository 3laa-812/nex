package media

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
)

// SweepJobKind is the River job kind for the pending-upload sweep. Do not
// rename it: stored jobs carry the name.
const SweepJobKind = "platform.media.sweep"

// PendingRetention is how long an upload may stay pending before the sweep
// deletes its object and row (design: 24 h).
const PendingRetention = 24 * time.Hour

// sweepPage is the page size the sweep reads at a time.
const sweepPage int32 = 500

// SweepArgs has no fields: the schedule decides when to run.
type SweepArgs struct{}

// Kind implements river.JobArgs.
func (SweepArgs) Kind() string { return SweepJobKind }

// SweepRepo is the part of Repository the sweep needs.
type SweepRepo interface {
	ListPendingBefore(ctx context.Context, before time.Time, limit int32) ([]Object, error)
	MarkDeleted(ctx context.Context, id uuid.UUID) (bool, error)
}

// ObjectDeleter is the part of Store the sweep needs. A missing object is not
// an error, so a repeated sweep is harmless.
type ObjectDeleter interface {
	Delete(ctx context.Context, key string) error
}

// Sweeper removes uploads that stayed pending past PendingRetention. It deletes
// the stored object first and marks the row deleted after, so a crash between
// the two leaves a pending row for the next run rather than an orphan object.
type Sweeper struct {
	river.WorkerDefaults[SweepArgs]

	repo  SweepRepo
	store ObjectDeleter
	log   *slog.Logger
}

// NewSweeper builds the worker for SweepArgs.
func NewSweeper(repo SweepRepo, store ObjectDeleter, log *slog.Logger) *Sweeper {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Sweeper{repo: repo, store: store, log: log}
}

// Work implements river.Worker.
func (s *Sweeper) Work(ctx context.Context, _ *river.Job[SweepArgs]) error {
	n, err := s.SweepBefore(ctx, time.Now().Add(-PendingRetention))
	if err != nil {
		return err
	}
	s.log.InfoContext(ctx, "media: pending uploads swept", "rows", n)
	return nil
}

// SweepBefore deletes pending uploads created before cutoff, in pages.
func (s *Sweeper) SweepBefore(ctx context.Context, cutoff time.Time) (int, error) {
	var total int
	for {
		objs, err := s.repo.ListPendingBefore(ctx, cutoff.UTC(), sweepPage)
		if err != nil {
			return total, err
		}
		if len(objs) == 0 {
			return total, nil
		}
		for _, o := range objs {
			if err := s.store.Delete(ctx, o.ObjectKey); err != nil {
				return total, fmt.Errorf("media: sweep %s: %w", o.ID, err)
			}
			if _, err := s.repo.MarkDeleted(ctx, o.ID); err != nil {
				return total, err
			}
			total++
		}
		if len(objs) < int(sweepPage) {
			return total, nil
		}
		if err := ctx.Err(); err != nil {
			return total, err
		}
	}
}
