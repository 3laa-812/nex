package app

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// StartRoadmap starts a published roadmap for the caller. A repeat request
// returns the active roadmap (idempotent by the active unique index).
func (s *Service) StartRoadmap(ctx context.Context, userID, roadmapID uuid.UUID, targetDate *time.Time) (domain.StudentRoadmap, error) {
	if roadmapID == uuid.Nil {
		return domain.StudentRoadmap{}, apperr.BadRequest("roadmapId is required")
	}
	version := 1
	if s.roadmaps != nil {
		if v, err := s.roadmaps.PublishedVersion(ctx, roadmapID); err == nil && v > 0 {
			version = v
		}
	}
	var out domain.StudentRoadmap
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		rm, _, err := s.store.InsertStudentRoadmap(ctx, tx, domain.StudentRoadmap{
			ID: uuid.New(), UserID: userID, RoadmapID: roadmapID,
			RoadmapVersion: version, TargetDate: targetDate, CreatedAt: s.clock.Now(),
		})
		if err != nil {
			return err
		}
		out = rm
		return nil
	})
	return out, Translate(err)
}

// ListStudentRoadmaps returns the roadmaps the caller started.
func (s *Service) ListStudentRoadmaps(ctx context.Context, userID uuid.UUID) ([]domain.StudentRoadmap, error) {
	var out []domain.StudentRoadmap
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		v, err := s.store.ListStudentRoadmaps(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = v
		return nil
	})
	return out, Translate(err)
}

// GetStudentRoadmap returns one started roadmap with per-topic progress.
func (s *Service) GetStudentRoadmap(ctx context.Context, userID, roadmapID uuid.UUID) (domain.StudentRoadmap, []domain.TopicProgress, error) {
	var rm domain.StudentRoadmap
	var progress []domain.TopicProgress
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		rm, err = s.store.GetStudentRoadmap(ctx, tx, userID, roadmapID)
		if err != nil {
			return err
		}
		progress, err = s.store.ListTopicProgressByRoadmap(ctx, tx, userID, roadmapID)
		return err
	})
	return rm, progress, Translate(err)
}

// AppendTopicNote appends an idempotent note to a topic. Notes are append-only
// and keyed by clientId so offline replays never overwrite or duplicate.
func (s *Service) AppendTopicNote(ctx context.Context, userID, topicID, clientID uuid.UUID, body string) (domain.TopicNote, error) {
	if topicID == uuid.Nil || clientID == uuid.Nil {
		return domain.TopicNote{}, apperr.BadRequest("topicId and clientId are required")
	}
	if strings.TrimSpace(body) == "" {
		return domain.TopicNote{}, apperr.BadRequest("body is required")
	}
	var out domain.TopicNote
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if existing, err := s.store.GetTopicNoteByClient(ctx, tx, userID, clientID); err == nil {
			out = existing
			return nil
		}
		note, _, err := s.store.InsertTopicNote(ctx, tx, domain.TopicNote{
			ID: uuid.New(), UserID: userID, TopicID: topicID,
			Body: body, ClientID: clientID, CreatedAt: s.clock.Now(),
		})
		if err != nil {
			return err
		}
		out = note
		return nil
	})
	return out, Translate(err)
}

// GetStreak computes and stores the streak projection from activity days.
func (s *Service) GetStreak(ctx context.Context, userID uuid.UUID) (domain.Streak, error) {
	var out domain.Streak
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.computeAndStoreStreak(ctx, tx, userID)
		return err
	})
	return out, Translate(err)
}

// RecomputeStreaks refreshes every student's streak projection. It backs the
// hourly learning.streak.rollover job.
func (s *Service) RecomputeStreaks(ctx context.Context) (int, error) {
	count := 0
	var users []uuid.UUID
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		users, err = s.store.ListActivityUserIDs(ctx, tx)
		return err
	})
	if err != nil {
		return 0, Translate(err)
	}
	for _, userID := range users {
		err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			_, err := s.computeAndStoreStreak(ctx, tx, userID)
			return err
		})
		if err != nil {
			return count, Translate(err)
		}
		count++
	}
	return count, nil
}

func (s *Service) computeAndStoreStreak(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.Streak, error) {
	days, err := s.store.ListActivityDays(ctx, tx, userID, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		return domain.Streak{}, err
	}
	active := make([]time.Time, 0, len(days))
	for _, d := range days {
		if d.Count > 0 {
			active = append(active, d.Day)
		}
	}
	now := s.clock.Now()
	loc := s.userLocation(ctx, userID)
	localNow := now.In(loc)
	now = time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, time.UTC)
	storedFreezes := domain.MaxStreakFreezes
	var resetAt *time.Time
	if prev, ok, err := s.store.GetStreakState(ctx, tx, userID); err == nil && ok {
		storedFreezes = prev.FreezesLeft
		if prev.ResetAt != nil {
			t := *prev.ResetAt
			resetAt = &t
		}
	}
	streak := domain.ComputeStreak(active, now, storedFreezes, resetAt)
	if err := s.store.UpsertStreakState(ctx, tx, userID, streak, domain.ResetDay(now)); err != nil {
		return domain.Streak{}, err
	}
	return streak, nil
}

// persistAdvisorAnswers stores the latest advisor answers for the student.
func (s *Service) persistAdvisorAnswers(ctx context.Context, userID uuid.UUID, req domain.AdvisorRequest) {
	payload, err := json.Marshal(req)
	if err != nil {
		return
	}
	_ = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return s.store.UpsertAdvisorAnswers(ctx, tx, userID, payload)
	})
}
