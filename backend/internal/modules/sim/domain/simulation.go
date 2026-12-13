// Package domain is the sim entities.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// LocalizedText is a map of locale to text.
type LocalizedText map[string]string

// Option is one choice in a simulation step.
type Option struct {
	ID    string        `json:"id"`
	Label LocalizedText `json:"label"`
}

// Step is one scripted step of a simulation.
type Step struct {
	ID           uuid.UUID             `json:"id"`
	SimulationID uuid.UUID             `json:"simulationId"`
	Position     int                   `json:"position"`
	Prompt       LocalizedText         `json:"prompt"`
	Options      []Option              `json:"options"`
	SkillWeights map[uuid.UUID]float64 `json:"skillWeights"`
}

// Simulation is a scripted simulation.
type Simulation struct {
	ID      uuid.UUID     `json:"id"`
	Slug    string        `json:"slug"`
	TrackID *uuid.UUID    `json:"trackId,omitempty"`
	Title   LocalizedText `json:"title"`
	Summary LocalizedText `json:"summary"`
	Status  string        `json:"status"`
	Version int           `json:"version"`
	Steps   []Step        `json:"steps"`
}

// RunStatus is the state of a simulation run.
type RunStatus string

// Run statuses.
const (
	RunInProgress RunStatus = "in_progress"
	RunCompleted  RunStatus = "completed"
	RunAbandoned  RunStatus = "abandoned"
)

// Run is one user's execution of a simulation.
type Run struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"userId"`
	SimulationID uuid.UUID  `json:"simulationId"`
	Status       RunStatus  `json:"status"`
	Score        int        `json:"score"`
	StartedAt    time.Time  `json:"startedAt"`
	CompletedAt  *time.Time `json:"completedAt,omitempty"`
}

// RunStep records one step choice in a run.
type RunStep struct {
	ID           uuid.UUID      `json:"id"`
	RunID        uuid.UUID      `json:"runId"`
	StepID       uuid.UUID      `json:"stepId"`
	ClientStepID string         `json:"clientStepId"`
	Choice       string         `json:"choice"`
	Result       map[string]any `json:"result"`
	CreatedAt    time.Time      `json:"createdAt"`
}

// Reflection is a post-run reflection.
type Reflection struct {
	ID        uuid.UUID `json:"id"`
	RunID     uuid.UUID `json:"runId"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

// CareerFitItem is one skill score in a career fit projection.
type CareerFitItem struct {
	SkillID uuid.UUID `json:"skillId"`
	Score   float64   `json:"score"`
}

// CareerFit is the projection.
type CareerFit struct {
	Items []CareerFitItem `json:"items"`
}
