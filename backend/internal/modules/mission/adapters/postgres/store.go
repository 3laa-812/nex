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
		out = append(out, toMission(row))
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
	return toMission(row), nil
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

func toMission(r missiondb.MissionMission) domain.Mission {
	var title, brief domain.LocalizedText
	_ = json.Unmarshal(r.Title, &title)
	_ = json.Unmarshal(r.Brief, &brief)
	var deliverables []domain.Deliverable
	_ = json.Unmarshal(r.Deliverables, &deliverables)
	return domain.Mission{
		ID:           r.ID,
		Slug:         r.Slug,
		TrackID:      r.TrackID,
		Title:        title,
		Brief:        brief,
		Kind:         domain.Kind(r.Kind),
		TeamMin:      int(r.TeamMin),
		TeamMax:      int(r.TeamMax),
		Difficulty:   int(r.Difficulty),
		EstHours:     int(r.EstHours),
		SkillIDs:     r.SkillIds,
		RubricID:     r.RubricID,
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
