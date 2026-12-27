// Package postgres is the mission persistence adapter.
package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	missiondb "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
)

// Store implements the mission app repository.
type Store struct {
	pool *pgxpool.Pool
	q    *missiondb.Queries
}

// NewStore creates a Store.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: missiondb.New(pool)}
}

// ListPublished implements the app port.
func (s *Store) ListPublished(ctx context.Context, trackID, skillID *uuid.UUID, afterDifficulty int16, afterID uuid.UUID, limit int32) ([]domain.Mission, error) {
	rows, err := s.q.ListPublishedMissions(ctx, missiondb.ListPublishedMissionsParams{
		TrackID:         trackID,
		SkillID:         skillID,
		AfterDifficulty: afterDifficulty,
		AfterID:         afterID,
		Limit:           limit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Mission, 0, len(rows))
	for _, row := range rows {
		out = append(out, toMissionFromFields(row.ID, row.Slug, row.TrackID, row.Title, row.Brief, row.Kind, row.TeamMin, row.TeamMax, row.Difficulty, row.EstHours, row.SkillIds, row.RubricID, row.Deliverables))
	}
	return out, nil
}

// GetPublished implements the app port.
func (s *Store) GetPublished(ctx context.Context, id uuid.UUID) (domain.Mission, error) {
	row, err := s.q.GetPublishedMission(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Mission{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Mission{}, err
	}
	return toMissionFromFields(row.ID, row.Slug, row.TrackID, row.Title, row.Brief, row.Kind, row.TeamMin, row.TeamMax, row.Difficulty, row.EstHours, row.SkillIds, row.RubricID, row.Deliverables), nil
}

// Enroll implements the app port.
func (s *Store) Enroll(ctx context.Context, missionID, studentID uuid.UUID) (domain.Enrollment, error) {
	row, err := s.q.Enroll(ctx, missiondb.EnrollParams{
		ID:        uuid.New(),
		MissionID: missionID,
		StudentID: studentID,
	})
	if err != nil {
		return domain.Enrollment{}, err
	}
	return toEnrollment(row), nil
}

func toMissionFromFields(id uuid.UUID, slug string, trackID *uuid.UUID, titleRaw, briefRaw []byte, kind string, teamMin, teamMax, difficulty, estHours int16, skillIDs []uuid.UUID, rubricID uuid.UUID, deliverablesRaw []byte) domain.Mission {
	var title, brief domain.LocalizedText
	_ = json.Unmarshal(titleRaw, &title)
	_ = json.Unmarshal(briefRaw, &brief)
	var deliverables []domain.Deliverable
	_ = json.Unmarshal(deliverablesRaw, &deliverables)
	return domain.Mission{
		ID:           id,
		Slug:         slug,
		TrackID:      trackID,
		Title:        title,
		Brief:        brief,
		Kind:         domain.Kind(kind),
		TeamMin:      int(teamMin),
		TeamMax:      int(teamMax),
		Difficulty:   int(difficulty),
		EstHours:     int(estHours),
		SkillIDs:     skillIDs,
		RubricID:     rubricID,
		Deliverables: deliverables,
	}
}

func toEnrollment(r missiondb.MissionEnrollment) domain.Enrollment {
	return domain.Enrollment{
		ID:        r.ID,
		MissionID: r.MissionID,
		StudentID: r.StudentID,
		TeamID:    r.TeamID,
		State:     r.State,
		CreatedAt: r.CreatedAt,
	}
}
