// Package jobs runs Postgres-backed background jobs on River and connects the
// outbox relay to consumers (backend design §15, ADR-0002).
//
// The relay writes one job per (event, consumer) inside the claiming
// transaction. River guarantees the job runs at least once; the worker marks
// (consumer, event) processed in the same transaction as the effect, so a
// replay changes nothing.
package jobs

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// EventJobKind is the River job kind for every outbox event.
const EventJobKind = "platform.event"

// Queue names from docs/BE/06-events-and-jobs.md §4.
const (
	QueueCritical = "critical"
	QueueDefault  = "default"
	QueueBulk     = "bulk"
)

// EventArgs is the payload of one consumer job. It carries the whole event so
// the worker never reads the outbox table again.
type EventArgs struct {
	Consumer    string          `json:"consumer"`
	EventID     uuid.UUID       `json:"eventId"`
	Type        string          `json:"type"`
	Version     int             `json:"version"`
	OccurredAt  time.Time       `json:"occurredAt"`
	Aggregate   string          `json:"aggregate"`
	AggregateID uuid.UUID       `json:"aggregateId"`
	AggVersion  int             `json:"aggVersion"`
	Data        json.RawMessage `json:"data"`
	TraceID     string          `json:"traceId,omitempty"`
}

// Kind implements river.JobArgs. Do not rename it: stored jobs carry the name.
func (EventArgs) Kind() string { return EventJobKind }
