package domain

import (
	"errors"
	"strings"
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

// ErrBookingNotCompleted is returned when feedback is sent before completion.
var ErrBookingNotCompleted = errors.New("mentoring: booking is not completed")

// ErrRatingInvalid is returned when a feedback rating is outside 1 to 5.
var ErrRatingInvalid = errors.New("mentoring: rating must be between 1 and 5")

// ErrActionItemTitleInvalid is returned when an action item has no title.
var ErrActionItemTitleInvalid = errors.New("mentoring: action item title is empty or too long")

// ErrActionItemStateInvalid is returned for an unknown action item state.
var ErrActionItemStateInvalid = errors.New("mentoring: unknown action item state")

// ValidActionItemState reports whether s is a known action item state.
func ValidActionItemState(s ActionItemState) bool {
	switch s {
	case ActionItemOpen, ActionItemDone, ActionItemDropped:
		return true
	}
	return false
}

// NormalizeActionItemTitle trims the title and enforces a non-empty bound.
func NormalizeActionItemTitle(title string) (string, error) {
	t := strings.TrimSpace(title)
	if t == "" || len([]rune(t)) > 500 {
		return "", ErrActionItemTitleInvalid
	}
	return t, nil
}

// MentorCard is a discovery result.
type MentorCard struct {
	ID       uuid.UUID
	Name     string
	Headline *string
	Topics   []string
}
