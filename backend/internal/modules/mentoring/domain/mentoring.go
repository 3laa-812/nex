// Package domain holds the mentoring entities and rules (05-domain-rules §9).
// No I/O.
package domain

import (
	"errors"
	"time"
)

// Tunable values (05-domain-rules §14).
const (
	// MinNotice is the minimum notice before a bookable slot starts.
	MinNotice = 2 * time.Hour
	// MaxHorizonDays is how far ahead a student may book.
	MaxHorizonDays = 60
	// HoldTTL is how long a held booking waits for confirmation.
	HoldTTL = 10 * time.Minute
	// DefaultWeeklyCap is the default number of sessions a mentor takes per week.
	DefaultWeeklyCap = 5
	// FreeCancellationWindow is how long before the start a cancellation is free.
	FreeCancellationWindow = 24 * time.Hour
)

// BookingState is a mentoring.bookings.state value.
type BookingState string

// Booking states.
const (
	BookingHeld      BookingState = "held"
	BookingConfirmed BookingState = "confirmed"
	BookingCompleted BookingState = "completed"
	BookingCancelled BookingState = "cancelled"
	BookingNoShow    BookingState = "no_show"
	BookingExpired   BookingState = "expired"
)

// Valid reports whether s is a known booking state.
func (s BookingState) Valid() bool {
	switch s {
	case BookingHeld, BookingConfirmed, BookingCompleted, BookingCancelled, BookingNoShow, BookingExpired:
		return true
	}
	return false
}

// Errors returned by the mentoring domain and store.
var (
	ErrSlotTaken       = errors.New("mentoring: slot is already booked")
	ErrBookingNotFound = errors.New("mentoring: booking not found")
	ErrInvalidState    = errors.New("mentoring: booking state transition is not allowed")
)

// SlotMinutesAllowed reports whether the slot length is one of the allowed
// values (30, 45 or 60 minutes).
func SlotMinutesAllowed(minutes int) bool {
	return minutes == 30 || minutes == 45 || minutes == 60
}
