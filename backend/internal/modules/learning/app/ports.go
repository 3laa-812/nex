package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// LearningStore is the persistence port.
type LearningStore interface {
	GetTopicProgress(ctx context.Context, tx db.Tx, userID, roadmapID, topicID uuid.UUID) (domain.TopicProgress, error)
	ListTopicProgressByRoadmap(ctx context.Context, tx db.Tx, userID, roadmapID uuid.UUID) ([]domain.TopicProgress, error)
	ListTopicProgressByUser(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.TopicProgress, error)
	InsertTopicProgress(ctx context.Context, tx db.Tx, p domain.TopicProgress) (domain.TopicProgress, error)
	UpdateTopicProgress(ctx context.Context, tx db.Tx, p domain.TopicProgress, expectedVersion int) (domain.TopicProgress, error)
	RecordActivity(ctx context.Context, tx db.Tx, userID uuid.UUID, day time.Time, count int) error
	ListActivityDays(ctx context.Context, tx db.Tx, userID uuid.UUID, since time.Time) ([]domain.ActivityDay, error)
	UpsertSkillState(ctx context.Context, tx db.Tx, s domain.SkillState) error
	ListSkillState(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.SkillState, error)
	ListUserIDsByRoadmap(ctx context.Context, tx db.Tx, roadmapID uuid.UUID) ([]uuid.UUID, error)
	GetGapReport(ctx context.Context, tx db.Tx, userID, roleID uuid.UUID) (domain.GapReport, bool, error)
	LatestGapReport(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.GapReport, bool, error)
	UpsertGapReport(ctx context.Context, tx db.Tx, studentID uuid.UUID, report domain.GapReport, computedAt time.Time) error
}

// Clock is the time source.
type Clock interface {
	Now() time.Time
}

// IDGenerator mints UUIDs.
type IDGenerator interface {
	New() uuid.UUID
}

// RoadmapReader reads topic skill ids from a published roadmap.
type RoadmapReader interface {
	TopicSkillIDs(ctx context.Context, roadmapID, topicID uuid.UUID) ([]uuid.UUID, error)
}

// RoleReader reads a target role's required skills.
type RoleReader interface {
	RequiredSkills(ctx context.Context, roleID uuid.UUID) ([]domain.RoleSkillRequirement, error)
}

// RoleLister lists every role with its required skills, so the learning.gap
// consumer can rebuild a student's gap report projections.
type RoleLister interface {
	AllRequirements(ctx context.Context) ([]domain.RoleRequirements, error)
}
