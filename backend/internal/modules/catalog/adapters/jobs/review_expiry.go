// Package jobs runs the catalog background jobs (M3-T5): the review expiry
// scan and the resource link check.
package jobs

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// ReviewExpiryKind is the River job kind. Do not rename it: stored jobs carry
// the name.
const ReviewExpiryKind = "catalog.review.expiry"

// pageSize is the number of roadmaps read per chunk.
const pageSize int32 = 500

// ReviewExpiryArgs has no fields: the schedule decides when to run.
type ReviewExpiryArgs struct{}

// Kind implements river.JobArgs.
func (ReviewExpiryArgs) Kind() string { return ReviewExpiryKind }

// ExpiredReader reads published roadmaps past their review date.
type ExpiredReader interface {
	ListReviewExpired(ctx context.Context, tx db.Tx, afterID *uuid.UUID, limit int32) ([]postgres.ExpiredRoadmap, error)
}

// ReviewExpiryWorker flags roadmaps past review_expires_at. A roadmap past its
// date stays visible; the worker reports it so an admin schedules a re-review.
type ReviewExpiryWorker struct {
	river.WorkerDefaults[ReviewExpiryArgs]

	tx   db.TxRunner
	repo ExpiredReader
	log  *slog.Logger
}

// NewReviewExpiry builds the worker.
func NewReviewExpiry(tx db.TxRunner, repo ExpiredReader, log *slog.Logger) *ReviewExpiryWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &ReviewExpiryWorker{tx: tx, repo: repo, log: log}
}

// Work implements river.Worker.
func (w *ReviewExpiryWorker) Work(ctx context.Context, _ *river.Job[ReviewExpiryArgs]) error {
	n, err := w.Flag(ctx)
	if err != nil {
		return err
	}
	w.log.InfoContext(ctx, "catalog: review expiry scan done", "expired", n)
	return nil
}

// Flag reports every expired roadmap and returns the count. It scans by id in
// pages, so a large catalog does not load at once, and a re-run is harmless.
func (w *ReviewExpiryWorker) Flag(ctx context.Context) (int, error) {
	var total int
	var after *uuid.UUID
	for {
		var page []postgres.ExpiredRoadmap
		err := w.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			var err error
			page, err = w.repo.ListReviewExpired(ctx, tx, after, pageSize)
			return err
		})
		if err != nil {
			return total, err
		}
		for _, rm := range page {
			w.log.WarnContext(ctx, "catalog: roadmap needs re-review",
				"roadmapId", rm.ID, "slug", rm.Slug, "reviewExpiresAt", rm.ReviewExpiresAt)
			id := rm.ID
			after = &id
			total++
		}
		if len(page) < int(pageSize) {
			return total, nil
		}
		if err := ctx.Err(); err != nil {
			return total, err
		}
	}
}
