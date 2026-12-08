// Package ids generates primary keys. Every primary key is a UUIDv7
// (time-ordered, index-friendly), generated in Go (backend design §5).
package ids

import "github.com/google/uuid"

// New returns a new UUIDv7. It panics only if the system random source
// fails, which is unrecoverable anyway.
func New() uuid.UUID { return uuid.Must(uuid.NewV7()) }
