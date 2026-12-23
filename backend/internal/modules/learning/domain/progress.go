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

// SkillSource identifies where a skill state row came from.
type SkillSource string

const (
	// SkillSourceRoadmap means the state came from roadmap progress.
	SkillSourceRoadmap SkillSource = "roadmap"
	// SkillSourceEvidence means the state came from evidence.
	SkillSourceEvidence SkillSource = "evidence"
)

// SkillState is one learner's derived level for one skill.
type SkillState struct {
	UserID     uuid.UUID
	SkillID    uuid.UUID
	Level      int
	Confidence float64
	Source     SkillSource
	UpdatedAt  time.Time
}

// ConfidenceValue maps a confidence band to a numeric value.
func ConfidenceValue(band string) (float64, bool) {
	switch band {
	case "high":
		return 1.0, true
	case "medium":
		return 0.5, true
	case "low":
		return 0.25, true
	}
	return 0, false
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

// RoleRequirements is the set of skills required by a target role.
type RoleRequirements struct {
	RoleID uuid.UUID
	Skills []RoleSkillRequirement
}

// ActivitySummary is the composed activity view.
type ActivitySummary struct {
	CurrentStreak int
	LongestStreak int
	Days          []ActivityDay
}

// MentoringSession is a compact upcoming mentoring booking for the dashboard.
type MentoringSession struct {
	ID         uuid.UUID
	MentorID   uuid.UUID
	StudentID  uuid.UUID
	Start      time.Time
	End        time.Time
	Kind       string
	State      string
	MeetingURL *string
}

// MentoringActionItem is a compact open action item for the dashboard.
type MentoringActionItem struct {
	ID        uuid.UUID
	BookingID uuid.UUID
	Title     string
	State     string
	DueAt     *time.Time
	CreatedAt time.Time
}

// Dashboard is the composed learning dashboard.
type Dashboard struct {
	Activity          ActivitySummary
	Skills            []SkillState
	Recommendations   []AdvisorRecommendation
	UpcomingMentoring []MentoringSession
	OpenActionItems   []MentoringActionItem
}
