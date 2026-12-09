// Package clock is the time source for domain and application code.
// Callers take a Clock so tests can freeze time. Domain code must not call time.Now.
package clock

import "time"

// Clock returns the current time. System uses the wall clock; Fixed is for tests.
type Clock interface {
	Now() time.Time
}

// System is the production clock. Times are UTC.
type System struct{}

// Now returns the current time in UTC.
func (System) Now() time.Time { return time.Now().UTC() }

// Fixed is a clock stuck at T.
type Fixed struct{ T time.Time }

// Now returns T.
func (f Fixed) Now() time.Time { return f.T }
