// Package domain is the learning entities.
package domain

import (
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
