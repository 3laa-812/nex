// Package ids generates primary keys. Every primary key is a UUIDv7
// (time-ordered, index-friendly), generated in Go (backend design §5).
package ids

import "github.com/google/uuid"

// Generator creates identifiers. Domain and application code take a Generator
// so tests can supply fixed ids. V7 is the production implementation.
type Generator interface {
	New() uuid.UUID
}

// V7 generates UUIDv7 values.
type V7 struct{}

// New returns a new UUIDv7.
func (V7) New() uuid.UUID { return New() }

// New returns a new UUIDv7. It panics only if the system random source
// fails, which is unrecoverable anyway.
func New() uuid.UUID { return uuid.Must(uuid.NewV7()) }
