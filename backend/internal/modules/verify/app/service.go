// Package app is the verify module use cases: reviewer settings, capacity
// and the assignment consumer.
package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Repository is the verify persistence port.
type Repository interface {
	UpsertReviewerSettings(ctx context.Context, tx db.Tx, r domain.Reviewer) (domain.Reviewer, error)
	UpsertCapacityForReviewer(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, weekStart time.Time, weeklyCap int) error
	EnsureCapacityForWeek(ctx context.Context, tx db.Tx, weekStart time.Time) (int64, error)
	LockSubmission(ctx context.Context, tx db.Tx, submissionID uuid.UUID) error
	ActiveAssignments(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]domain.Assignment, error)
	Candidates(ctx context.Context, tx db.Tx, weekStart time.Time, skillIDs []uuid.UUID) ([]domain.Candidate, error)
	EnsurePeerReviewer(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.Reviewer, error)
	EnsureCapacityForReviewer(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, weekStart time.Time, weeklyCap int) error
	ClaimCapacity(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, weekStart time.Time) (bool, error)
	ReleaseCapacity(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, weekStart time.Time) error
	InsertAssignment(ctx context.Context, tx db.Tx, a domain.Assignment) (domain.Assignment, error)
	ExpireOverdue(ctx context.Context, tx db.Tx, now time.Time) ([]domain.Assignment, error)
	HasReviewedSubmissions(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, submissionIDs []uuid.UUID) (bool, error)
	ActiveAssignmentForReviewer(ctx context.Context, tx db.Tx, submissionID, reviewerID uuid.UUID) (domain.Assignment, bool, error)
	ReviewExists(ctx context.Context, tx db.Tx, submissionID, reviewerID uuid.UUID) (bool, error)
	PeerReviews(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]domain.Review, error)
	InsertReview(ctx context.Context, tx db.Tx, r domain.Review) (domain.Review, error)
	CompleteAssignment(ctx context.Context, tx db.Tx, assignmentID uuid.UUID) (bool, error)
	ListAssignments(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, state domain.AssignmentState, afterDueAt *time.Time, afterID uuid.UUID, limit int32) ([]domain.Assignment, error)
	AssignmentByIDForReviewer(ctx context.Context, tx db.Tx, assignmentID, reviewerID uuid.UUID) (domain.Assignment, bool, error)
}

// SubmissionInfo is the minimal review-facing view of a submission. The
// assignment consumer fills it from the submission.created event; the sweep
// reads it through the mission directory port.
type SubmissionInfo struct {
	ID        uuid.UUID
	MissionID uuid.UUID
	StudentID uuid.UUID
	TeamID    *uuid.UUID
	Attempt   int
	SkillIDs  []uuid.UUID
}

// MissionDirectory is the mission module's public read/write port the verify
// module needs for conflict checks and submission state transitions. It is
// deliberately small: only the facts assignment uses cross the boundary.
type MissionDirectory interface {
	TeamMembers(ctx context.Context, tx db.Tx, teamID uuid.UUID) ([]uuid.UUID, error)
	PreviousSubmissionIDs(ctx context.Context, tx db.Tx, missionID, studentID, excludeID uuid.UUID) ([]uuid.UUID, error)
	AwaitingReview(ctx context.Context, tx db.Tx, limit int) ([]SubmissionInfo, error)
	MarkInReview(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
	ResetToSubmitted(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
}

// PeerDirectory lists users who may serve as peer reviewers: they need a
// verified evidence item at level 2 or more in one of the mission skills.
type PeerDirectory interface {
	EligiblePeers(ctx context.Context, tx db.Tx, skillIDs []uuid.UUID, limit int) ([]uuid.UUID, error)
}

// BookingConflict reports whether a reviewer has a recent booking with a
// student. The mentoring module does not exist yet (M9), so the wiring passes
// nil and no booking conflict is reported until then.
type BookingConflict interface {
	HasRecentBooking(ctx context.Context, reviewerID, studentID uuid.UUID, since time.Time) (bool, error)
}

// EventAppender appends a domain event inside the caller's transaction.
type EventAppender interface {
	Append(ctx context.Context, tx db.Tx, e Event) error
}

// Event is the subset of the platform envelope the verify module fills in.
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

// Clock is the time source.
type Clock interface {
	Now() time.Time
}

// IDGenerator mints UUIDv7 identifiers.
type IDGenerator interface {
	New() uuid.UUID
}

// Deps holds the verify service dependencies.
type Deps struct {
	Tx            db.TxRunner
	Store         Repository
	Events        EventAppender
	Mission       MissionDirectory
	ReviewMission ReviewMission
	Rubrics       RubricReader
	Evidence      EvidenceRecorder
	Peers         PeerDirectory
	Snapshots     SnapshotLinker
	Bookings      BookingConflict
	Clock         Clock
	IDs           IDGenerator
}

// Service implements the verify use cases.
type Service struct {
	tx            db.TxRunner
	store         Repository
	events        EventAppender
	mission       MissionDirectory
	reviewMission ReviewMission
	rubrics       RubricReader
	evidence      EvidenceRecorder
	peers         PeerDirectory
	snapshots     SnapshotLinker
	bookings      BookingConflict
	clock         Clock
	ids           IDGenerator
}

// New creates a Service.
func New(d Deps) *Service {
	return &Service{
		tx:            d.Tx,
		store:         d.Store,
		events:        d.Events,
		mission:       d.Mission,
		reviewMission: d.ReviewMission,
		rubrics:       d.Rubrics,
		evidence:      d.Evidence,
		peers:         d.Peers,
		snapshots:     d.Snapshots,
		bookings:      d.Bookings,
		clock:         d.Clock,
		ids:           d.IDs,
	}
}

func (s *Service) now() time.Time {
	if s.clock != nil {
		return s.clock.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) newID() uuid.UUID {
	if s.ids != nil {
		return s.ids.New()
	}
	return uuid.New()
}
