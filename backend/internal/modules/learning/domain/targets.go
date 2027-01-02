package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// DefaultMaxActiveCareerTargets is the MVP active career target limit (D-30).
const DefaultMaxActiveCareerTargets = 3

// ErrCareerTargetLimitReached is returned when adding another active target
// would exceed the configured limit (D-30).
var ErrCareerTargetLimitReached = errors.New("learning: active career target limit reached")

// CareerTarget tracks one active or historical career target for a student (D-13, D-29, D-30).
type CareerTarget struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	RoleID        uuid.UUID
	Active        bool
	ActivatedAt   time.Time
	DeactivatedAt *time.Time
}

// CanActivateCareerTarget checks whether the user may activate another target (D-30).
func CanActivateCareerTarget(activeCount, maxActive int) error {
	if maxActive <= 0 {
		maxActive = DefaultMaxActiveCareerTargets
	}
	if activeCount >= maxActive {
		return ErrCareerTargetLimitReached
	}
	return nil
}

// OverlayAction is a personal roadmap customization action (D-10).
type OverlayAction string

// Overlay actions.
const (
	OverlayAddTopic  OverlayAction = "add_topic"
	OverlayHideTopic OverlayAction = "hide_topic"
)

// OverlayStatus tracks student-owned changes and mentor suggestions (D-10).
type OverlayStatus string

// Overlay statuses.
const (
	OverlayPending  OverlayStatus = "pending"
	OverlayAccepted OverlayStatus = "accepted"
	OverlayRejected OverlayStatus = "rejected"
)

// RoadmapOverlayEntry stores a per-student roadmap change without mutating
// the immutable published roadmap version (D-10).
type RoadmapOverlayEntry struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	RoadmapID   uuid.UUID
	Action      OverlayAction
	TopicID     *uuid.UUID
	CustomTitle *string
	SuggestedBy *uuid.UUID
	Status      OverlayStatus
	CreatedAt   time.Time
	ResolvedAt  *time.Time
}
