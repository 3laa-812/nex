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
	Tx       db.TxRunner
	Store    LearningStore
	Clock    Clock
	Roadmaps RoadmapReader
	Roles    RoleReader
}

// Service holds the learning use cases.
type Service struct {
	tx       db.TxRunner
	store    LearningStore
	clock    Clock
	roadmaps RoadmapReader
	roles    RoleReader
}

// New returns a Service.
func New(deps Deps) *Service {
	return &Service{tx: deps.Tx, store: deps.Store, clock: deps.Clock, roadmaps: deps.Roadmaps, roles: deps.Roles}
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

// computeSkillState computes and persists the caller's per-skill state inside tx.
func (s *Service) computeSkillState(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.SkillState, error) {
	rows, err := s.store.ListTopicProgressByUser(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	roadmapCache := map[uuid.UUID]map[uuid.UUID][]uuid.UUID{}
	getTopicSkills := func(roadmapID, topicID uuid.UUID) []uuid.UUID {
		if _, ok := roadmapCache[roadmapID]; !ok {
			snap, err := s.roadmaps.Roadmap(ctx, roadmapID)
			if err != nil {
				roadmapCache[roadmapID] = map[uuid.UUID][]uuid.UUID{}
				return nil
			}
			m := map[uuid.UUID][]uuid.UUID{}
			for _, st := range snap.Stages {
				for _, t := range st.Topics {
					m[t.ID] = t.SkillIDs
				}
			}
			roadmapCache[roadmapID] = m
		}
		return roadmapCache[roadmapID][topicID]
	}

	type agg struct {
		level int
		conf  float64
	}
	aggregated := map[uuid.UUID]agg{}
	for _, r := range rows {
		skills := getTopicSkills(r.RoadmapID, r.TopicID)
		level, conf := 0, 0.0
		switch r.Status {
		case domain.TopicDone:
			level, conf = 4, 1.0
		case domain.TopicInProgress:
			level, conf = 2, 0.5
		}
		for _, sid := range skills {
			cur := aggregated[sid]
			if level > cur.level {
				cur.level = level
			}
			if conf > cur.conf {
				cur.conf = conf
			}
			aggregated[sid] = cur
		}
	}
	now := s.clock.Now()
	for sid, v := range aggregated {
		if err := s.store.UpsertSkillState(ctx, tx, domain.SkillState{
			UserID:     userID,
			SkillID:    sid,
			Level:      v.level,
			Confidence: v.conf,
			UpdatedAt:  now,
		}); err != nil {
			return nil, err
		}
	}
	return s.store.ListSkillState(ctx, tx, userID)
}

// GetSkillState computes and returns the caller's per-skill state.
func (s *Service) GetSkillState(ctx context.Context, userID uuid.UUID) ([]domain.SkillState, error) {
	var out []domain.SkillState
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		states, err := s.computeSkillState(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = states
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// GetGapReport computes the gap between the caller's skills and a target role.
func (s *Service) GetGapReport(ctx context.Context, userID, roleID uuid.UUID) (domain.GapReport, error) {
	var out domain.GapReport
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		role, err := s.roles.JobRole(ctx, roleID)
		if err != nil {
			return err
		}
		states, err := s.computeSkillState(ctx, tx, userID)
		if err != nil {
			return err
		}
		levelMap := map[uuid.UUID]int{}
		for _, st := range states {
			levelMap[st.SkillID] = st.Level
		}
		items := make([]domain.GapItem, 0, len(role.Skills))
		for _, rs := range role.Skills {
			cur := levelMap[rs.SkillID]
			gap := rs.RequiredLevel - cur
			if gap < 0 {
				gap = 0
			}
			items = append(items, domain.GapItem{
				SkillID:       rs.SkillID,
				RequiredLevel: rs.RequiredLevel,
				CurrentLevel:  cur,
				Gap:           gap,
			})
		}
		out = domain.GapReport{RoleID: roleID, Items: items}
		return nil
	})
	if err != nil {
		return domain.GapReport{}, Translate(err)
	}
	return out, nil
}
