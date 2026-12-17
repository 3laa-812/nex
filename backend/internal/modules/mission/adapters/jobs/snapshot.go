// Package jobs runs the mission background jobs.
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
	"github.com/3laa-812/nex/backend/internal/platform/jobs"
)

// SnapshotKind is the River job kind. Do not rename it: stored jobs carry the
// name.
const SnapshotKind = "mission.snapshot"

// ConsumerSnapshot is the consumer name in docs/BE/06-events-and-jobs.md §5.
const ConsumerSnapshot = "mission.snapshot"

// submissionCreated is the event this consumer subscribes to.
const submissionCreated = "submission.created"

// snapshotTimeout bounds one snapshot job. The default River timeout of one
// minute is too short for a download of up to 100 MB plus its upload.
const snapshotTimeout = 10 * time.Minute

// SnapshotArgs names the submission to snapshot.
type SnapshotArgs struct {
	SubmissionID uuid.UUID `json:"submissionId"`
}

// Kind implements river.JobArgs.
func (SnapshotArgs) Kind() string { return SnapshotKind }

// Snapshotter copies the repository of one submission into storage.
type Snapshotter interface {
	SnapshotSubmission(ctx context.Context, id uuid.UUID) (bool, error)
}

// SnapshotWorker stores the repository snapshot of a new submission.
type SnapshotWorker struct {
	river.WorkerDefaults[SnapshotArgs]

	snap Snapshotter
	log  *slog.Logger
}

// NewSnapshotWorker builds the worker.
func NewSnapshotWorker(snap Snapshotter, log *slog.Logger) *SnapshotWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &SnapshotWorker{snap: snap, log: log}
}

// Timeout implements river.Worker.
func (*SnapshotWorker) Timeout(*river.Job[SnapshotArgs]) time.Duration { return snapshotTimeout }

// Work implements river.Worker.
func (w *SnapshotWorker) Work(ctx context.Context, job *river.Job[SnapshotArgs]) error {
	id := job.Args.SubmissionID
	if id == uuid.Nil {
		return nil
	}
	stored, err := w.snap.SnapshotSubmission(ctx, id)
	switch {
	case errors.Is(err, domain.ErrSubmissionNotFound):
		// The submission was removed before the job ran.
		w.log.InfoContext(ctx, "mission: submission is gone", "submission_id", id)
		return nil
	case errors.Is(err, domain.ErrNoRepository):
		w.log.InfoContext(ctx, "mission: nothing to snapshot", "submission_id", id)
		return nil
	case err != nil:
		return err
	}
	if stored {
		w.log.InfoContext(ctx, "mission: snapshot stored", "submission_id", id, "job_id", job.ID)
	}
	return nil
}

// Enqueuer inserts a River job inside the caller's transaction.
type Enqueuer interface {
	InsertTx(ctx context.Context, tx db.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
}

// Subscribe registers the mission.snapshot consumer for submission.created. The
// handler only inserts the job, in the same transaction that marks the event
// processed; the download runs later in its own job.
func Subscribe(reg *events.Registry, client Enqueuer) error {
	return reg.Subscribe(submissionCreated, ConsumerSnapshot, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			SubmissionID uuid.UUID `json:"submissionId"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("mission: decode %s: %w", submissionCreated, err)
		}
		if data.SubmissionID == uuid.Nil {
			return errors.New("mission: " + submissionCreated + " has no submission id")
		}
		_, err := client.InsertTx(ctx, tx, SnapshotArgs{SubmissionID: data.SubmissionID}, &river.InsertOpts{
			Queue:      jobs.QueueBulk,
			UniqueOpts: river.UniqueOpts{ByArgs: true},
		})
		if err != nil {
			return fmt.Errorf("mission: enqueue snapshot of %s: %w", data.SubmissionID, err)
		}
		return nil
	})
}
