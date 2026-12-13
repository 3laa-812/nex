// Package domain is the learning entities.
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// TopicStatus is the learner's state for one topic.
type TopicStatus string

// Topic statuses.
const (
	TopicNotStarted TopicStatus = "not_started"
	TopicInProgress TopicStatus = "in_progress"
	TopicDone       TopicStatus = "done"
)

// Valid reports whether the status is known.
func (s TopicStatus) Valid() bool {
	switch s {
	case TopicNotStarted, TopicInProgress, TopicDone:
		return true
	}
	return false
}

// TopicProgress is one learner's progress on one topic of a roadmap.
type TopicProgress struct {
	UserID    uuid.UUID
	RoadmapID uuid.UUID
	TopicID   uuid.UUID
	Status    TopicStatus
	Note      string
	Version   int
	UpdatedAt time.Time
}

// ActivityDay records how many topics a learner completed on a calendar day.
type ActivityDay struct {
	UserID uuid.UUID
	Day    time.Time
	Count  int
}

// AdvisorRequest is the input to the rules-based roadmap advisor.
type AdvisorRequest struct {
	TrackID     *uuid.UUID
	Level       string
	Goals       []string
	WeeklyHours int
}

// AdvisorRecommendation is one roadmap suggested to a learner.
type AdvisorRecommendation struct {
	RoadmapID uuid.UUID
	Slug      string
	Title     string
	Reason    string
}

// SkillState is one learner's derived level for one skill.
type SkillState struct {
	UserID     uuid.UUID
	SkillID    uuid.UUID
	Level      int
	Confidence float64
	UpdatedAt  time.Time
}

// ErrRoleNotFound is returned when a job role cannot be found.
var ErrRoleNotFound = errors.New("learning: role not found")

// GapItem is one skill's gap for a target role.
type GapItem struct {
	SkillID       uuid.UUID
	RequiredLevel int
	CurrentLevel  int
	Gap           int
}

// GapReport is the gap between a learner's skills and a target role.
type GapReport struct {
	RoleID uuid.UUID
	Items  []GapItem
}

// RoleSkillRequirement is one skill required by a target role.
type RoleSkillRequirement struct {
	SkillID       uuid.UUID
	RequiredLevel int
}

// ActivitySummary is the composed activity view.
type ActivitySummary struct {
	CurrentStreak int
	LongestStreak int
	Days          []ActivityDay
}

// Dashboard is the composed learning dashboard.
type Dashboard struct {
	Activity        ActivitySummary
	Skills          []SkillState
	Recommendations []AdvisorRecommendation
}
