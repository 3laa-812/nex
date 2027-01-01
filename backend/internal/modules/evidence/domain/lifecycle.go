package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// LifecycleState controls active/public visibility of reviewed Evidence (D-41).
// Reviewed Evidence is archived or withdrawn, never hard-deleted.
type LifecycleState string

// Lifecycle states of reviewed Evidence.
const (
	LifecycleActive    LifecycleState = "active"
	LifecycleArchived  LifecycleState = "archived"
	LifecycleWithdrawn LifecycleState = "withdrawn"
)

// ErrInvalidLifecycleState is returned for unknown lifecycle states.
var ErrInvalidLifecycleState = errors.New("evidence: invalid lifecycle state")

// IsPubliclyEligible reports whether an Evidence item may appear on a public
// Proof Profile (D-12, D-41).
func IsPubliclyEligible(state LifecycleState, itemPublic, profilePublic bool) bool {
	return profilePublic && itemPublic && state == LifecycleActive
}

// TargetLink associates one Evidence record with a Career Target without
// duplicating the underlying file or Evidence row (D-31).
type TargetLink struct {
	EvidenceID uuid.UUID
	TargetID   uuid.UUID
	Relevance  string
	LinkedAt   time.Time
}
