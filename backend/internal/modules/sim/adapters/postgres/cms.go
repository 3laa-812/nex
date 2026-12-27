package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// CMSSimulationRow is a compact CMS summary of a simulation across all states (D-14).
type CMSSimulationRow struct {
	ID      uuid.UUID
	Slug    string
	Status  string
	Version int
}

// CreateCMSSimulationInput holds fields for creating a draft simulation (D-14).
type CreateCMSSimulationInput struct {
	ID      uuid.UUID
	Slug    string
	TrackID *uuid.UUID
	Title   map[string]string
	Summary map[string]string
}

// ListCMSSimulations lists simulations across all CMS states (D-14).
func (s *Store) ListCMSSimulations(ctx context.Context, tx db.Tx, status *string) ([]CMSSimulationRow, error) {
	query := `SELECT id, slug, status, version FROM sim.simulations`
	args := []any{}
	if status != nil && *status != "" {
		query += ` WHERE status = $1`
		args = append(args, *status)
	}
	query += ` ORDER BY updated_at DESC, id DESC LIMIT 200`
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("sim: list cms simulations: %w", err)
	}
	defer rows.Close()
	var out []CMSSimulationRow
	for rows.Next() {
		var r CMSSimulationRow
		if err := rows.Scan(&r.ID, &r.Slug, &r.Status, &r.Version); err != nil {
			return nil, fmt.Errorf("sim: scan cms simulation: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// CreateCMSSimulation inserts a new draft simulation (D-14).
func (s *Store) CreateCMSSimulation(ctx context.Context, tx db.Tx, in CreateCMSSimulationInput) (CMSSimulationRow, error) {
	titleRaw, _ := json.Marshal(in.Title)
	summaryRaw, _ := json.Marshal(in.Summary)
	_, err := tx.Exec(ctx, `
		INSERT INTO sim.simulations (id, slug, track_id, title, summary, status, version)
		VALUES ($1, $2, $3, $4, $5, 'draft', 1)
	`, in.ID, in.Slug, in.TrackID, titleRaw, summaryRaw)
	if err != nil {
		return CMSSimulationRow{}, fmt.Errorf("sim: create cms simulation: %w", err)
	}
	return CMSSimulationRow{ID: in.ID, Slug: in.Slug, Status: "draft", Version: 1}, nil
}

// SetCMSSimulationStatus transitions a simulation to published or archived (D-14, D-44).
func (s *Store) SetCMSSimulationStatus(ctx context.Context, tx db.Tx, id uuid.UUID, status string) (bool, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE sim.simulations
		SET status = $2,
		    version = version + CASE WHEN $2 = 'published' AND status = 'published' THEN 1 ELSE 0 END,
		    updated_at = now()
		WHERE id = $1
	`, id, status)
	if err != nil {
		return false, fmt.Errorf("sim: set cms status: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}
