package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/3laa-812/nex/backend/internal/modules/sim/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// ListSimulations implements the port.
func (s *Store) ListSimulations(ctx context.Context, tx db.Tx) ([]domain.Simulation, error) {
	rows, err := s.qtx(tx).ListSimulations(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Simulation, 0, len(rows))
	for _, r := range rows {
		out = append(out, simulationFromRow(r.ID, r.Slug, r.TrackID, r.Title, r.Summary,
			r.Status, r.Version, r.Situation, r.Difficulty, r.DurationMin, r.SkillIds))
	}
	return out, nil
}

// GetSimulation implements the port.
func (s *Store) GetSimulation(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Simulation, error) {
	row, err := s.qtx(tx).GetSimulation(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Simulation{}, domain.ErrSimulationNotFound
	}
	if err != nil {
		return domain.Simulation{}, err
	}
	steps, err := s.qtx(tx).ListSimulationSteps(ctx, id)
	if err != nil {
		return domain.Simulation{}, err
	}
	ds := simulationFromRow(row.ID, row.Slug, row.TrackID, row.Title, row.Summary,
		row.Status, row.Version, row.Situation, row.Difficulty, row.DurationMin, row.SkillIds)
	ds.Steps = make([]domain.Step, 0, len(steps))
	for _, st := range steps {
		ds.Steps = append(ds.Steps, stepFromRow(st.ID, st.SimulationID, st.Position, st.Prompt,
			st.Options, st.SkillWeights, st.Terminal, st.Next))
	}
	return ds, nil
}

func simulationFromRow(id uuid.UUID, slug string, trackID *uuid.UUID, rawTitle, rawSummary json.RawMessage,
	status string, version int32, situation string, difficulty, durationMin int16, skillIDs []uuid.UUID,
) domain.Simulation {
	title := map[string]string{}
	_ = json.Unmarshal(rawTitle, &title)
	summary := map[string]string{}
	_ = json.Unmarshal(rawSummary, &summary)
	var track *uuid.UUID
	if trackID != nil {
		t := *trackID
		track = &t
	}
	return domain.Simulation{
		ID: id, Slug: slug, TrackID: track,
		Title: domain.LocalizedText(title), Summary: domain.LocalizedText(summary),
		Status: status, Version: int(version),
		Situation: situation, Difficulty: int(difficulty),
		DurationMin: int(durationMin), SkillIDs: append([]uuid.UUID{}, skillIDs...),
	}
}

func stepFromRow(id, simulationID uuid.UUID, position int32, rawPrompt, rawOptions, rawWeights json.RawMessage,
	terminal bool, rawNext json.RawMessage,
) domain.Step {
	prompt := map[string]string{}
	_ = json.Unmarshal(rawPrompt, &prompt)
	var options []struct {
		ID    string            `json:"id"`
		Label map[string]string `json:"label"`
	}
	_ = json.Unmarshal(rawOptions, &options)
	opts := make([]domain.Option, 0, len(options))
	for _, o := range options {
		opts = append(opts, domain.Option{ID: o.ID, Label: domain.LocalizedText(o.Label)})
	}
	weightsRaw := map[string]float64{}
	_ = json.Unmarshal(rawWeights, &weightsRaw)
	weights := map[uuid.UUID]float64{}
	for k, v := range weightsRaw {
		if id, err := uuid.Parse(k); err == nil {
			weights[id] = v
		}
	}
	nextRaw := map[string]string{}
	_ = json.Unmarshal(rawNext, &nextRaw)
	next := map[string]uuid.UUID{}
	for key, v := range nextRaw {
		if id, err := uuid.Parse(v); err == nil {
			next[key] = id
		}
	}
	return domain.Step{
		ID: id, SimulationID: simulationID, Position: int(position),
		Prompt: domain.LocalizedText(prompt), Options: opts,
		SkillWeights: weights, Terminal: terminal, Next: next,
	}
}
