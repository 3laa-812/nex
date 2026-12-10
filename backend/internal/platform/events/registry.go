package events

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Handler applies one event for one consumer. It runs inside a transaction
// that also marks the event as processed, so it must be safe to run again
// after a crash and must not make a network call.
type Handler func(ctx context.Context, tx db.Tx, e Event) error

// Subscription binds a consumer name to its handler.
type Subscription struct {
	Consumer string
	Handler  Handler
}

// ErrDuplicateSubscription is returned when one consumer subscribes twice to
// the same event type.
var ErrDuplicateSubscription = errors.New("events: duplicate subscription")

// Registry maps event types to their consumers. Register subscriptions at
// startup, before the worker starts. Reads are safe concurrently.
type Registry struct {
	mu     sync.RWMutex
	byType map[string][]Subscription
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{byType: make(map[string][]Subscription)}
}

// Subscribe adds one consumer for one event type.
func (r *Registry) Subscribe(eventType, consumer string, h Handler) error {
	if eventType == "" || consumer == "" || h == nil {
		return fmt.Errorf("events: subscribe %q/%q: type, consumer and handler are required", eventType, consumer)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.byType[eventType] {
		if s.Consumer == consumer {
			return fmt.Errorf("%w: %s/%s", ErrDuplicateSubscription, eventType, consumer)
		}
	}
	r.byType[eventType] = append(r.byType[eventType], Subscription{Consumer: consumer, Handler: h})
	slices.SortFunc(r.byType[eventType], func(a, b Subscription) int {
		switch {
		case a.Consumer < b.Consumer:
			return -1
		case a.Consumer > b.Consumer:
			return 1
		default:
			return 0
		}
	})
	return nil
}

// Consumers returns the consumers of an event type, copied so callers cannot
// mutate the registry. An unknown type returns nil.
func (r *Registry) Consumers(eventType string) []Subscription {
	r.mu.RLock()
	defer r.mu.RUnlock()
	subs := r.byType[eventType]
	if len(subs) == 0 {
		return nil
	}
	return slices.Clone(subs)
}

// Types returns every registered event type, sorted.
func (r *Registry) Types() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.byType))
	for t := range r.byType {
		out = append(out, t)
	}
	slices.Sort(out)
	return out
}

// Missing returns the event types from produced that have no consumer.
// Call it at startup with the platform event catalog so a forgotten
// subscription fails fast instead of silently dropping events.
func (r *Registry) Missing(produced []string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var missing []string
	for _, t := range produced {
		if len(r.byType[t]) == 0 {
			missing = append(missing, t)
		}
	}
	return missing
}
