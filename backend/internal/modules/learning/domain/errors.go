// Package domain is the learning entities.
package domain

import "errors"

// ErrProgressNotFound is returned when progress is missing.
var (
	ErrProgressNotFound = errors.New("learning: progress not found")
	// ErrVersionConflict is returned on stale version.
	ErrVersionConflict = errors.New("learning: version conflict")
)
