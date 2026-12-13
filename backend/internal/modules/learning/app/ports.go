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
	InsertTopicProgress(ctx context.Context, tx db.Tx, p domain.TopicProgress) (domain.TopicProgress, error)
	UpdateTopicProgress(ctx context.Context, tx db.Tx, p domain.TopicProgress, expectedVersion int) (domain.TopicProgress, error)
	RecordActivity(ctx context.Context, tx db.Tx, userID uuid.UUID, day time.Time, count int) error
	ListActivityDays(ctx context.Context, tx db.Tx, userID uuid.UUID, since time.Time) ([]domain.ActivityDay, error)
}

// Clock is the time source.
type Clock interface {
	Now() time.Time
}

// IDGenerator mints UUIDs.
type IDGenerator interface {
	New() uuid.UUID
}
