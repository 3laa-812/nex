package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// SessionNotes is the shared notes for a booking.
type SessionNotes struct {
	BookingID     uuid.UUID
	MentorSummary *string
	StudentNotes  *string
	Version       int
	UpdatedAt     time.Time
}

// ActionItemState is the lifecycle state of an action item.
type ActionItemState string

const (
	// ActionItemOpen means the item is still open.
	ActionItemOpen ActionItemState = "open"
	// ActionItemDone means the item is completed.
	ActionItemDone ActionItemState = "done"
	// ActionItemDropped means the item was dropped.
	ActionItemDropped ActionItemState = "dropped"
)

// ActionItem is a follow-up task from a session.
type ActionItem struct {
	ID          uuid.UUID
	BookingID   uuid.UUID
	StudentID   uuid.UUID
	MentorID    uuid.UUID
	Title       string
	DueAt       *time.Time
	TopicID     *uuid.UUID
	State       ActionItemState
	CompletedAt *time.Time
	CreatedAt   time.Time
}

// Feedback is a post-session rating.
type Feedback struct {
	BookingID   uuid.UUID
	AuthorID    uuid.UUID
	Rating      int
	WouldRebook *bool
	Comment     *string
	CreatedAt   time.Time
}

// ErrVersionConflict is returned when an optimistic concurrency check fails.
var ErrVersionConflict = errors.New("mentoring: version conflict")

// ErrDuplicateFeedback is returned when feedback already exists.
var ErrDuplicateFeedback = errors.New("mentoring: feedback already submitted")

// MentorCard is a discovery result.
type MentorCard struct {
	ID       uuid.UUID
	Name     string
	Headline *string
	Topics   []string
}
