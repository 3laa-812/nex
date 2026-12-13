package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	simdb "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/sim/domain"
)

// ListSimulations implements the port.
func (s *Store) ListSimulations(ctx context.Context) ([]domain.Simulation, error) {
	rows, err := s.q.ListSimulations(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Simulation, 0, len(rows))
	for _, r := range rows {
		out = append(out, toSimulation(r, nil))
	}
	return out, nil
}

// GetSimulation implements the port.
func (s *Store) GetSimulation(ctx context.Context, id uuid.UUID) (domain.Simulation, error) {
	row, err := s.q.GetSimulation(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Simulation{}, domain.ErrSimulationNotFound
	}
	if err != nil {
		return domain.Simulation{}, err
	}
	steps, err := s.q.ListSimulationSteps(ctx, id)
	if err != nil {
		return domain.Simulation{}, err
	}
	ds := toSimulation(row, nil)
	ds.Steps = make([]domain.Step, 0, len(steps))
	for _, st := range steps {
		ds.Steps = append(ds.Steps, toStep(st))
	}
	return ds, nil
}

func toSimulation(r simdb.SimSimulation, _ []simdb.SimSimulationStep) domain.Simulation {
	title := map[string]string{}
	_ = json.Unmarshal(r.Title, &title)
	summary := map[string]string{}
	_ = json.Unmarshal(r.Summary, &summary)
	var trackID *uuid.UUID
	if r.TrackID != nil {
		t := *r.TrackID
		trackID = &t
	}
	return domain.Simulation{
		ID:      r.ID,
		Slug:    r.Slug,
		TrackID: trackID,
		Title:   domain.LocalizedText(title),
		Summary: domain.LocalizedText(summary),
		Status:  r.Status,
		Version: int(r.Version),
	}
}

func toStep(r simdb.SimSimulationStep) domain.Step {
	prompt := map[string]string{}
	_ = json.Unmarshal(r.Prompt, &prompt)
	var options []struct {
		ID    string            `json:"id"`
		Label map[string]string `json:"label"`
	}
	_ = json.Unmarshal(r.Options, &options)
	opts := make([]domain.Option, 0, len(options))
	for _, o := range options {
		opts = append(opts, domain.Option{ID: o.ID, Label: domain.LocalizedText(o.Label)})
	}
	weightsRaw := map[string]float64{}
	_ = json.Unmarshal(r.SkillWeights, &weightsRaw)
	weights := map[uuid.UUID]float64{}
	for k, v := range weightsRaw {
		if id, err := uuid.Parse(k); err == nil {
			weights[id] = v
		}
	}
	return domain.Step{
		ID:           r.ID,
		SimulationID: r.SimulationID,
		Position:     int(r.Position),
		Prompt:       domain.LocalizedText(prompt),
		Options:      opts,
		SkillWeights: weights,
	}
}
