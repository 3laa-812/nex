// Package realtime publishes room events on the WebSocket gateway bus.
package realtime

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/wsgateway"
)

// Publisher writes timer envelopes to the room channel through Redis pub/sub.
type Publisher struct {
	bus *wsgateway.RedisBus
}

// New returns a Publisher over bus.
func New(bus *wsgateway.RedisBus) *Publisher { return &Publisher{bus: bus} }

type timerData struct {
	SessionID   uuid.UUID  `json:"sessionId"`
	State       string     `json:"state"`
	StartedAt   *time.Time `json:"startedAt"`
	DurationSec int        `json:"durationSec"`
	ServerNow   time.Time  `json:"serverNow"`
}

// PublishTimer implements the rooms TimerPublisher port.
func (p *Publisher) PublishTimer(ctx context.Context, ev domain.TimerEvent) error {
	ch := wsgateway.RoomChannel(ev.RoomID)
	data, err := json.Marshal(timerData{
		SessionID:   ev.SessionID,
		State:       string(ev.State),
		StartedAt:   ev.StartedAt,
		DurationSec: ev.DurationSec,
		ServerNow:   ev.ServerNow,
	})
	if err != nil {
		return err
	}
	payload, err := json.Marshal(wsgateway.Envelope{T: "timer", Ch: ch, D: data})
	if err != nil {
		return err
	}
	return p.bus.Publish(ctx, ch, payload)
}

// PublishEviction implements the rooms AccessPublisher port.
func (p *Publisher) PublishEviction(ctx context.Context, roomID uuid.UUID, userID *uuid.UUID) error {
	payload, err := json.Marshal(wsgateway.EvictionEnvelope(roomID, userID))
	if err != nil {
		return err
	}
	return p.bus.Publish(ctx, wsgateway.RoomChannel(roomID), payload)
}
