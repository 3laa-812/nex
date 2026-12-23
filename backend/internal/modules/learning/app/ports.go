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
	// Started roadmaps, append-only notes, advisor answers and streak state.
	GetActiveStudentRoadmap(ctx context.Context, tx db.Tx, userID, roadmapID uuid.UUID) (domain.StudentRoadmap, error)
	GetStudentRoadmap(ctx context.Context, tx db.Tx, userID, roadmapID uuid.UUID) (domain.StudentRoadmap, error)
	ListStudentRoadmaps(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.StudentRoadmap, error)
	InsertStudentRoadmap(ctx context.Context, tx db.Tx, rm domain.StudentRoadmap) (domain.StudentRoadmap, bool, error)
	GetTopicNoteByClient(ctx context.Context, tx db.Tx, userID, clientID uuid.UUID) (domain.TopicNote, error)
	InsertTopicNote(ctx context.Context, tx db.Tx, note domain.TopicNote) (domain.TopicNote, bool, error)
	UpsertAdvisorAnswers(ctx context.Context, tx db.Tx, userID uuid.UUID, answers []byte) error
	UpsertStreakState(ctx context.Context, tx db.Tx, userID uuid.UUID, streak domain.Streak, resetAt time.Time) error
	GetStreakState(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.Streak, bool, error)
	ListActivityUserIDs(ctx context.Context, tx db.Tx) ([]uuid.UUID, error)
}

// AdvisorRoadmaps lists published roadmaps with advisor metadata.
type AdvisorRoadmaps interface {
	AdvisorCandidates(ctx context.Context) ([]domain.AdvisorCandidate, error)
}

// AdvisorProfile fills advisor answers the request leaves empty from the
// student's profile.
type AdvisorProfile interface {
	AdvisorProfile(ctx context.Context, userID uuid.UUID) (trackInterests []uuid.UUID, weeklyHours int, goal string, err error)
}

// AdvisorSignals supplies career-fit signals: the top track and average
// simulation enjoyment per track.
type AdvisorSignals interface {
	CareerFitSignals(ctx context.Context, userID uuid.UUID) (topTrackID *uuid.UUID, enjoyment map[uuid.UUID]float64, err error)
}

// Clock is the time source.
type Clock interface {
	Now() time.Time
}

// IDGenerator mints UUIDs.
type IDGenerator interface {
	New() uuid.UUID
}

// RoadmapReader reads topic skill ids and the published version from a
// published roadmap.
type RoadmapReader interface {
	TopicSkillIDs(ctx context.Context, roadmapID, topicID uuid.UUID) ([]uuid.UUID, error)
	PublishedVersion(ctx context.Context, roadmapID uuid.UUID) (int, error)
}

// TimezoneReader returns the student's IANA timezone name.
type TimezoneReader interface {
	Timezone(ctx context.Context, userID uuid.UUID) (string, error)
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
