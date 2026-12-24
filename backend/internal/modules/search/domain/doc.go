package domain

import (
	"time"

	"github.com/google/uuid"
)

// MentorDoc is the denormalised search document for a mentor.
type MentorDoc struct {
	MentorID          uuid.UUID
	Name              string
	NameNorm          string
	HeadlineNorm      string
	TopicsNorm        string
	Kind              string
	Level             *string
	TrackIDs          []uuid.UUID
	Languages         []string
	VerificationLevel string
	RatingAvg         *float64
	RatingCount       int
	NextAvailableAt   *time.Time
	Status            string
	DocVersion        int
	UpdatedAt         time.Time
}

// RoomDoc is the denormalised search document for a room.
type RoomDoc struct {
	RoomID      uuid.UUID
	TitleNorm   string
	SubjectNorm string
	Status      string
	DocVersion  int
	UpdatedAt   time.Time
}

// MissionDoc is the denormalised search document for a mission.
type MissionDoc struct {
	MissionID  uuid.UUID
	TitleNorm  string
	BriefNorm  string
	TrackID    *uuid.UUID
	Status     string
	DocVersion int
	UpdatedAt  time.Time
}

// RoadmapDoc is the denormalised search document for a roadmap.
type RoadmapDoc struct {
	RoadmapID   uuid.UUID
	TitleNorm   string
	SummaryNorm string
	TrackID     uuid.UUID
	Status      string
	DocVersion  int
	UpdatedAt   time.Time
}

// MentorResult is a ranked mentor search hit.
type MentorResult struct {
	MentorID uuid.UUID
	Score    float64
}

// ErrNotFound is returned when a document does not exist.
var ErrNotFound = ErrNotFoundType{}

// ErrNotFoundType is the type of ErrNotFound.
type ErrNotFoundType struct{}

func (ErrNotFoundType) Error() string { return "search: not found" }
