package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// CMSMissionRow is a compact CMS summary of a mission across all lifecycle states (D-14).
type CMSMissionRow struct {
	ID         uuid.UUID
	Slug       string
	Status     string
	Version    int
	Difficulty int
}

// CreateCMSMissionInput holds fields for creating a draft mission (D-14).
type CreateCMSMissionInput struct {
	ID         uuid.UUID
	Slug       string
	TrackID    *uuid.UUID
	Title      map[string]string
	Brief      map[string]string
	Kind       string
	Difficulty int
	EstHours   int
	SkillIDs   []uuid.UUID
	RubricID   uuid.UUID
}

// ListCMSMissions lists missions across all CMS states, optionally filtered by status (D-14).
func (s *Store) ListCMSMissions(ctx context.Context, tx db.Tx, status *string) ([]CMSMissionRow, error) {
	query := `SELECT id, slug, status, version, difficulty FROM mission.missions`
	args := []any{}
	if status != nil && *status != "" {
		query += ` WHERE status = $1`
		args = append(args, *status)
	}
	query += ` ORDER BY updated_at DESC, id DESC LIMIT 200`
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("mission: list cms missions: %w", err)
	}
	defer rows.Close()
	var out []CMSMissionRow
	for rows.Next() {
		var r CMSMissionRow
		if err := rows.Scan(&r.ID, &r.Slug, &r.Status, &r.Version, &r.Difficulty); err != nil {
			return nil, fmt.Errorf("mission: scan cms mission: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// CreateCMSMission inserts a new draft mission (D-14).
func (s *Store) CreateCMSMission(ctx context.Context, tx db.Tx, in CreateCMSMissionInput) (CMSMissionRow, error) {
	titleRaw, _ := json.Marshal(in.Title)
	briefRaw, _ := json.Marshal(in.Brief)
	skills := in.SkillIDs
	if skills == nil {
		skills = []uuid.UUID{}
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO mission.missions
			(id, slug, track_id, title, brief, kind, team_min, team_max, difficulty, est_hours, skill_ids, rubric_id, deliverables, source, status, version)
		VALUES ($1, $2, $3, $4, $5, $6, 1, CASE WHEN $6 = 'team' THEN 4 ELSE 1 END, $7, $8, $9, $10, '[]'::jsonb, 'internal', 'draft', 1)
	`, in.ID, in.Slug, in.TrackID, titleRaw, briefRaw, in.Kind, in.Difficulty, in.EstHours, skills, in.RubricID)
	if err != nil {
		return CMSMissionRow{}, fmt.Errorf("mission: create cms mission: %w", err)
	}
	return CMSMissionRow{ID: in.ID, Slug: in.Slug, Status: "draft", Version: 1, Difficulty: in.Difficulty}, nil
}

// PublishCMSMission transitions a mission to published and appends mission.published
// in the same transaction (D-14, D-44).
func (s *Store) PublishCMSMission(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	var version int
	tag, err := tx.Exec(ctx, `
		UPDATE mission.missions
		SET status = 'published', version = version + CASE WHEN status = 'published' THEN 1 ELSE 0 END, updated_at = now()
		WHERE id = $1
	`, id)
	if err != nil {
		return false, fmt.Errorf("mission: publish cms mission: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if err := tx.QueryRow(ctx, `SELECT version FROM mission.missions WHERE id = $1`, id).Scan(&version); err != nil {
		return false, err
	}
	data, _ := json.Marshal(map[string]any{"missionId": id, "version": version})
	_, err = tx.Exec(ctx, `
		INSERT INTO platform.outbox (id, type, version, occurred_at, aggregate, aggregate_id, agg_version, data)
		VALUES ($1, 'mission.published', 1, $2, 'mission', $3, $4, $5)
	`, uuid.New(), time.Now().UTC(), id, version, data)
	if err != nil {
		return false, fmt.Errorf("mission: emit mission.published: %w", err)
	}
	return true, nil
}

// ArchiveCMSMission transitions a mission to archived (D-14).
func (s *Store) ArchiveCMSMission(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE mission.missions
		SET status = 'archived', updated_at = now()
		WHERE id = $1
	`, id)
	if err != nil {
		return false, fmt.Errorf("mission: archive cms mission: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}
