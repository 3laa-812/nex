package app

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// Outbox event types produced by rooms (06-events-and-jobs §6).
const (
	EventRoomCreated      = "room.created"
	EventRoomSessionEnded = "room.session.ended"
	eventSchemaVersion    = 1
)

// EventAppender is the outbox port; it appends inside the caller's transaction.
type EventAppender interface {
	Append(ctx context.Context, tx db.Tx, e events.Event) error
}

type roomCreatedData struct {
	RoomID uuid.UUID `json:"roomId"`
	Kind   string    `json:"kind"`
}

type sessionAttendeeData struct {
	UserID  uuid.UUID `json:"userId"`
	Minutes int       `json:"minutes"`
}

type roomSessionEndedData struct {
	SessionID uuid.UUID             `json:"sessionId"`
	RoomID    uuid.UUID             `json:"roomId"`
	Attendees []sessionAttendeeData `json:"attendees"`
}

func roomCreatedEvent(room domain.Room, now time.Time) events.Event {
	data, _ := json.Marshal(roomCreatedData{RoomID: room.ID, Kind: string(room.Kind)})
	return events.Event{
		ID:          uuid.New(),
		Type:        EventRoomCreated,
		Version:     eventSchemaVersion,
		OccurredAt:  now.UTC(),
		Aggregate:   "room",
		AggregateID: room.ID,
		AggVersion:  1,
		Data:        data,
	}
}

func roomSessionEndedEvent(session domain.Session, attendees []domain.Attendee, now time.Time) events.Event {
	rows := make([]sessionAttendeeData, 0, len(attendees))
	for _, a := range attendees {
		rows = append(rows, sessionAttendeeData{UserID: a.UserID, Minutes: a.Minutes})
	}
	data, _ := json.Marshal(roomSessionEndedData{
		SessionID: session.ID,
		RoomID:    session.RoomID,
		Attendees: rows,
	})
	return events.Event{
		ID:          uuid.New(),
		Type:        EventRoomSessionEnded,
		Version:     eventSchemaVersion,
		OccurredAt:  now.UTC(),
		Aggregate:   "room_session",
		AggregateID: session.ID,
		AggVersion:  1,
		Data:        data,
	}
}
