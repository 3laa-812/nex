package domain

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Booking is a mentoring session booking.
type Booking struct {
	ID            uuid.UUID
	MentorID      uuid.UUID
	StudentID     uuid.UUID
	Start         time.Time
	End           time.Time
	Kind          string
	Topic         *string
	Intake        json.RawMessage
	State         BookingState
	HoldExpires   *time.Time
	MeetingURL    *string
	CancelledBy   *uuid.UUID
	CancelledAt   *time.Time
	CancelledLate bool
	Version       int
	CreatedAt     time.Time
}

// IsTerminal reports whether the state cannot change further.
func IsTerminal(s BookingState) bool {
	switch s {
	case BookingCompleted, BookingCancelled, BookingNoShow, BookingExpired:
		return true
	}
	return false
}

// CanTransition reports whether moving from -> to is allowed by the state machine.
func CanTransition(from, to BookingState) bool {
	switch from {
	case BookingHeld:
		return to == BookingConfirmed || to == BookingExpired || to == BookingCancelled
	case BookingConfirmed:
		return to == BookingCompleted || to == BookingCancelled || to == BookingNoShow
	}
	return false
}

// ErrInvalidTransition is returned when a state change is not allowed.
var ErrInvalidTransition = errors.New("mentoring: invalid booking state transition")

// ErrNotParticipant is returned when the caller is not a booking participant.
var ErrNotParticipant = errors.New("mentoring: caller is not a booking participant")

// ErrMentorCapacity is returned when the mentor's weekly cap is reached.
var ErrMentorCapacity = errors.New("mentoring: mentor weekly capacity reached")

// ErrNotApprovedMentor is returned when the mentor is not approved.
var ErrNotApprovedMentor = errors.New("mentoring: mentor is not approved")

// ErrSelfBooking is returned when a user tries to book themselves.
var ErrSelfBooking = errors.New("mentoring: cannot book yourself")

// FitsAvailability reports whether [start,end) fits inside an active rule window
// and outside time off for the given mentor.
func FitsAvailability(rules []AvailabilityRule, offs []TimeOff, start, end time.Time) bool {
	if !start.Before(end) {
		return false
	}
	// time off overlap
	for _, o := range offs {
		if start.UTC().Before(o.End.UTC()) && end.UTC().After(o.Start.UTC()) {
			return false
		}
	}
	for _, r := range rules {
		if !r.Active {
			continue
		}
		loc, err := time.LoadLocation(r.TZ)
		if err != nil {
			loc = time.UTC
		}
		localStart := start.In(loc)
		if int(localStart.Weekday()) != r.Weekday%7 {
			continue
		}
		sh, sm, ss, err1 := parseClock(r.StartTime)
		eh, em, es, err2 := parseClock(r.EndTime)
		if err1 != nil || err2 != nil {
			continue
		}
		ruleStart := time.Date(localStart.Year(), localStart.Month(), localStart.Day(), sh, sm, ss, 0, loc)
		ruleEnd := time.Date(localStart.Year(), localStart.Month(), localStart.Day(), eh, em, es, 0, loc)
		if !ruleStart.Before(ruleEnd) {
			continue
		}
		if start.UTC().Before(ruleStart.UTC()) || end.UTC().After(ruleEnd.UTC()) {
			continue
		}
		return true
	}
	return false
}
