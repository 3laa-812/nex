// Package events defines the domain-event envelope and the in-process
// subscription registry that turns outbox rows into consumer jobs.
//
// Producers never publish directly. They append to the outbox inside their
// transaction and the worker relay dispatches the event to every subscribed
// consumer (backend design §15).
package events

import (
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

// Envelope field names are the wire contract (docs/BE/06-events-and-jobs.md §2).
// The JSON tags are used only when an event is serialized into a job payload.

// ErrInvalidEvent is returned when an event misses a required field.
var ErrInvalidEvent = errors.New("events: invalid event")

// Event is one domain event. Type is "module.noun.verb" in lower case with
// dots, for example "booking.confirmed".
type Event struct {
	// ID identifies the event and is also the consumer dedupe key.
	ID uuid.UUID `json:"id"`
	// Type is the event name, for example "submission.created".
	Type string `json:"type"`
	// Version is the schema version of this event type.
	Version int `json:"version"`
	// OccurredAt is when the change happened. Defaults to the insert time.
	OccurredAt time.Time `json:"occurredAt,omitzero"`
	// Aggregate is the aggregate kind, for example "booking".
	Aggregate string `json:"aggregate"`
	// AggregateID is the id of the aggregate instance.
	AggregateID uuid.UUID `json:"aggregateId"`
	// AggVersion is the aggregate version after the change. Consumers ignore
	// an event older than what they already applied.
	AggVersion int `json:"aggVersion"`
	// Data carries ids and small facts. It is a public contract.
	Data json.RawMessage `json:"data"`
	// TraceID links the event to the request that produced it.
	TraceID string `json:"traceId,omitempty"`
	// Sequence is the outbox row sequence, assigned by the database.
	Sequence int64 `json:"-"`
}

// Validate checks the fields every event must carry.
func (e Event) Validate() error {
	switch {
	case e.ID == uuid.Nil:
		return errors.Join(ErrInvalidEvent, errors.New("id is required"))
	case e.Type == "":
		return errors.Join(ErrInvalidEvent, errors.New("type is required"))
	case e.Aggregate == "":
		return errors.Join(ErrInvalidEvent, errors.New("aggregate is required"))
	case e.AggregateID == uuid.Nil:
		return errors.Join(ErrInvalidEvent, errors.New("aggregate id is required"))
	case e.Version < 1 || e.Version > math.MaxInt16:
		return errors.Join(ErrInvalidEvent, errors.New("version must be between 1 and 32767"))
	case e.AggVersion < 0 || e.AggVersion > math.MaxInt32:
		return errors.Join(ErrInvalidEvent, errors.New("aggregate version must fit in int4"))
	}
	return nil
}
