// Package app is the mission use cases.
package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// CreateTeam creates a team for a team mission and enrolls the creator.
func (s *Service) CreateTeam(ctx context.Context, missionID, creatorID uuid.UUID, name string) (domain.Team, error) {
	return s.repo.CreateTeam(ctx, missionID, creatorID, name)
}

// JoinTeam claims a seat with the guarded counter.
func (s *Service) JoinTeam(ctx context.Context, teamID, studentID uuid.UUID) (domain.Team, error) {
	return s.repo.JoinTeam(ctx, teamID, studentID)
}

// LeaveTeam frees the seat unless the roster is frozen.
func (s *Service) LeaveTeam(ctx context.Context, teamID, studentID uuid.UUID) (domain.Team, error) {
	return s.repo.LeaveTeam(ctx, teamID, studentID)
}

// Cursor is the keyset position in the published mission list.
type Cursor struct {
	Difficulty int       `json:"d"`
	ID         uuid.UUID `json:"id"`
}

// Page is one page of missions.
type Page struct {
	Items      []domain.Mission
	NextCursor *string
}

// Repository is the mission persistence port.
type Repository interface {
	ListPublished(ctx context.Context, trackID, skillID *uuid.UUID, afterDifficulty int16, afterID uuid.UUID, limit int32) ([]domain.Mission, error)
	GetPublished(ctx context.Context, id uuid.UUID) (domain.Mission, error)
	Enroll(ctx context.Context, missionID, studentID uuid.UUID) (domain.Enrollment, error)
	CreateTeam(ctx context.Context, missionID, creatorID uuid.UUID, name string) (domain.Team, error)
	JoinTeam(ctx context.Context, teamID, studentID uuid.UUID) (domain.Team, error)
	LeaveTeam(ctx context.Context, teamID, studentID uuid.UUID) (domain.Team, error)
}

// Options carries the submission dependencies. Tests that only list missions
// may leave them empty; the submission use cases then answer an internal error.
type Options struct {
	Tx            db.TxRunner
	Submissions   SubmissionRepository
	Media         MediaLinker
	Snapshots     SnapshotRepository
	Archives      RepoArchiver
	SnapshotStore SnapshotStore
	ProcessLog    ProcessLogRepository
	Events        EventAppender
	Clock         Clock
	IDs           IDGenerator
}

// EventAppender appends a domain event inside the caller's transaction.
type EventAppender interface {
	Append(ctx context.Context, tx db.Tx, e Event) error
}

// Event is the subset of the platform envelope the mission module fills in.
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

// Service implements the mission use cases.
type Service struct {
	repo Repository
	opts Options
}

// NewService creates a Service.
func NewService(repo Repository, opts Options) *Service {
	return &Service{repo: repo, opts: opts}
}

// ListMissions returns published missions and the next cursor.
func (s *Service) ListMissions(ctx context.Context, trackID, skillID *uuid.UUID, rawCursor string, limit int) (Page, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var after Cursor
	if rawCursor != "" {
		if err := httpx.DecodeCursor(rawCursor, &after); err != nil {
			return Page{}, err
		}
	}
	// Fetch one extra row to know whether a next page exists.
	rows, err := s.repo.ListPublished(ctx, trackID, skillID, int16(after.Difficulty), after.ID, int32(limit+1)) //nolint:gosec
	if err != nil {
		return Page{}, err
	}
	page := Page{Items: rows}
	if len(rows) > limit {
		page.Items = rows[:limit]
		last := page.Items[len(page.Items)-1]
		next := Cursor{Difficulty: last.Difficulty, ID: last.ID}
		raw, err := httpx.EncodeCursor(next)
		if err != nil {
			return Page{}, err
		}
		page.NextCursor = &raw
	}
	return page, nil
}

// GetMission returns one published mission.
func (s *Service) GetMission(ctx context.Context, id uuid.UUID) (domain.Mission, error) {
	return s.repo.GetPublished(ctx, id)
}

// Enroll enrolls the caller. The unique key makes a retry return the first row.
func (s *Service) Enroll(ctx context.Context, missionID, studentID uuid.UUID) (domain.Enrollment, error) {
	if _, err := s.repo.GetPublished(ctx, missionID); err != nil {
		return domain.Enrollment{}, err
	}
	return s.repo.Enroll(ctx, missionID, studentID)
}
