package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// ConfidenceDecayKind is the River job kind of the nightly decay sweep.
const ConfidenceDecayKind = "evidence.confidence.decay"

// ConfidenceDecayArgs has no fields.
type ConfidenceDecayArgs struct{}

// Kind implements river.JobArgs.
func (ConfidenceDecayArgs) Kind() string { return ConfidenceDecayKind }

// DecayStore is the student keyset read the decay worker pages over.
type DecayStore interface {
	ListStudentsWithEvidence(ctx context.Context, after *uuid.UUID, pageSize int32) ([]uuid.UUID, error)
}

// ConfidenceDecayWorker recomputes confidence for every student holding
// evidence, in keyset chunks of 1,000 (06-events-and-jobs §8). Recomputation
// is a pure function of the ledger, so crossing a decay boundary is the only
// thing that changes the result; running it for everyone nightly is the
// documented, cheap behaviour.
type ConfidenceDecayWorker struct {
	river.WorkerDefaults[ConfidenceDecayArgs]

	store DecayStore
	rec   func(ctx context.Context, tx db.Tx, studentID uuid.UUID) error
	tx    db.TxRunner
	log   *slog.Logger
}

// NewConfidenceDecayWorker builds the worker.
func NewConfidenceDecayWorker(store DecayStore, rec func(ctx context.Context, tx db.Tx, studentID uuid.UUID) error, tx db.TxRunner, log *slog.Logger) *ConfidenceDecayWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &ConfidenceDecayWorker{store: store, rec: rec, tx: tx, log: log}
}

// Timeout implements river.Worker: one student's recompute is milliseconds,
// but the sweep walks every student, so it gets ten minutes.
func (*ConfidenceDecayWorker) Timeout(*river.Job[ConfidenceDecayArgs]) time.Duration {
	return 10 * time.Minute
}

// Work implements river.Worker.
func (w *ConfidenceDecayWorker) Work(ctx context.Context, _ *river.Job[ConfidenceDecayArgs]) error {
	var after *uuid.UUID
	count := 0
	for {
		students, err := w.store.ListStudentsWithEvidence(ctx, after, 1000)
		if err != nil {
			return err
		}
		if len(students) == 0 {
			break
		}
		for _, studentID := range students {
			id := studentID
			if err := w.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				return w.rec(ctx, tx, id)
			}); err != nil {
				return err
			}
			count++
		}
		last := students[len(students)-1]
		after = &last
		if len(students) < 1000 {
			break
		}
	}
	w.log.InfoContext(ctx, "evidence: confidence decay sweep done", "students", count)
	return nil
}
