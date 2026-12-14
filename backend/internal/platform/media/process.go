package media

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/jobs"
)

// ProcessJobKind is the River job kind for media processing. Do not rename it:
// stored jobs carry the name.
const ProcessJobKind = "media.process"

// ProcessArgs identifies the row to process.
type ProcessArgs struct {
	MediaID uuid.UUID `json:"mediaId"`
}

// Kind implements river.JobArgs.
func (ProcessArgs) Kind() string { return ProcessJobKind }

// ObjectRepo is the part of Repository the processor needs.
type ObjectRepo interface {
	Get(ctx context.Context, id uuid.UUID) (Object, error)
	MarkAvailable(ctx context.Context, id uuid.UUID, scan ScanState) (bool, error)
	MarkRejected(ctx context.Context, id uuid.UUID, scan ScanState) (bool, error)
}

// ObjectStore is the part of Store the processor needs.
type ObjectStore interface {
	Stat(ctx context.Context, key string) (ObjectInfo, error)
}

// ErrRejected lets a Verifier reject an upload with a reason for the log.
var ErrRejected = errors.New("media: upload rejected")

// Verifier checks an object after it is uploaded, for example by sniffing its
// real content type.
type Verifier interface {
	Verify(ctx context.Context, o Object, info ObjectInfo) error
}

// Scanner checks an object for malware. A hit must return ErrRejected.
type Scanner interface {
	Scan(ctx context.Context, key string) error
}

// VerifierFunc adapts a function to Verifier.
type VerifierFunc func(ctx context.Context, o Object, info ObjectInfo) error

// Verify implements Verifier.
func (f VerifierFunc) Verify(ctx context.Context, o Object, info ObjectInfo) error {
	return f(ctx, o, info)
}

// Processor is the media.process worker. It reads the row, checks the stored
// object, then marks the row available or rejected. Every step is idempotent,
// so a retried or duplicated job changes nothing.
type Processor struct {
	river.WorkerDefaults[ProcessArgs]

	repo     ObjectRepo
	store    ObjectStore
	verifier Verifier
	scanner  Scanner
	log      *slog.Logger
}

// NewProcessor builds the worker. verifier may be nil.
func NewProcessor(repo ObjectRepo, store ObjectStore, verifier Verifier, log *slog.Logger) *Processor {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Processor{repo: repo, store: store, verifier: verifier, log: log}
}

// WithScanner attaches a malware scanner. Without one, scan state is skipped.
func (p *Processor) WithScanner(s Scanner) *Processor {
	p.scanner = s
	return p
}

// Work implements river.Worker.
func (p *Processor) Work(ctx context.Context, job *river.Job[ProcessArgs]) error {
	id := job.Args.MediaID
	o, err := p.repo.Get(ctx, id)
	if errors.Is(err, ErrNotFound) {
		// The row was deleted before the job ran; nothing to do.
		return nil
	}
	if err != nil {
		return err
	}
	if o.State != StatePending {
		p.log.InfoContext(ctx, "media: already processed", "media_id", id, "state", o.State)
		return nil
	}

	info, err := p.store.Stat(ctx, o.ObjectKey)
	switch {
	case errors.Is(err, ErrNotFound):
		return p.reject(ctx, id, "object is missing from storage")
	case err != nil:
		// A storage blip is worth a retry; River backs off.
		return fmt.Errorf("media: process %s: %w", id, err)
	case info.Size != o.SizeBytes:
		return p.reject(ctx, id, fmt.Sprintf("stored size %d does not match the declared %d", info.Size, o.SizeBytes))
	}

	if p.verifier != nil {
		if err := p.verifier.Verify(ctx, o, info); err != nil {
			if errors.Is(err, ErrRejected) {
				return p.reject(ctx, id, err.Error())
			}
			return fmt.Errorf("media: verify %s: %w", id, err)
		}
	}

	scan := ScanSkipped
	if p.scanner != nil {
		if err := p.scanner.Scan(ctx, o.ObjectKey); err != nil {
			if errors.Is(err, ErrRejected) {
				return p.reject(ctx, id, err.Error())
			}
			return fmt.Errorf("media: scan %s: %w", id, err)
		}
		scan = ScanPassed
	}

	changed, err := p.repo.MarkAvailable(ctx, id, scan)
	if err != nil {
		return err
	}
	if changed {
		p.log.InfoContext(ctx, "media: available", "media_id", id, "owner_id", o.OwnerID, "size", o.SizeBytes)
	}
	return nil
}

// reject marks the row rejected and returns nil: a bad upload is not a job
// failure, so River must not retry it.
func (p *Processor) reject(ctx context.Context, id uuid.UUID, reason string) error {
	if _, err := p.repo.MarkRejected(ctx, id, ScanFailed); err != nil {
		return err
	}
	p.log.WarnContext(ctx, "media: rejected", "media_id", id, "reason", reason)
	return nil
}

// JobInserter inserts a River job inside the caller's transaction.
type JobInserter interface {
	InsertTx(ctx context.Context, tx db.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
}

// EnqueueProcess schedules processing inside the caller's transaction, so the
// job exists exactly when the completion row commits. Duplicate enqueues of the
// same media id collapse into one job.
func EnqueueProcess(ctx context.Context, client JobInserter, tx db.Tx, mediaID uuid.UUID) error {
	if mediaID == uuid.Nil {
		return errors.New("media: media id is required")
	}
	_, err := client.InsertTx(ctx, tx, ProcessArgs{MediaID: mediaID}, &river.InsertOpts{
		Queue:      jobs.QueueBulk,
		UniqueOpts: river.UniqueOpts{ByArgs: true},
	})
	if err != nil {
		return fmt.Errorf("media: enqueue %s: %w", mediaID, err)
	}
	return nil
}
