package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	simdb "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/sim/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// CreateRun abandons any open run for the same simulation and starts a new one.
func (s *Store) CreateRun(ctx context.Context, tx db.Tx, run domain.Run) (domain.Run, error) {
	q := s.qtx(tx)
	if err := q.AbandonInProgressRunsByUserSimulation(ctx, simdb.AbandonInProgressRunsByUserSimulationParams{
		UserID: run.UserID, SimulationID: run.SimulationID,
	}); err != nil {
		return domain.Run{}, err
	}
	row, err := q.InsertSimulationRun(ctx, simdb.InsertSimulationRunParams{
		ID: run.ID, UserID: run.UserID, SimulationID: run.SimulationID,
		SimVersion: int32(run.SimVersion), //nolint:gosec // bounded by simulation version
	})
	if err != nil {
		return domain.Run{}, err
	}
	return runFromValues(row.ID, row.UserID, row.SimulationID, row.Status, row.Score,
		row.SimVersion, row.StartedAt, row.CompletedAt), nil
}

// GetRun implements the port.
func (s *Store) GetRun(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Run, error) {
	row, err := s.qtx(tx).GetSimulationRun(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Run{}, domain.ErrRunNotFound
	}
	if err != nil {
		return domain.Run{}, err
	}
	return runFromValues(row.ID, row.UserID, row.SimulationID, row.Status, row.Score,
		row.SimVersion, row.StartedAt, row.CompletedAt), nil
}

// ListRunSteps implements the port.
func (s *Store) ListRunSteps(ctx context.Context, tx db.Tx, runID uuid.UUID) ([]domain.RunStep, error) {
	rows, err := s.qtx(tx).ListSimulationRunSteps(ctx, runID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.RunStep, 0, len(rows))
	for _, r := range rows {
		out = append(out, runStepFromValues(r.ID, r.RunID, r.StepID, r.ClientStepID, r.Choice, r.Result, r.CreatedAt))
	}
	return out, nil
}

// SubmitStep inserts a run step idempotently by step key.
func (s *Store) SubmitStep(ctx context.Context, tx db.Tx, step domain.RunStep) (domain.RunStep, bool, error) {
	q := s.qtx(tx)
	result, err := json.Marshal(step.Result)
	if err != nil {
		return domain.RunStep{}, false, err
	}
	var choice *string
	if step.Choice != "" {
		c := step.Choice
		choice = &c
	}
	row, err := q.InsertSimulationRunStep(ctx, simdb.InsertSimulationRunStepParams{
		ID: step.ID, RunID: step.RunID, StepID: step.StepID,
		ClientStepID: step.StepKey, Choice: choice, Result: result,
	})
	if err == nil {
		return runStepFromValues(row.ID, row.RunID, row.StepID, row.ClientStepID, row.Choice, row.Result, row.CreatedAt), true, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		existing, gerr := q.GetSimulationRunStepByClient(ctx, simdb.GetSimulationRunStepByClientParams{
			RunID: step.RunID, ClientStepID: step.StepKey,
		})
		if gerr != nil {
			return domain.RunStep{}, false, gerr
		}
		return runStepFromValues(existing.ID, existing.RunID, existing.StepID, existing.ClientStepID, existing.Choice, existing.Result, existing.CreatedAt), false, nil
	}
	return domain.RunStep{}, false, err
}

// CompleteRun marks a run as completed.
func (s *Store) CompleteRun(ctx context.Context, tx db.Tx, runID uuid.UUID, score int) error {
	return s.qtx(tx).CompleteSimulationRun(ctx, simdb.CompleteSimulationRunParams{
		ID: runID, Score: int32(score), //nolint:gosec // score is bounded by script weights
	})
}

// AbandonStaleRuns marks runs with no activity before olderThan as abandoned.
func (s *Store) AbandonStaleRuns(ctx context.Context, olderThan time.Time) (int64, error) {
	return s.q.AbandonStaleRuns(ctx, olderThan)
}

// SaveReflection upserts the one reflection per run.
func (s *Store) SaveReflection(ctx context.Context, tx db.Tx, refl domain.Reflection) error {
	note := refl.Note
	if note != nil && *note == "" {
		note = nil
	}
	return s.qtx(tx).UpsertSimulationReflection(ctx, simdb.UpsertSimulationReflectionParams{
		RunID: refl.RunID, Enjoyed: int16(refl.Enjoyed), //nolint:gosec // validated 1..5
		Stress: int16(refl.Stress), RepeatIt: refl.RepeatIt, Note: note, //nolint:gosec // validated 1..5
	})
}

// ListReflectedRuns returns completed runs with reflections and simulation meta.
func (s *Store) ListReflectedRuns(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.ReflectedRun, error) {
	rows, err := s.qtx(tx).ListReflectedCompletedRuns(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.ReflectedRun, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.ReflectedRun{
			Run: runFromValues(r.ID, r.UserID, r.SimulationID, r.Status, r.Score,
				r.SimVersion, r.StartedAt, r.CompletedAt),
			TrackID: r.TrackID, Situation: r.Situation,
			Reflection: domain.Reflection{
				RunID: r.ID, Enjoyed: int(r.Enjoyed), Stress: int(r.Stress),
				RepeatIt: r.RepeatIt, Note: r.Note, CreatedAt: r.ReflectedAt,
			},
		})
	}
	return out, nil
}

// SaveCareerFit stores the latest Career Fit Report snapshot.
func (s *Store) SaveCareerFit(ctx context.Context, tx db.Tx, userID uuid.UUID, rc domain.CareerFit) error {
	payload, err := json.Marshal(rc)
	if err != nil {
		return err
	}
	return s.qtx(tx).SaveCareerFitReport(ctx, simdb.SaveCareerFitReportParams{
		StudentID: userID, BasedOnRuns: int32(rc.BasedOnRuns), Result: payload, //nolint:gosec // bounded by reflection count
	})
}

// GetCareerFit reads the stored Career Fit Report.
func (s *Store) GetCareerFit(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.CareerFit, bool, error) {
	row, err := s.qtx(tx).GetCareerFitReport(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.CareerFit{}, false, nil
	}
	if err != nil {
		return domain.CareerFit{}, false, err
	}
	var out domain.CareerFit
	if err := json.Unmarshal(row.Result, &out); err != nil {
		return domain.CareerFit{}, false, err
	}
	return out, true, nil
}

func runFromValues(id, userID, simulationID uuid.UUID, status string, score, version int32,
	startedAt time.Time, completedAt pgtype.Timestamptz,
) domain.Run {
	run := domain.Run{
		ID: id, UserID: userID, SimulationID: simulationID,
		SimVersion: int(version), Status: domain.RunStatus(status),
		Score: int(score), StartedAt: startedAt,
	}
	if completedAt.Valid {
		t := completedAt.Time
		run.CompletedAt = &t
	}
	return run
}

func runStepFromValues(id, runID, stepID uuid.UUID, stepKey string, choice *string,
	result json.RawMessage, createdAt time.Time,
) domain.RunStep {
	res := map[string]any{}
	_ = json.Unmarshal(result, &res)
	ch := ""
	if choice != nil {
		ch = *choice
	}
	return domain.RunStep{
		ID: id, RunID: runID, StepID: stepID, StepKey: stepKey,
		Choice: ch, Result: res, CreatedAt: createdAt,
	}
}
