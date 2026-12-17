// Package jobs runs the evidence background jobs: the confidence consumer,
// the nightly decay sweep and the admin rebuild (06-events-and-jobs §5, §8).
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// ConsumerConfidence is the consumer name in 06-events-and-jobs §5.
const ConsumerConfidence = "evidence.confidence"

// evidenceAdded is the event this consumer subscribes to.
const evidenceAdded = "evidence.added"

// Recomputer recomputes one student's confidence inside a transaction.
type Recomputer interface {
	RecomputeConfidence(ctx context.Context, tx db.Tx, studentID uuid.UUID) error
}

// Subscribe registers the evidence.confidence consumer for evidence.added.
// The handler runs the recompute directly: it is a pure function of the
// ledger with a natural upsert, so there is nothing to defer to a job and
// the event transaction doubles as the retry boundary.
func Subscribe(reg *events.Registry, rec Recomputer) error {
	return reg.Subscribe(evidenceAdded, ConsumerConfidence, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			StudentID uuid.UUID `json:"studentId"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("evidence: decode %s: %w", evidenceAdded, err)
		}
		if data.StudentID == uuid.Nil {
			return errors.New("evidence: " + evidenceAdded + " has no student id")
		}
		return rec.RecomputeConfidence(ctx, tx, data.StudentID)
	})
}

// ConfidenceRebuildKind is the River job kind of the admin rebuild.
const ConfidenceRebuildKind = "evidence.confidence.rebuild"

// ConfidenceRebuildArgs has no fields.
type ConfidenceRebuildArgs struct{}

// Kind implements river.JobArgs.
func (ConfidenceRebuildArgs) Kind() string { return ConfidenceRebuildKind }

// AllRecomputer replays every student's evidence.
type AllRecomputer interface {
	RebuildConfidence(ctx context.Context) (int, error)
}

// ConfidenceRebuildWorker replays all evidence into the projection.
type ConfidenceRebuildWorker struct {
	river.WorkerDefaults[ConfidenceRebuildArgs]

	rec AllRecomputer
}

// NewConfidenceRebuildWorker builds the worker.
func NewConfidenceRebuildWorker(rec AllRecomputer) *ConfidenceRebuildWorker {
	return &ConfidenceRebuildWorker{rec: rec}
}

// Work implements river.Worker.
func (w *ConfidenceRebuildWorker) Work(ctx context.Context, _ *river.Job[ConfidenceRebuildArgs]) error {
	_, err := w.rec.RebuildConfidence(ctx)
	return err
}
