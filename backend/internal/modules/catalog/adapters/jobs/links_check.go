package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres"
	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// LinksCheckKind is the River job kind. Do not rename it: stored jobs carry the
// name.
const LinksCheckKind = "catalog.links.check"

// linkTimeout bounds one resource check.
const linkTimeout = 10 * time.Second

// LinksCheckArgs has no fields: the schedule decides when to run.
type LinksCheckArgs struct{}

// Kind implements river.JobArgs.
func (LinksCheckArgs) Kind() string { return LinksCheckKind }

// SnapshotReader reads published snapshots for the link check.
type SnapshotReader interface {
	ListPublishedSnapshots(ctx context.Context, tx db.Tx, afterID *uuid.UUID, limit int32) ([]postgres.PublishedSnapshot, error)
}

// LinkChecker reports whether one resource link answers. An error means the link
// is dead.
type LinkChecker func(ctx context.Context, url string) error

// LinksCheckWorker checks every resource link of every published roadmap.
// Dead links are reported; publishing does not block on them.
type LinksCheckWorker struct {
	river.WorkerDefaults[LinksCheckArgs]

	tx    db.TxRunner
	repo  SnapshotReader
	check LinkChecker
	log   *slog.Logger
}

// NewLinksCheck builds the worker with an HTTP link checker.
func NewLinksCheck(tx db.TxRunner, repo SnapshotReader, client *http.Client, log *slog.Logger) *LinksCheckWorker {
	if client == nil {
		client = &http.Client{Timeout: linkTimeout}
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &LinksCheckWorker{tx: tx, repo: repo, check: httpCheck(client), log: log}
}

// WithChecker replaces the link checker; tests use it.
func (w *LinksCheckWorker) WithChecker(check LinkChecker) *LinksCheckWorker {
	w.check = check
	return w
}

// Work implements river.Worker.
func (w *LinksCheckWorker) Work(ctx context.Context, _ *river.Job[LinksCheckArgs]) error {
	checked, dead, err := w.Check(ctx)
	if err != nil {
		return err
	}
	w.log.InfoContext(ctx, "catalog: link check done", "checked", checked, "dead", dead)
	return nil
}

// Check walks the published snapshots in pages and returns the number of links
// checked and the number that failed.
func (w *LinksCheckWorker) Check(ctx context.Context) (checked, dead int, err error) {
	var after *uuid.UUID
	for {
		var page []postgres.PublishedSnapshot
		err := w.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			var err error
			page, err = w.repo.ListPublishedSnapshots(ctx, tx, after, pageSize)
			return err
		})
		if err != nil {
			return checked, dead, err
		}
		for _, snap := range page {
			for _, topic := range topicsOf(snap.Stages) {
				for _, resource := range topic.Resources {
					if err := ctx.Err(); err != nil {
						return checked, dead, err
					}
					checked++
					if err := w.check(ctx, resource.URL); err != nil {
						dead++
						w.log.WarnContext(ctx, "catalog: dead resource link",
							"roadmapId", snap.RoadmapID, "slug", snap.Slug,
							"topicId", topic.ID, "url", resource.URL, "err", err)
					}
				}
			}
			id := snap.RoadmapID
			after = &id
		}
		if len(page) < int(pageSize) {
			return checked, dead, nil
		}
	}
}

// topicsOf flattens the topics of every stage.
func topicsOf(stages []domain.Stage) []domain.Topic {
	var out []domain.Topic
	for _, stage := range stages {
		out = append(out, stage.Topics...)
	}
	return out
}

// httpCheck asks for the link with a HEAD request and falls back to GET, since
// some servers reject HEAD.
func httpCheck(client *http.Client) LinkChecker {
	return func(ctx context.Context, url string) error {
		cctx, cancel := context.WithTimeout(ctx, linkTimeout)
		defer cancel()
		req, err := http.NewRequestWithContext(cctx, http.MethodHead, url, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode < http.StatusBadRequest {
			return nil
		}
		if resp.StatusCode != http.StatusMethodNotAllowed {
			return fmt.Errorf("status %d", resp.StatusCode)
		}
		get, err := http.NewRequestWithContext(cctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp2, err := client.Do(get)
		if err != nil {
			return err
		}
		defer func() { _ = resp2.Body.Close() }()
		if resp2.StatusCode >= http.StatusBadRequest {
			return fmt.Errorf("status %d", resp2.StatusCode)
		}
		return nil
	}
}
