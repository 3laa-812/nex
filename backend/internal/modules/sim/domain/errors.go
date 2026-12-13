package domain

import "errors"

var (
	// ErrSimulationNotFound is returned when a simulation is missing.
	ErrSimulationNotFound = errors.New("simulation not found")
	// ErrRunNotFound is returned when a run is missing.
	ErrRunNotFound = errors.New("run not found")
	// ErrStepNotFound is returned when a step is missing.
	ErrStepNotFound = errors.New("step not found")
)
