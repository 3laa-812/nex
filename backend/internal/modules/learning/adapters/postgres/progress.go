// Package postgres implements the learning module repositories.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	learningdb "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Progress is the learning repository.
type Progress struct{}

// GetTopicProgress implements the learning store.
func (Progress) GetTopicProgress(ctx context.Context, tx db.Tx, userID, roadmapID, topicID uuid.UUID) (domain.TopicProgress, error) {
	row, err := learningdb.New(tx).GetTopicProgress(ctx, learningdb.GetTopicProgressParams{
		UserID:    userID,
		RoadmapID: roadmapID,
		TopicID:   topicID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TopicProgress{}, domain.ErrProgressNotFound
	}
	if err != nil {
		return domain.TopicProgress{}, err
	}
	return domain.TopicProgress{
		UserID:    row.UserID,
		RoadmapID: row.RoadmapID,
		TopicID:   row.TopicID,
		Status:    domain.TopicStatus(row.Status),
		Note:      row.Note,
		Version:   int(row.Version),
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// ListTopicProgressByRoadmap implements the learning store.
func (Progress) ListTopicProgressByRoadmap(ctx context.Context, tx db.Tx, userID, roadmapID uuid.UUID) ([]domain.TopicProgress, error) {
	rows, err := learningdb.New(tx).ListTopicProgressByRoadmap(ctx, learningdb.ListTopicProgressByRoadmapParams{
		UserID:    userID,
		RoadmapID: roadmapID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.TopicProgress, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.TopicProgress{
			UserID:    row.UserID,
			RoadmapID: row.RoadmapID,
			TopicID:   row.TopicID,
			Status:    domain.TopicStatus(row.Status),
			Note:      row.Note,
			Version:   int(row.Version),
			UpdatedAt: row.UpdatedAt,
		})
	}
	return out, nil
}

// InsertTopicProgress implements the learning store.
func (Progress) InsertTopicProgress(ctx context.Context, tx db.Tx, p domain.TopicProgress) (domain.TopicProgress, error) {
	row, err := learningdb.New(tx).InsertTopicProgress(ctx, learningdb.InsertTopicProgressParams{
		UserID:    p.UserID,
		RoadmapID: p.RoadmapID,
		TopicID:   p.TopicID,
		Status:    string(p.Status),
		Note:      p.Note,
	})
	if err != nil {
		return domain.TopicProgress{}, err
	}
	return domain.TopicProgress{
		UserID:    row.UserID,
		RoadmapID: row.RoadmapID,
		TopicID:   row.TopicID,
		Status:    domain.TopicStatus(row.Status),
		Note:      row.Note,
		Version:   int(row.Version),
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// UpdateTopicProgress implements the learning store.
func (Progress) UpdateTopicProgress(ctx context.Context, tx db.Tx, p domain.TopicProgress, expectedVersion int) (domain.TopicProgress, error) {
	row, err := learningdb.New(tx).UpdateTopicProgress(ctx, learningdb.UpdateTopicProgressParams{
		UserID:    p.UserID,
		RoadmapID: p.RoadmapID,
		TopicID:   p.TopicID,
		Version:   int32(expectedVersion), // #nosec G115 -- version is small
		Status:    string(p.Status),
		Note:      p.Note,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TopicProgress{}, domain.ErrVersionConflict
	}
	if err != nil {
		return domain.TopicProgress{}, err
	}
	return domain.TopicProgress{
		UserID:    row.UserID,
		RoadmapID: row.RoadmapID,
		TopicID:   row.TopicID,
		Status:    domain.TopicStatus(row.Status),
		Note:      row.Note,
		Version:   int(row.Version),
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// RecordActivity implements the learning store.
func (Progress) RecordActivity(ctx context.Context, tx db.Tx, userID uuid.UUID, day time.Time, count int) error {
	return learningdb.New(tx).RecordActivityDay(ctx, learningdb.RecordActivityDayParams{
		UserID: userID,
		Day:    day,
		Count:  int32(count), // #nosec G115 -- count is small
	})
}

// ListActivityDays implements the learning store.
func (Progress) ListActivityDays(ctx context.Context, tx db.Tx, userID uuid.UUID, since time.Time) ([]domain.ActivityDay, error) {
	rows, err := learningdb.New(tx).ListActivityDays(ctx, learningdb.ListActivityDaysParams{
		UserID: userID,
		Day:    since,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.ActivityDay, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.ActivityDay{
			UserID: row.UserID,
			Day:    row.Day,
			Count:  int(row.Count),
		})
	}
	return out, nil
}

// ListTopicProgressByUser implements the learning store.
func (Progress) ListTopicProgressByUser(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.TopicProgress, error) {
	rows, err := learningdb.New(tx).ListTopicProgressByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.TopicProgress, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.TopicProgress{
			UserID:    row.UserID,
			RoadmapID: row.RoadmapID,
			TopicID:   row.TopicID,
			Status:    domain.TopicStatus(row.Status),
			Note:      row.Note,
			Version:   int(row.Version),
			UpdatedAt: row.UpdatedAt,
		})
	}
	return out, nil
}

// UpsertSkillState implements the learning store.
func (Progress) UpsertSkillState(ctx context.Context, tx db.Tx, s domain.SkillState) error {
	return learningdb.New(tx).UpsertSkillState(ctx, learningdb.UpsertSkillStateParams{
		UserID:     s.UserID,
		SkillID:    s.SkillID,
		Level:      int16(s.Level), // #nosec G115 -- level small
		Confidence: s.Confidence,
	})
}

// ListSkillState implements the learning store.
func (Progress) ListSkillState(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.SkillState, error) {
	rows, err := learningdb.New(tx).ListSkillState(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.SkillState, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.SkillState{
			UserID:     row.UserID,
			SkillID:    row.SkillID,
			Level:      int(row.Level),
			Confidence: row.Confidence,
			UpdatedAt:  row.UpdatedAt,
		})
	}
	return out, nil
}
