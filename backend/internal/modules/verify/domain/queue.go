package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// ProcessLogEntry is the review-facing view of one process-log entry.
type ProcessLogEntry struct {
	ID           uuid.UUID
	SubmissionID uuid.UUID
	AuthorID     uuid.UUID
	ClientID     uuid.UUID
	Kind         string
	Text         string
	CreatedAt    time.Time
}

// Artifact is one artifact link on a submission.
type Artifact struct {
	MediaID        uuid.UUID
	DeliverableKey string
}

// ReviewerQueueItem is one assignment in the caller's queue.
type ReviewerQueueItem struct {
	ID              uuid.UUID
	SubmissionID    uuid.UUID
	MissionID       uuid.UUID
	MissionTitle    string
	State           AssignmentState
	ReviewerKind    ReviewerKind
	AssignedAt      time.Time
	DueAt           time.Time
	SubmissionState string
	Attempt         int
	Difficulty      int
}

// Snapshot is the reviewable submission snapshot metadata. SnapshotURL is
// empty when object storage is not configured.
type Snapshot struct {
	SubmissionID         uuid.UUID
	MissionID            uuid.UUID
	TeamID               *uuid.UUID
	SubmittedBy          uuid.UUID
	State                string
	Summary              *string
	RepoURL              *string
	CommitSHA            *string
	SnapshotKey          *string
	SnapshotURL          *string
	SnapshotURLExpiresAt *time.Time
	Attempt              int
	SubmittedAt          *time.Time
	Artifacts            []Artifact
}

// ReviewerAssignmentDetail is the assignment detail payload for a reviewer.
type ReviewerAssignmentDetail struct {
	ID              uuid.UUID
	SubmissionID    uuid.UUID
	MissionID       uuid.UUID
	MissionTitle    string
	State           AssignmentState
	ReviewerKind    ReviewerKind
	AssignedAt      time.Time
	DueAt           time.Time
	SubmissionState string
	Attempt         int
	Difficulty      int
	Snapshot        Snapshot
	ProcessLog      []ProcessLogEntry
	Rubric          Rubric
}

// ReviewerQueueKey is the keyset cursor position for the reviewer queue.
type ReviewerQueueKey struct {
	DueAt string `json:"d"`
	ID    string `json:"i"`
}

// ParseAssignmentState validates a queue state filter. An empty value means
// the active assigned queue.
func ParseAssignmentState(v string) (AssignmentState, error) {
	if v == "" {
		return AssignmentAssigned, nil
	}
	switch AssignmentState(strings.ToLower(v)) {
	case AssignmentAssigned, AssignmentCompleted, AssignmentExpired, AssignmentDeclined:
		return AssignmentState(strings.ToLower(v)), nil
	default:
		return "", ErrAssignmentStateInvalid
	}
}
