package domain

import "errors"

var (
	// ErrSimulationNotFound is returned when a simulation is missing.
	ErrSimulationNotFound = errors.New("simulation not found")
	// ErrRunNotFound is returned when a run is missing.
	ErrRunNotFound = errors.New("run not found")
	// ErrRunNotActive is returned when a run is completed or abandoned.
	ErrRunNotActive = errors.New("run is not in progress")
	// ErrRunNotCompleted is returned when a reflection targets an open run.
	ErrRunNotCompleted = errors.New("run is not completed")
	// ErrStepNotFound is returned when a step is missing.
	ErrStepNotFound = errors.New("step not found")
	// ErrStepOutOfOrder is returned when a decision does not follow the script.
	ErrStepOutOfOrder = errors.New("step is not reachable from the previous decision")
	// ErrInvalidChoice is returned when the choice is not an option of the step.
	ErrInvalidChoice = errors.New("invalid choice")
	// ErrTerminalNotReached is returned when complete is called early.
	ErrTerminalNotReached = errors.New("run has not reached a terminal step")
	// ErrScriptInvalid is returned when a simulation script is malformed.
	ErrScriptInvalid = errors.New("simulation script is invalid")
)
