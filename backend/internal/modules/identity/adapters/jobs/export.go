package jobs

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/jobs"
)

// ExportKind is the River job kind for async account export generation.
const ExportKind = "identity.export.account"

// ExportArgs identifies the export row to generate.
type ExportArgs struct {
	ExportID uuid.UUID `json:"exportId"`
	UserID   uuid.UUID `json:"userId"`
}

// Kind implements river.JobArgs.
func (ExportArgs) Kind() string { return ExportKind }

// ExportWorker generates one account export.
type ExportWorker struct {
	river.WorkerDefaults[ExportArgs]

	svc *identityapp.Service
	log interface{ InfoContext(context.Context, string, ...any) }
}

// NewExportWorker builds the worker.
func NewExportWorker(svc *identityapp.Service) *ExportWorker {
	return &ExportWorker{svc: svc}
}

// Work implements river.Worker.
func (w *ExportWorker) Work(ctx context.Context, job *river.Job[ExportArgs]) error {
	if err := w.svc.GenerateAccountExport(ctx, job.Args.ExportID, job.Args.UserID); err != nil {
		return fmt.Errorf("identity: generate export %s: %w", job.Args.ExportID, err)
	}
	return nil
}

// JobInserter is the River client subset needed to enqueue exports.
type JobInserter interface {
	InsertTx(ctx context.Context, tx db.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
}

// EnqueueExport schedules export generation inside the caller's transaction.
func EnqueueExport(ctx context.Context, client JobInserter, tx db.Tx, exportID, userID uuid.UUID) error {
	_, err := client.InsertTx(ctx, tx, ExportArgs{ExportID: exportID, UserID: userID}, &river.InsertOpts{
		Queue: jobs.QueueDefault,
	})
	if err != nil {
		return fmt.Errorf("identity: enqueue export %s: %w", exportID, err)
	}
	return nil
}
