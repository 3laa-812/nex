// Package app holds the catalog module's use cases and the ports they depend
// on. The public reads run in one transaction per load and sit behind a short
// in-process cache with singleflight loading (12 §3.4).
package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// TracksReader reads published tracks.
type TracksReader interface {
	ListPublished(ctx context.Context, tx db.Tx) ([]domain.Track, error)
}

// SkillsReader reads skills, keyset paginated by slug.
type SkillsReader interface {
	List(ctx context.Context, tx db.Tx, trackID *uuid.UUID, afterSlug *string, limit int32) ([]domain.Skill, error)
	Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Skill, error)
}

// RolesReader reads job roles with their role skills.
type RolesReader interface {
	List(ctx context.Context, tx db.Tx, trackID *uuid.UUID, afterSlug *string, limit int32) ([]domain.JobRole, error)
	Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.JobRole, error)
}

// RoadmapsReader reads published roadmap summaries and immutable snapshots.
type RoadmapsReader interface {
	ListPublished(ctx context.Context, tx db.Tx, trackID *uuid.UUID, afterSlug *string, limit int32) ([]domain.PublishedSummary, error)
	GetPublished(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Published, error)
}

// AdvisorRoadmaps lists published roadmaps with advisor metadata. It is
// separate from RoadmapsReader so test fakes only implement what they use.
type AdvisorRoadmaps interface {
	ListAdvisorRoadmaps(ctx context.Context, tx db.Tx) ([]domain.AdvisorCandidate, error)
}

// RoadmapsAdmin reads and writes roadmap working copies.
type RoadmapsAdmin interface {
	ListAdmin(ctx context.Context, tx db.Tx, status *domain.RoadmapStatus, afterUpdatedAt *time.Time, afterID *uuid.UUID, limit int32) ([]domain.Summary, error)
	Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Roadmap, error)
	Create(ctx context.Context, tx db.Tx, rm domain.Roadmap) (domain.Roadmap, error)
	Replace(ctx context.Context, tx db.Tx, rm domain.Roadmap, expectedVersion int) (domain.Roadmap, error)
	Submit(ctx context.Context, tx db.Tx, id uuid.UUID, expectedVersion int, reviewer uuid.UUID) (domain.Roadmap, error)
	Publish(ctx context.Context, tx db.Tx, id uuid.UUID, expectedVersion int, publisher uuid.UUID, now time.Time) (domain.Roadmap, error)
}

// RubricsReader reads rubric versions.
type RubricsReader interface {
	Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Rubric, error)
	List(ctx context.Context, tx db.Tx, status *domain.RubricStatus, afterUpdatedAt *time.Time, afterID *uuid.UUID, limit int32) ([]domain.Rubric, error)
}

// RubricsWriter writes rubric versions. A published version never changes.
type RubricsWriter interface {
	Create(ctx context.Context, tx db.Tx, r domain.Rubric) (domain.Rubric, error)
	Update(ctx context.Context, tx db.Tx, r domain.Rubric, expectedUpdatedAt time.Time) (domain.Rubric, error)
	Publish(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Rubric, error)
}

// EventAppender appends a domain event inside the caller's transaction.
// It is the outbox appender; the interface keeps the module testable.
type EventAppender interface {
	Append(ctx context.Context, tx db.Tx, e Event) error
}

// Event is the subset of the platform envelope this module fills in.
type Event struct {
	ID          uuid.UUID
	Type        string
	Version     int
	OccurredAt  time.Time
	Aggregate   string
	AggregateID uuid.UUID
	AggVersion  int
	Data        []byte
	TraceID     string
}

// ReviewerDirectory tells whether a user may review a roadmap: a mentor with a
// published (approved) mentor profile. The identity module supplies it at
// wiring time, so catalog never reads another module's schema.
type ReviewerDirectory interface {
	HasPublishedMentorProfile(ctx context.Context, userID uuid.UUID) (bool, error)
}

// Clock is the time source. Use cases never call time.Now.
type Clock interface {
	Now() time.Time
}

// IDGenerator mints UUIDv7 identifiers.
type IDGenerator interface {
	New() uuid.UUID
}
