package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Deps holds the learning dependencies.
type Deps struct {
	Tx    db.TxRunner
	Store LearningStore
	Clock Clock
}

// Service holds the learning use cases.
type Service struct {
	tx    db.TxRunner
	store LearningStore
	clock Clock
}

// New returns a Service.
func New(deps Deps) *Service {
	return &Service{tx: deps.Tx, store: deps.Store, clock: deps.Clock}
}

// GetRoadmapProgress implements the use case.
func (s *Service) GetRoadmapProgress(ctx context.Context, userID, roadmapID uuid.UUID) ([]domain.TopicProgress, error) {
	var out []domain.TopicProgress
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		v, err := s.store.ListTopicProgressByRoadmap(ctx, tx, userID, roadmapID)
		if err != nil {
			return err
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// UpdateTopicProgress implements the use case.
func (s *Service) UpdateTopicProgress(ctx context.Context, userID, roadmapID, topicID uuid.UUID, status domain.TopicStatus, note string, expectedVersion int) (domain.TopicProgress, error) {
	if !status.Valid() {
		return domain.TopicProgress{}, apperr.Wrap(apperr.KindValidation, "status_invalid", "unknown status", nil)
	}
	var out domain.TopicProgress
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		existing, err := s.store.GetTopicProgress(ctx, tx, userID, roadmapID, topicID)
		if err != nil {
			// not found -> insert
			p := domain.TopicProgress{
				UserID:    userID,
				RoadmapID: roadmapID,
				TopicID:   topicID,
				Status:    status,
				Note:      note,
				Version:   1,
				UpdatedAt: s.clock.Now(),
			}
			created, err := s.store.InsertTopicProgress(ctx, tx, p)
			if err != nil {
				return err
			}
			out = created
			// record activity if done
			if status == domain.TopicDone {
				if err := s.store.RecordActivity(ctx, tx, userID, s.clock.Now().UTC().Truncate(24*time.Hour), 1); err != nil {
					return err
				}
			}
			return nil
		}
		// existing
		if expectedVersion < 1 || expectedVersion != existing.Version {
			return domain.ErrVersionConflict
		}
		updated, err := s.store.UpdateTopicProgress(ctx, tx, domain.TopicProgress{
			UserID:    userID,
			RoadmapID: roadmapID,
			TopicID:   topicID,
			Status:    status,
			Note:      note,
		}, expectedVersion)
		if err != nil {
			return err
		}
		out = updated
		if status == domain.TopicDone && existing.Status != domain.TopicDone {
			if err := s.store.RecordActivity(ctx, tx, userID, s.clock.Now().UTC().Truncate(24*time.Hour), 1); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.TopicProgress{}, Translate(err)
	}
	return out, nil
}

// GetActivity implements the use case.
func (s *Service) GetActivity(ctx context.Context, userID uuid.UUID, days int) ([]domain.ActivityDay, error) {
	if days <= 0 {
		days = 30
	}
	since := s.clock.Now().UTC().AddDate(0, 0, -days).Truncate(24 * time.Hour)
	var out []domain.ActivityDay
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		v, err := s.store.ListActivityDays(ctx, tx, userID, since)
		if err != nil {
			return err
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// AdvisorRecommendations implements the use case.
func (s *Service) AdvisorRecommendations(_ context.Context, _ domain.AdvisorRequest) ([]domain.AdvisorRecommendation, error) {
	// Rules-based placeholder: returns no recommendations until catalog
	// integration lands. Keeps the endpoint stable.
	return []domain.AdvisorRecommendation{}, nil
}
