// Package domain is the mission entities.
package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// LocalizedText is authored text in the supported locales.
type LocalizedText map[string]string

// Kind is individual or team.
type Kind string

// Mission kinds.
const (
	KindIndividual Kind = "individual"
	KindTeam       Kind = "team"
)

// DeliverableType is the kind of evidence a mission asks for.
type DeliverableType string

// Deliverable types.
const (
	DeliverableRepo     DeliverableType = "repo"
	DeliverableDocument DeliverableType = "document"
	DeliverableDemo     DeliverableType = "demo"
	DeliverableFile     DeliverableType = "file"
)

// Deliverable is one required mission output.
type Deliverable struct {
	Key      string          `json:"key"`
	Type     DeliverableType `json:"type"`
	Required bool            `json:"required"`
}

// Mission is a published mission.
type Mission struct {
	ID           uuid.UUID
	Slug         string
	TrackID      *uuid.UUID
	Title        LocalizedText
	Brief        LocalizedText
	Kind         Kind
	TeamMin      int
	TeamMax      int
	Difficulty   int
	EstHours     int
	SkillIDs     []uuid.UUID
	RubricID     uuid.UUID
	Deliverables []Deliverable
}

// Enrollment is one student's enrollment in a mission.
type Enrollment struct {
	ID        uuid.UUID
	MissionID uuid.UUID
	StudentID uuid.UUID
	TeamID    *uuid.UUID
	State     string
	CreatedAt time.Time
}

// Errors returned by the domain and the store.
var (
	ErrNotFound    = errors.New("mission: not found")
	ErrKindInvalid = errors.New("mission: invalid kind")
)

// Validate checks the mission invariants that do not need I/O.
func (m Mission) Validate() error {
	if strings.TrimSpace(m.Slug) == "" {
		return errors.New("mission: slug is required")
	}
	switch m.Kind {
	case KindIndividual, KindTeam:
	default:
		return ErrKindInvalid
	}
	if m.TeamMin < 1 || m.TeamMax < m.TeamMin {
		return errors.New("mission: invalid team size")
	}
	if m.Difficulty < 1 || m.Difficulty > 3 {
		return errors.New("mission: difficulty must be 1 to 3")
	}
	if m.EstHours < 1 {
		return errors.New("mission: est_hours must be positive")
	}
	if m.RubricID == uuid.Nil {
		return errors.New("mission: rubric is required")
	}
	for _, d := range m.Deliverables {
		if strings.TrimSpace(d.Key) == "" {
			return errors.New("mission: deliverable key is required")
		}
		switch d.Type {
		case DeliverableRepo, DeliverableDocument, DeliverableDemo, DeliverableFile:
		default:
			return errors.New("mission: invalid deliverable type")
		}
	}
	return nil
}
