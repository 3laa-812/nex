package events

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

func noopHandler(context.Context, db.Tx, Event) error { return nil }

func TestEventValidate(t *testing.T) {
	ok := Event{
		ID:          uuid.Must(uuid.NewV7()),
		Type:        "submission.created",
		Version:     1,
		Aggregate:   "submission",
		AggregateID: uuid.Must(uuid.NewV7()),
		AggVersion:  1,
		Data:        json.RawMessage(`{"id":"x"}`),
	}
	tests := []struct {
		name    string
		mutate  func(*Event)
		wantErr bool
	}{
		{"valid", func(*Event) {}, false},
		{"missing id", func(e *Event) { e.ID = uuid.Nil }, true},
		{"missing type", func(e *Event) { e.Type = "" }, true},
		{"missing aggregate", func(e *Event) { e.Aggregate = "" }, true},
		{"missing aggregate id", func(e *Event) { e.AggregateID = uuid.Nil }, true},
		{"zero version", func(e *Event) { e.Version = 0 }, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := ok
			tc.mutate(&e)
			err := e.Validate()
			if tc.wantErr {
				require.ErrorIs(t, err, ErrInvalidEvent)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestEventJSONEnvelope(t *testing.T) {
	e := Event{
		ID:          uuid.MustParse("018f0000-0000-7000-8000-000000000001"),
		Type:        "booking.confirmed",
		Version:     1,
		OccurredAt:  time.Date(2027, 1, 10, 10, 0, 0, 0, time.UTC),
		Aggregate:   "booking",
		AggregateID: uuid.MustParse("018f0000-0000-7000-8000-000000000002"),
		AggVersion:  3,
		Data:        json.RawMessage(`{"bookingId":"b1"}`),
	}
	raw, err := json.Marshal(e)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"id":"018f0000-0000-7000-8000-000000000001",
		"type":"booking.confirmed",
		"version":1,
		"occurredAt":"2027-01-10T10:00:00Z",
		"aggregate":"booking",
		"aggregateId":"018f0000-0000-7000-8000-000000000002",
		"aggVersion":3,
		"data":{"bookingId":"b1"}
	}`, string(raw))
}

func TestRegistrySubscribe(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.Subscribe("a.b", "z.consumer", noopHandler))
	require.NoError(t, r.Subscribe("a.b", "a.consumer", noopHandler))
	require.NoError(t, r.Subscribe("c.d", "a.consumer", noopHandler))

	require.ErrorIs(t, r.Subscribe("a.b", "a.consumer", noopHandler), ErrDuplicateSubscription)
	require.Error(t, r.Subscribe("", "x", noopHandler))
	require.Error(t, r.Subscribe("x.y", "", noopHandler))
	require.Error(t, r.Subscribe("x.y", "x", nil))

	subs := r.Consumers("a.b")
	require.Len(t, subs, 2)
	// Consumers are sorted so dispatch order is stable.
	require.Equal(t, "a.consumer", subs[0].Consumer)
	require.Equal(t, "z.consumer", subs[1].Consumer)

	require.Nil(t, r.Consumers("nope"))
	require.Equal(t, []string{"a.b", "c.d"}, r.Types())

	// The returned slice is a copy.
	subs[0].Consumer = "mutated"
	require.Equal(t, "a.consumer", r.Consumers("a.b")[0].Consumer)
}

func TestRegistryMissing(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.Subscribe("a.b", "c1", noopHandler))
	require.Equal(t, []string{"c.d"}, r.Missing([]string{"a.b", "c.d"}))
	require.Empty(t, r.Missing([]string{"a.b"}))
}

func TestRegistryConcurrentSubscribe(t *testing.T) {
	r := NewRegistry()
	const n = 50
	done := make(chan error, n)
	for i := range n {
		go func(i int) {
			done <- r.Subscribe("a.b", fmt.Sprintf("consumer-%d", i), noopHandler)
		}(i)
	}
	for range n {
		require.NoError(t, <-done)
	}
	require.Len(t, r.Consumers("a.b"), n)
}
