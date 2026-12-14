package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Team is a group of students working on one mission.
type Team struct {
	ID          uuid.UUID
	MissionID   uuid.UUID
	Name        string
	CreatedBy   uuid.UUID
	MaxMembers  int
	MemberCount int
	CreatedAt   time.Time
}

// Team membership errors.
var (
	ErrTeamNotFound   = errors.New("mission: team not found")
	ErrTeamFull       = errors.New("mission: team is full")
	ErrNotTeamMember  = errors.New("mission: not a team member")
	ErrRosterFrozen   = errors.New("mission: team roster is frozen")
	ErrNotTeamMission = errors.New("mission: this mission does not use teams")
)
