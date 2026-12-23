package domain

import "testing"

func TestCanTransition(t *testing.T) {
	cases := []struct {
		from, to BookingState
		ok       bool
	}{
		{BookingHeld, BookingConfirmed, true},
		{BookingHeld, BookingExpired, true},
		{BookingHeld, BookingCancelled, true},
		{BookingHeld, BookingCompleted, false},
		{BookingConfirmed, BookingCompleted, true},
		{BookingConfirmed, BookingCancelled, true},
		{BookingConfirmed, BookingNoShow, true},
		{BookingConfirmed, BookingHeld, false},
		{BookingCompleted, BookingCancelled, false},
		{BookingCancelled, BookingCompleted, false},
		{BookingNoShow, BookingCompleted, false},
	}
	for _, c := range cases {
		if got := CanTransition(c.from, c.to); got != c.ok {
			t.Errorf("CanTransition(%s,%s)=%v want %v", c.from, c.to, got, c.ok)
		}
	}
}

func TestIsTerminal(t *testing.T) {
	if !IsTerminal(BookingCompleted) {
		t.Fatal("completed should be terminal")
	}
	if IsTerminal(BookingConfirmed) {
		t.Fatal("confirmed should not be terminal")
	}
}
