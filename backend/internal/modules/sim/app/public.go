// Package app is the sim use cases.
package app

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/sim/domain"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// Event types emitted by the sim module.
const (
	EventRunCompleted   = "simulation.run.completed"
	EventCareerFitReady = "career_fit.updated"
)

// SimulationRepository is the persistence port for simulations.
type SimulationRepository interface {
	ListSimulations(ctx context.Context, tx db.Tx) ([]domain.Simulation, error)
	GetSimulation(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Simulation, error)
}

// RunRepository is the persistence port for runs, reflections and reports.
type RunRepository interface {
	CreateRun(ctx context.Context, tx db.Tx, run domain.Run) (domain.Run, error)
	GetRun(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Run, error)
	ListRunSteps(ctx context.Context, tx db.Tx, runID uuid.UUID) ([]domain.RunStep, error)
	SubmitStep(ctx context.Context, tx db.Tx, step domain.RunStep) (domain.RunStep, bool, error)
	CompleteRun(ctx context.Context, tx db.Tx, runID uuid.UUID, score int) error
	ListReflectedRuns(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.ReflectedRun, error)
	SaveReflection(ctx context.Context, tx db.Tx, refl domain.Reflection) error
	SaveCareerFit(ctx context.Context, tx db.Tx, userID uuid.UUID, rc domain.CareerFit) error
	GetCareerFit(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.CareerFit, bool, error)
}

// SkillProvider supplies the caller's skill levels (kept for cross-module
// wiring compatibility; the Career Fit Report v1 is rules-based on reflections).
type SkillProvider interface {
	SkillScores(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]float64, error)
}

// EventAppender is the outbox port; it appends inside the caller's transaction.
type EventAppender interface {
	Append(ctx context.Context, tx db.Tx, e events.Event) error
}

// Options wires optional service dependencies.
type Options struct {
	Tx     db.TxRunner
	Events EventAppender
	Clock  clock.Clock
}

// Service implements the sim use cases.
type Service struct {
	tx     db.TxRunner
	sims   SimulationRepository
	runs   RunRepository
	skills SkillProvider
	events EventAppender
	clock  func() time.Time
}

// NewService creates a Service.
func NewService(sims SimulationRepository, runs RunRepository, skills SkillProvider, opts Options) *Service {
	now := time.Now
	if opts.Clock != nil {
		now = opts.Clock.Now
	}
	return &Service{tx: opts.Tx, sims: sims, runs: runs, skills: skills, events: opts.Events, clock: now}
}

// ListSimulations returns published simulations.
func (s *Service) ListSimulations(ctx context.Context) ([]domain.Simulation, error) {
	var out []domain.Simulation
	err := s.withTx(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.sims.ListSimulations(ctx, tx)
		return err
	})
	return out, err
}

// GetSimulation returns one published simulation.
func (s *Service) GetSimulation(ctx context.Context, id uuid.UUID) (domain.Simulation, error) {
	var out domain.Simulation
	err := s.withTx(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.sims.GetSimulation(ctx, tx, id)
		return err
	})
	return out, err
}

// CreateRun starts a run and abandons any previous in-progress run for the same
// simulation (docs/BE/05-domain-rules.md section 5).
func (s *Service) CreateRun(ctx context.Context, userID, simulationID uuid.UUID) (domain.Run, error) {
	var out domain.Run
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		sim, err := s.sims.GetSimulation(ctx, tx, simulationID)
		if err != nil {
			return err
		}
		out, err = s.runs.CreateRun(ctx, tx, domain.Run{
			ID: uuid.New(), UserID: userID, SimulationID: simulationID,
			SimVersion: sim.Version, Status: domain.RunInProgress, StartedAt: s.clock().UTC(),
		})
		return err
	})
	return out, Translate(err)
}

// GetRun returns a run owned by userID.
func (s *Service) GetRun(ctx context.Context, userID, id uuid.UUID) (domain.Run, error) {
	var out domain.Run
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		run, err := s.runs.GetRun(ctx, tx, id)
		if err != nil {
			return err
		}
		if run.UserID != userID {
			return domain.ErrRunNotFound
		}
		out = run
		return nil
	})
	return out, Translate(err)
}

// GetRunSteps returns the steps of a run owned by userID.
func (s *Service) GetRunSteps(ctx context.Context, userID, runID uuid.UUID) ([]domain.RunStep, error) {
	var out []domain.RunStep
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		run, err := s.runs.GetRun(ctx, tx, runID)
		if err != nil {
			return err
		}
		if run.UserID != userID {
			return domain.ErrRunNotFound
		}
		out, err = s.runs.ListRunSteps(ctx, tx, runID)
		return err
	})
	return out, Translate(err)
}

// SubmitStep submits one decision idempotently by stepKey. The server owns the
// script logic: it derives the expected step from the previous decision and
// validates the choice against that step.
func (s *Service) SubmitStep(ctx context.Context, userID, runID uuid.UUID, stepKey, choice string) (domain.RunStep, error) {
	var out domain.RunStep
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		run, err := s.runs.GetRun(ctx, tx, runID)
		if err != nil {
			return err
		}
		if run.UserID != userID {
			return domain.ErrRunNotFound
		}
		steps, err := s.runs.ListRunSteps(ctx, tx, runID)
		if err != nil {
			return err
		}
		for _, existing := range steps {
			if existing.StepKey == stepKey {
				out = existing
				return nil
			}
		}
		if run.Status != domain.RunInProgress {
			return domain.ErrRunNotActive
		}
		sim, err := s.sims.GetSimulation(ctx, tx, run.SimulationID)
		if err != nil {
			return err
		}
		if err := sim.ValidateScript(); err != nil {
			return err
		}
		var lastStep uuid.UUID
		var lastChoice string
		if len(steps) > 0 {
			last := steps[len(steps)-1]
			lastStep, lastChoice = last.StepID, last.Choice
		}
		expected, err := sim.NextStepAfter(lastStep, lastChoice)
		if err != nil {
			return err
		}
		if !hasOption(expected, choice) {
			return domain.ErrInvalidChoice
		}
		result := map[string]any{"accepted": true, "terminal": expected.Terminal}
		// Scripts branch, so the client cannot work out what comes next itself.
		if !expected.Terminal {
			next, err := sim.NextStepAfter(expected.ID, choice)
			if err != nil {
				return err
			}
			result["nextStepId"] = next.ID
		}
		out, created, err := s.runs.SubmitStep(ctx, tx, domain.RunStep{
			ID: uuid.New(), RunID: runID, StepID: expected.ID,
			StepKey: stepKey, Choice: choice, Result: result, CreatedAt: s.clock().UTC(),
		})
		if err != nil {
			return err
		}
		if !created {
			return nil
		}
		if expected.Terminal {
			return s.completeRun(ctx, tx, sim, run, append(steps, out))
		}
		return nil
	})
	return out, Translate(err)
}

// CompleteRun ends a run that reached a terminal step.
func (s *Service) CompleteRun(ctx context.Context, userID, runID uuid.UUID) (domain.Run, error) {
	var out domain.Run
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		run, err := s.runs.GetRun(ctx, tx, runID)
		if err != nil {
			return err
		}
		if run.UserID != userID {
			return domain.ErrRunNotFound
		}
		out = run
		if run.Status == domain.RunCompleted {
			return nil
		}
		if run.Status != domain.RunInProgress {
			return domain.ErrRunNotActive
		}
		steps, err := s.runs.ListRunSteps(ctx, tx, runID)
		if err != nil {
			return err
		}
		if len(steps) == 0 {
			return domain.ErrTerminalNotReached
		}
		sim, err := s.sims.GetSimulation(ctx, tx, run.SimulationID)
		if err != nil {
			return err
		}
		last := steps[len(steps)-1]
		if !sim.IsTerminalStep(last.StepID) {
			return domain.ErrTerminalNotReached
		}
		if err := s.completeRun(ctx, tx, sim, run, steps); err != nil {
			return err
		}
		out, err = s.runs.GetRun(ctx, tx, runID)
		return err
	})
	return out, Translate(err)
}

func (s *Service) completeRun(ctx context.Context, tx db.Tx, sim domain.Simulation, run domain.Run, steps []domain.RunStep) error {
	answered := make(map[uuid.UUID]bool, len(steps))
	for _, st := range steps {
		answered[st.StepID] = true
	}
	score := domain.RunScore(sim, answered)
	if err := s.runs.CompleteRun(ctx, tx, run.ID, score); err != nil {
		return err
	}
	now := s.clock().UTC()
	payload, _ := json.Marshal(map[string]any{
		"runId": run.ID, "simulationId": sim.ID, "trackId": sim.TrackID,
		"situation": sim.Situation, "score": score, "completedAt": now,
	})
	if err := s.appendEvent(ctx, tx, EventRunCompleted, "simulation_run", run.ID, payload); err != nil {
		return err
	}
	_, err := s.recomputeCareerFit(ctx, tx, run.UserID)
	return err
}

// SubmitReflection records the one reflection for a completed run and updates
// the Career Fit Report.
func (s *Service) SubmitReflection(ctx context.Context, userID, runID uuid.UUID, refl domain.Reflection) (domain.Reflection, error) {
	if err := refl.Validate(); err != nil {
		return domain.Reflection{}, Translate(err)
	}
	var out domain.Reflection
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		run, err := s.runs.GetRun(ctx, tx, runID)
		if err != nil {
			return err
		}
		if run.UserID != userID {
			return domain.ErrRunNotFound
		}
		if run.Status != domain.RunCompleted {
			return domain.ErrRunNotCompleted
		}
		refl.RunID = runID
		refl.CreatedAt = s.clock().UTC()
		if err := s.runs.SaveReflection(ctx, tx, refl); err != nil {
			return err
		}
		out = refl
		_, err = s.recomputeCareerFit(ctx, tx, userID)
		return err
	})
	return out, Translate(err)
}

// CareerFit returns the rules-based Career Fit Report. It is not ready until
// the student has at least three completed runs with reflections.
func (s *Service) CareerFit(ctx context.Context, userID uuid.UUID) (domain.CareerFit, error) {
	var out domain.CareerFit
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		runs, err := s.runs.ListReflectedRuns(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = domain.BuildCareerFit(runs)
		if out.Ready {
			if err := s.runs.SaveCareerFit(ctx, tx, userID, out); err != nil {
				return err
			}
		}
		return nil
	})
	return out, Translate(err)
}

func (s *Service) recomputeCareerFit(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.CareerFit, error) {
	runs, err := s.runs.ListReflectedRuns(ctx, tx, userID)
	if err != nil {
		return domain.CareerFit{}, err
	}
	fit := domain.BuildCareerFit(runs)
	if !fit.Ready {
		return fit, nil
	}
	if err := s.runs.SaveCareerFit(ctx, tx, userID, fit); err != nil {
		return domain.CareerFit{}, err
	}
	payload, _ := json.Marshal(map[string]any{
		"studentId": userID, "basedOnRuns": fit.BasedOnRuns, "tracks": fit.Tracks,
		"computedAt": s.clock().UTC(),
	})
	if err := s.appendEvent(ctx, tx, EventCareerFitReady, "student", userID, payload); err != nil {
		return domain.CareerFit{}, err
	}
	return fit, nil
}

// RecentCompletedRun returns the newest completed run for a user, or nil.
func (s *Service) RecentCompletedRun(ctx context.Context, userID uuid.UUID) (*domain.Run, error) {
	var best *domain.Run
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		runs, err := s.runs.ListReflectedRuns(ctx, tx, userID)
		if err != nil {
			return err
		}
		for i := range runs {
			r := runs[i].Run
			if r.CompletedAt == nil {
				continue
			}
			if best == nil || r.CompletedAt.After(*best.CompletedAt) {
				chosen := r
				best = &chosen
			}
		}
		return nil
	})
	return best, Translate(err)
}

func (s *Service) appendEvent(ctx context.Context, tx db.Tx, typ, aggregate string, aggregateID uuid.UUID, payload []byte) error {
	if s.events == nil {
		return nil
	}
	return s.events.Append(ctx, tx, events.Event{
		ID: uuid.New(), Type: typ, Version: 1, OccurredAt: s.clock().UTC(),
		Aggregate: aggregate, AggregateID: aggregateID, AggVersion: 1,
		Data: payload,
	})
}

func (s *Service) withTx(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	if s.tx != nil {
		return s.tx.Run(ctx, fn)
	}
	return fn(ctx, nil)
}

func hasOption(step domain.Step, choice string) bool {
	for _, o := range step.Options {
		if o.ID == choice {
			return true
		}
	}
	return false
}
