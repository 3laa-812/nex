// Package domain holds the admin module's value types.
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrReportNotFound is a constant.
	ErrReportNotFound = errors.New("admin: report not found")
	// ErrFlagNotFound is a constant.
	ErrFlagNotFound = errors.New("admin: flag not found")
)

// ReportTargetType is part of the admin module.
type ReportTargetType string

// Constants for the admin module.
const (
	ReportTargetUser        ReportTargetType = "user"
	ReportTargetRoom        ReportTargetType = "room"
	ReportTargetMessage     ReportTargetType = "message"
	ReportTargetReview      ReportTargetType = "review"
	ReportTargetSubmission  ReportTargetType = "submission"
	ReportTargetProfile     ReportTargetType = "profile"
	ReportTargetEvidence    ReportTargetType = "evidence"
	ReportTargetMentorReply ReportTargetType = "mentor_reply"
	ReportTargetRoadmap     ReportTargetType = "roadmap"
	ReportTargetRubric      ReportTargetType = "rubric"
	ReportTargetMission     ReportTargetType = "mission"
	ReportTargetSimulation  ReportTargetType = "simulation"
)

// ReportTargetValid reports whether s is a supported report target type (D-42).
func ReportTargetValid(s string) bool {
	switch ReportTargetType(s) {
	case ReportTargetUser, ReportTargetRoom, ReportTargetMessage, ReportTargetReview, ReportTargetSubmission,
		ReportTargetProfile, ReportTargetEvidence, ReportTargetMentorReply,
		ReportTargetRoadmap, ReportTargetRubric, ReportTargetMission, ReportTargetSimulation:
		return true
	}
	return false
}

// ReportState is part of the admin module.
type ReportState string

// Constants for the admin module.
const (
	ReportOpen      ReportState = "open"
	ReportReviewing ReportState = "reviewing"
	ReportActioned  ReportState = "actioned"
	ReportDismissed ReportState = "dismissed"
)

// Report is part of the admin module.
type Report struct {
	ID         uuid.UUID
	ReporterID uuid.UUID
	TargetType ReportTargetType
	TargetID   uuid.UUID
	Reason     string
	Details    *string
	State      ReportState
	HandledBy  *uuid.UUID
	HandledAt  *time.Time
	CreatedAt  time.Time
}

// ResolveAction is part of the admin module.
type ResolveAction string

// Constants for the admin module.
const (
	ActionReview        ResolveAction = "review"
	ActionDismiss       ResolveAction = "dismiss"
	ActionSuspendUser   ResolveAction = "suspend_user"
	ActionCloseRoom     ResolveAction = "close_room"
	ActionHideContent   ResolveAction = "hide_content"
	ActionUnhideContent ResolveAction = "unhide_content"
)

// ResolveActionValid is part of the admin module.
func ResolveActionValid(s string) bool {
	switch ResolveAction(s) {
	case ActionReview, ActionDismiss, ActionSuspendUser, ActionCloseRoom, ActionHideContent, ActionUnhideContent:
		return true
	}
	return false
}

// Flag is part of the admin module.
type Flag struct {
	Key        string
	Kind       string
	Enabled    bool
	RolloutBPS int
	Rules      []any // keep generic; adapter converts
	Owner      string
	ExpiresAt  *time.Time
	Version    int
	UpdatedAt  time.Time
}

// AuditEntry is part of the admin module.
type AuditEntry struct {
	ID         uuid.UUID
	ActorID    *uuid.UUID
	Action     string
	TargetType *string
	TargetID   *uuid.UUID
	Meta       map[string]any
	CreatedAt  time.Time
}
