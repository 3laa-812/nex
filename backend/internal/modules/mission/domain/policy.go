package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// AttemptPolicy defines admin-configured per-mission limits (D-39, D-40).
type AttemptPolicy struct {
	// MaxAttempts caps total attempts for a mission; nil means unlimited (D-39).
	MaxAttempts *int
	// DeadlineAt is an optional submission deadline; nil means open (D-40).
	DeadlineAt *time.Time
}

// VersionPin binds a mission attempt to the exact published Mission and Rubric
// versions that were active when the attempt started (D-43).
type VersionPin struct {
	MissionID      uuid.UUID
	MissionVersion int
	RubricID       uuid.UUID
	RubricVersion  int
	StartedAt      time.Time
}

// Domain errors for mission attempt policies and version pinning.
var (
	ErrAttemptLimitReached = errors.New("mission: maximum number of attempts reached")
	ErrMissionDeadlinePass = errors.New("mission: submission deadline has passed")
	ErrInvalidAttemptLimit = errors.New("mission: max attempts must be positive when set")
	ErrInvalidVersionPin   = errors.New("mission: mission and rubric versions must be positive")
)

// Validate checks an admin-configured attempt policy.
func (p AttemptPolicy) Validate() error {
	if p.MaxAttempts != nil && *p.MaxAttempts < 1 {
		return ErrInvalidAttemptLimit
	}
	return nil
}

// CanSubmitAttempt checks attempt limit (D-39) and optional deadline (D-40).
func CanSubmitAttempt(p AttemptPolicy, existingAttempts int, now time.Time) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if p.DeadlineAt != nil && now.After(*p.DeadlineAt) {
		return ErrMissionDeadlinePass
	}
	if p.MaxAttempts != nil && existingAttempts >= *p.MaxAttempts {
		return ErrAttemptLimitReached
	}
	return nil
}

// Validate checks that a version pin references concrete published versions (D-43).
func (v VersionPin) Validate() error {
	if v.MissionID == uuid.Nil || v.RubricID == uuid.Nil || v.MissionVersion < 1 || v.RubricVersion < 1 {
		return ErrInvalidVersionPin
	}
	return nil
}
