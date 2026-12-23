// Package jobs runs the verify event consumer and scheduled jobs: the
// assignment consumer, the assignment sweep and the weekly capacity rollover
// (06-events-and-jobs §5, §8).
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

	"github.com/3laa-812/nex/backend/internal/modules/verify/app"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// ConsumerAssign is the consumer name in 06-events-and-jobs §5.
const ConsumerAssign = "verify.assign"

// submissionCreated is the event this consumer subscribes to.
const submissionCreated = "submission.created"

// Assigner assigns a reviewer to one submission inside the caller's tx.
type Assigner interface {
	AssignSubmission(ctx context.Context, tx db.Tx, in app.SubmissionInfo) error
}

// Subscribe registers verify.assign for submission.created. The assignment
// runs in the event transaction, so the processed-events row, capacity claim,
// assignment and review.assigned commit together (natural + unique
// idempotency: the advisory lock and active-assignment check make a replay a
// no-op).
func Subscribe(reg *events.Registry, svc Assigner) error {
	return reg.Subscribe(submissionCreated, ConsumerAssign, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			SubmissionID uuid.UUID   `json:"submissionId"`
			MissionID    uuid.UUID   `json:"missionId"`
			StudentID    uuid.UUID   `json:"studentId"`
			TeamID       *uuid.UUID  `json:"teamId"`
			Attempt      int         `json:"attempt"`
			SkillIDs     []uuid.UUID `json:"skillIds"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("verify: decode %s: %w", submissionCreated, err)
		}
		if data.SubmissionID == uuid.Nil || data.MissionID == uuid.Nil || data.StudentID == uuid.Nil {
			return errors.New("verify: " + submissionCreated + " needs a submission, mission and student id")
		}
		return svc.AssignSubmission(ctx, tx, app.SubmissionInfo{
			ID:        data.SubmissionID,
			MissionID: data.MissionID,
			StudentID: data.StudentID,
			TeamID:    data.TeamID,
			Attempt:   data.Attempt,
			SkillIDs:  data.SkillIDs,
		})
	})
}

// SweepKind is the River job kind of the assignment sweep.
const SweepKind = "verify.assign.sweep"

// SweepArgs has no fields.
type SweepArgs struct{}

// Kind implements river.JobArgs.
func (SweepArgs) Kind() string { return SweepKind }

// Sweeper expires overdue assignments and retries unassigned submissions.
type Sweeper interface {
	Sweep(ctx context.Context) (int, error)
}

// SweepWorker runs one assignment sweep.
type SweepWorker struct {
	river.WorkerDefaults[SweepArgs]

	svc *app.Service
	log *slog.Logger
}

// NewSweepWorker builds the sweep worker.
func NewSweepWorker(svc *app.Service, log *slog.Logger) *SweepWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &SweepWorker{svc: svc, log: log}
}

// Work implements river.Worker.
func (w *SweepWorker) Work(ctx context.Context, _ *river.Job[SweepArgs]) error {
	n, err := w.svc.Sweep(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		w.log.InfoContext(ctx, "verify: submissions assigned", "count", n)
	}
	return nil
}

// CapacityRolloverKind is the River job kind of the weekly rollover.
const CapacityRolloverKind = "verify.capacity.rollover"

// CapacityRolloverArgs has no fields.
type CapacityRolloverArgs struct{}

// Kind implements river.JobArgs.
func (CapacityRolloverArgs) Kind() string { return CapacityRolloverKind }

// RolloverWorker creates the weekly capacity rows.
type RolloverWorker struct {
	river.WorkerDefaults[CapacityRolloverArgs]

	svc *app.Service
	log *slog.Logger
}

// NewCapacityRolloverWorker builds the rollover worker.
func NewCapacityRolloverWorker(svc *app.Service, log *slog.Logger) *RolloverWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &RolloverWorker{svc: svc, log: log}
}

// Work implements river.Worker.
func (w *RolloverWorker) Work(ctx context.Context, _ *river.Job[CapacityRolloverArgs]) error {
	n, err := w.svc.RolloverCapacity(ctx)
	if err != nil {
		return err
	}
	w.log.InfoContext(ctx, "verify: capacity rows ensured", "rows", n, "week", time.Now().UTC().Format("2006-01-02"))
	return nil
}
