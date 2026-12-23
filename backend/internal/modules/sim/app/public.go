// Package app is the sim use cases.
package app

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/sim/domain"
)

// SimulationRepository is the persistence port for simulations.
type SimulationRepository interface {
	ListSimulations(ctx context.Context) ([]domain.Simulation, error)
	GetSimulation(ctx context.Context, id uuid.UUID) (domain.Simulation, error)
}

// RunRepository is the persistence port for runs.
type RunRepository interface {
	CreateRun(ctx context.Context, userID, simulationID uuid.UUID) (domain.Run, error)
	GetRun(ctx context.Context, id uuid.UUID) (domain.Run, error)
	ListRunSteps(ctx context.Context, runID uuid.UUID) ([]domain.RunStep, error)
	SubmitStep(ctx context.Context, runID, stepID uuid.UUID, clientStepID, choice string) (domain.RunStep, error)
	CompleteRun(ctx context.Context, runID uuid.UUID, score int) error
	ListCompletedRuns(ctx context.Context, userID uuid.UUID) ([]domain.Run, error)
}

// SkillProvider supplies the caller's skill levels for career fit.
type SkillProvider interface {
	SkillScores(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]float64, error)
}

// Service implements the sim use cases.
type Service struct {
	sims   SimulationRepository
	runs   RunRepository
	skills SkillProvider
}

// NewService creates a Service.
func NewService(sims SimulationRepository, runs RunRepository, skills SkillProvider) *Service {
	return &Service{sims: sims, runs: runs, skills: skills}
}

// ListSimulations returns published simulations.
func (s *Service) ListSimulations(ctx context.Context) ([]domain.Simulation, error) {
	return s.sims.ListSimulations(ctx)
}

// GetSimulation returns one simulation.
func (s *Service) GetSimulation(ctx context.Context, id uuid.UUID) (domain.Simulation, error) {
	return s.sims.GetSimulation(ctx, id)
}

// CreateRun starts a run.
func (s *Service) CreateRun(ctx context.Context, userID, simulationID uuid.UUID) (domain.Run, error) {
	if _, err := s.sims.GetSimulation(ctx, simulationID); err != nil {
		return domain.Run{}, err
	}
	return s.runs.CreateRun(ctx, userID, simulationID)
}

// GetRun returns a run.
func (s *Service) GetRun(ctx context.Context, id uuid.UUID) (domain.Run, error) {
	return s.runs.GetRun(ctx, id)
}

// GetRunSteps returns run steps.
func (s *Service) GetRunSteps(ctx context.Context, runID uuid.UUID) ([]domain.RunStep, error) {
	if _, err := s.runs.GetRun(ctx, runID); err != nil {
		return nil, err
	}
	return s.runs.ListRunSteps(ctx, runID)
}

// SubmitStep submits a step choice idempotently.
func (s *Service) SubmitStep(ctx context.Context, runID uuid.UUID, clientStepID, choice string) (domain.RunStep, error) {
	run, err := s.runs.GetRun(ctx, runID)
	if err != nil {
		return domain.RunStep{}, err
	}
	sim, err := s.sims.GetSimulation(ctx, run.SimulationID)
	if err != nil {
		return domain.RunStep{}, err
	}
	var stepID uuid.UUID
	found := false
	for _, st := range sim.Steps {
		// match by clientStepID? We don't have step id from client. Use position?
		_ = st
	}
	// For idempotency, find existing by clientStepID
	steps, _ := s.runs.ListRunSteps(ctx, runID)
	for _, rs := range steps {
		if rs.ClientStepID == clientStepID {
			return rs, nil
		}
	}
	// need step id; if choice references a step? We accept clientStepID as step id too
	parsed, err := uuid.Parse(clientStepID)
	if err == nil {
		stepID = parsed
		found = true
	}
	if !found {
		// fallback: first step not yet answered
		answered := map[uuid.UUID]bool{}
		for _, rs := range steps {
			answered[rs.StepID] = true
		}
		for _, st := range sim.Steps {
			if !answered[st.ID] {
				stepID = st.ID
				found = true
				break
			}
		}
	}
	if !found {
		return domain.RunStep{}, domain.ErrStepNotFound
	}
	// validate choice against step options
	var step *domain.Step
	for i := range sim.Steps {
		if sim.Steps[i].ID == stepID {
			step = &sim.Steps[i]
			break
		}
	}
	if step == nil {
		return domain.RunStep{}, domain.ErrStepNotFound
	}
	if choice != "" {
		ok := false
		for _, opt := range step.Options {
			if opt.ID == choice {
				ok = true
				break
			}
		}
		if !ok {
			return domain.RunStep{}, errors.New("invalid choice")
		}
	}
	rs, err := s.runs.SubmitStep(ctx, runID, stepID, clientStepID, choice)
	if err != nil {
		return domain.RunStep{}, err
	}
	// auto-complete when all steps answered
	steps, _ = s.runs.ListRunSteps(ctx, runID)
	answered := map[uuid.UUID]bool{}
	for _, r := range steps {
		answered[r.StepID] = true
	}
	if len(sim.Steps) > 0 && len(answered) >= len(sim.Steps) {
		_ = s.runs.CompleteRun(ctx, runID, len(answered))
	}
	return rs, nil
}

// RecentCompletedRun returns the newest completed run for a user, or nil.
func (s *Service) RecentCompletedRun(ctx context.Context, userID uuid.UUID) (*domain.Run, error) {
	runs, err := s.runs.ListCompletedRuns(ctx, userID)
	if err != nil {
		return nil, err
	}
	var best *domain.Run
	for i := range runs {
		r := runs[i]
		if r.CompletedAt == nil {
			continue
		}
		if best == nil || r.CompletedAt.After(*best.CompletedAt) {
			chosen := r
			best = &chosen
		}
	}
	return best, nil
}

// CareerFit computes a projection.
func (s *Service) CareerFit(ctx context.Context, userID uuid.UUID) (domain.CareerFit, error) {
	runs, err := s.runs.ListCompletedRuns(ctx, userID)
	if err != nil {
		return domain.CareerFit{}, err
	}
	skillScores := map[uuid.UUID]float64{}
	if s.skills != nil {
		if sc, err := s.skills.SkillScores(ctx, userID); err == nil {
			skillScores = sc
		}
	}
	scores := map[uuid.UUID]float64{}
	for _, r := range runs {
		sim, err := s.sims.GetSimulation(ctx, r.SimulationID)
		if err != nil {
			continue
		}
		steps, err := s.runs.ListRunSteps(ctx, r.ID)
		if err != nil {
			continue
		}
		for _, rs := range steps {
			var step *domain.Step
			for i := range sim.Steps {
				if sim.Steps[i].ID == rs.StepID {
					step = &sim.Steps[i]
					break
				}
			}
			if step == nil {
				continue
			}
			weight := 1.0
			if w, ok := step.SkillWeights[uuid.Nil]; ok {
				_ = w
			}
			// apply skill weights (all skills) scaled by 1
			for skillID, w := range step.SkillWeights {
				mult := 1.0
				if sc, ok := skillScores[skillID]; ok {
					mult += sc
				}
				scores[skillID] += w * mult
			}
			_ = rs
			_ = weight
		}
	}
	items := make([]domain.CareerFitItem, 0, len(scores))
	for sid, sc := range scores {
		items = append(items, domain.CareerFitItem{SkillID: sid, Score: sc})
	}
	return domain.CareerFit{Items: items}, nil
}
