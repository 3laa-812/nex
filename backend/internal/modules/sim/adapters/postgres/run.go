package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	simdb "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/sim/domain"
)

// CreateRun implements the port.
func (s *Store) CreateRun(ctx context.Context, userID, simulationID uuid.UUID) (domain.Run, error) {
	row, err := s.q.InsertSimulationRun(ctx, simdb.InsertSimulationRunParams{
		ID:           uuid.New(),
		UserID:       userID,
		SimulationID: simulationID,
	})
	if err != nil {
		return domain.Run{}, err
	}
	return toRun(row), nil
}

// GetRun implements the port.
func (s *Store) GetRun(ctx context.Context, id uuid.UUID) (domain.Run, error) {
	row, err := s.q.GetSimulationRun(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Run{}, domain.ErrRunNotFound
	}
	if err != nil {
		return domain.Run{}, err
	}
	return toRun(row), nil
}

// ListRunSteps implements the port.
func (s *Store) ListRunSteps(ctx context.Context, runID uuid.UUID) ([]domain.RunStep, error) {
	rows, err := s.q.ListSimulationRunSteps(ctx, runID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.RunStep, 0, len(rows))
	for _, r := range rows {
		out = append(out, toRunStep(r))
	}
	return out, nil
}

// SubmitStep implements the port.
func (s *Store) SubmitStep(ctx context.Context, runID, stepID uuid.UUID, clientStepID, choice string) (domain.RunStep, error) {
	var choicePtr *string
	if choice != "" {
		c := choice
		choicePtr = &c
	}
	row, err := s.q.InsertSimulationRunStep(ctx, simdb.InsertSimulationRunStepParams{
		ID:           uuid.New(),
		RunID:        runID,
		StepID:       stepID,
		ClientStepID: clientStepID,
		Choice:       choicePtr,
		Result:       []byte("{}"),
	})
	if err == nil {
		return toRunStep(row), nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		// conflict: fetch existing
		existing, gerr := s.q.GetSimulationRunStepByClient(ctx, simdb.GetSimulationRunStepByClientParams{
			RunID:        runID,
			ClientStepID: clientStepID,
		})
		if gerr != nil {
			return domain.RunStep{}, gerr
		}
		return toRunStep(existing), nil
	}
	return domain.RunStep{}, err
}

// ListCompletedRuns implements the port.
func (s *Store) ListCompletedRuns(ctx context.Context, userID uuid.UUID) ([]domain.Run, error) {
	rows, err := s.q.ListCompletedRunsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Run, 0, len(rows))
	for _, r := range rows {
		run := toRun(r)
		if run.Status == domain.RunCompleted {
			out = append(out, run)
		}
	}
	return out, nil
}

func toRun(r simdb.SimSimulationRun) domain.Run {
	run := domain.Run{
		ID:           r.ID,
		UserID:       r.UserID,
		SimulationID: r.SimulationID,
		Status:       domain.RunStatus(r.Status),
		Score:        int(r.Score),
		StartedAt:    r.StartedAt,
	}
	if r.CompletedAt.Valid {
		t := r.CompletedAt.Time
		run.CompletedAt = &t
	}
	return run
}

func toRunStep(r simdb.SimSimulationRunStep) domain.RunStep {
	result := map[string]any{}
	_ = json.Unmarshal(r.Result, &result)
	choice := ""
	if r.Choice != nil {
		choice = *r.Choice
	}
	return domain.RunStep{
		ID:           r.ID,
		RunID:        r.RunID,
		StepID:       r.StepID,
		ClientStepID: r.ClientStepID,
		Choice:       choice,
		Result:       result,
		CreatedAt:    r.CreatedAt,
	}
}

// CompleteRun marks a run as completed.
func (s *Store) CompleteRun(ctx context.Context, runID uuid.UUID, score int) error {
	return s.q.CompleteSimulationRun(ctx, simdb.CompleteSimulationRunParams{
		ID:    runID,
		Score: int32(score), //nolint:gosec
	})
}

// AbandonStaleRuns marks stale in-progress runs as abandoned.
// AbandonStaleRuns marks stale in-progress runs as abandoned.
func (s *Store) AbandonStaleRuns(ctx context.Context, olderThan time.Time) (int64, error) {
	return s.q.AbandonStaleRuns(ctx, olderThan)
}
