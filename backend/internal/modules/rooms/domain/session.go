package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SessionState is the lifecycle state of a room session.
type SessionState string

// Room session states.
const (
	SessionScheduled SessionState = "scheduled"
	SessionRunning   SessionState = "running"
	SessionEnded     SessionState = "ended"
	SessionCancelled SessionState = "cancelled"
)

// Session bounds.
const (
	MinSessionMinutes = 5
	MaxSessionMinutes = 240
	MaxGoalLength     = 500
	ReminderMinutes   = 10
	AttendanceMinutes = 10
)

// Valid reports whether the state is known.
func (s SessionState) Valid() bool {
	switch s {
	case SessionScheduled, SessionRunning, SessionEnded, SessionCancelled:
		return true
	}
	return false
}

// Session is one scheduled or running session in a room.
type Session struct {
	ID          uuid.UUID
	RoomID      uuid.UUID
	StartsAt    time.Time
	DurationMin int
	State       SessionState
	StartedAt   *time.Time
	EndedAt     *time.Time
	RemindedAt  *time.Time
}

// SessionGoal is one member's goal and check-in for a session.
type SessionGoal struct {
	SessionID uuid.UUID
	UserID    uuid.UUID
	Goal      string
	Achieved  *bool
}

// Attendee is one participant in an ended session.
type Attendee struct {
	UserID  uuid.UUID
	Minutes int
}

// TimerEvent is the server-authoritative timer broadcast on the room channel.
type TimerEvent struct {
	SessionID   uuid.UUID
	RoomID      uuid.UUID
	State       SessionState
	StartedAt   *time.Time
	DurationSec int
	ServerNow   time.Time
}

// ValidateSchedule checks a session schedule request.
func ValidateSchedule(startsAt time.Time, durationMin int) error {
	if startsAt.IsZero() {
		return ErrInvalidSession
	}
	if durationMin < MinSessionMinutes || durationMin > MaxSessionMinutes {
		return ErrInvalidSession
	}
	return nil
}

// NormalizeGoal trims a goal and validates its length.
func NormalizeGoal(goal string) (string, error) {
	goal = strings.TrimSpace(goal)
	if goal == "" || len([]rune(goal)) > MaxGoalLength {
		return "", ErrInvalidSession
	}
	return goal, nil
}

// Sentinel errors of room sessions.
var (
	ErrSessionNotFound     = errors.New("rooms: session not found")
	ErrInvalidSession      = errors.New("rooms: invalid session input")
	ErrInvalidSessionState = errors.New("rooms: invalid session state")
	ErrNotHost             = errors.New("rooms: only the host can do this")
)
