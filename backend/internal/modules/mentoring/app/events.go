package app

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Event types produced by mentoring (docs/BE/06-events-and-jobs.md §6).
const (
	EventBookingConfirmed    = "booking.confirmed"
	EventBookingCancelled    = "booking.cancelled"
	EventBookingCompleted    = "booking.completed"
	EventBookingNoShow       = "booking.no_show"
	EventActionItemCreated   = "action_item.created"
	EventActionItemCompleted = "action_item.completed"
)

// Event is the subset of the outbox envelope mentoring fills in.
type Event struct {
	ID          uuid.UUID
	Type        string
	Version     int
	OccurredAt  time.Time
	Aggregate   string
	AggregateID uuid.UUID
	AggVersion  int
	Data        []byte
	TraceID     string
}

// EventAppender writes a domain event inside the caller's transaction.
type EventAppender interface {
	Append(ctx context.Context, tx db.Tx, e Event) error
}

type bookingEventData struct {
	BookingID   uuid.UUID  `json:"bookingId"`
	MentorID    uuid.UUID  `json:"mentorId"`
	StudentID   uuid.UUID  `json:"studentId"`
	Start       time.Time  `json:"start"`
	End         time.Time  `json:"end"`
	MeetingURL  *string    `json:"meetingUrl,omitempty"`
	CancelledBy *uuid.UUID `json:"cancelledBy,omitempty"`
}

type bookingLifecycleEventData struct {
	BookingID uuid.UUID `json:"bookingId"`
	MentorID  uuid.UUID `json:"mentorId"`
	StudentID uuid.UUID `json:"studentId"`
}

type actionItemEventData struct {
	ActionItemID uuid.UUID  `json:"actionItemId"`
	BookingID    uuid.UUID  `json:"bookingId"`
	StudentID    uuid.UUID  `json:"studentId"`
	TopicID      *uuid.UUID `json:"topicId,omitempty"`
}

func newEventID() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.New()
	}
	return id
}

func newBookingEvent(eventType string, b domain.Booking, now time.Time, cancelledBy *uuid.UUID) Event {
	data, err := json.Marshal(bookingEventData{
		BookingID:   b.ID,
		MentorID:    b.MentorID,
		StudentID:   b.StudentID,
		Start:       b.Start,
		End:         b.End,
		MeetingURL:  b.MeetingURL,
		CancelledBy: cancelledBy,
	})
	if err != nil {
		panic("mentoring: marshal booking event: " + err.Error())
	}
	return Event{
		ID:          newEventID(),
		Type:        eventType,
		Version:     1,
		OccurredAt:  now.UTC(),
		Aggregate:   "booking",
		AggregateID: b.ID,
		AggVersion:  b.Version,
		Data:        data,
	}
}

func newBookingLifecycleEvent(eventType string, b domain.Booking, now time.Time) Event {
	data, err := json.Marshal(bookingLifecycleEventData{
		BookingID: b.ID,
		MentorID:  b.MentorID,
		StudentID: b.StudentID,
	})
	if err != nil {
		panic("mentoring: marshal booking lifecycle event: " + err.Error())
	}
	return Event{
		ID:          newEventID(),
		Type:        eventType,
		Version:     1,
		OccurredAt:  now.UTC(),
		Aggregate:   "booking",
		AggregateID: b.ID,
		AggVersion:  b.Version,
		Data:        data,
	}
}

func newActionItemCreatedEvent(id, bookingID, studentID uuid.UUID, topicID *uuid.UUID, now time.Time) Event {
	return newActionItemEvent(EventActionItemCreated, id, bookingID, studentID, topicID, now)
}

func newActionItemCompletedEvent(id, bookingID, studentID uuid.UUID, topicID *uuid.UUID, now time.Time) Event {
	return newActionItemEvent(EventActionItemCompleted, id, bookingID, studentID, topicID, now)
}

func newActionItemEvent(eventType string, id, bookingID, studentID uuid.UUID, topicID *uuid.UUID, now time.Time) Event {
	data, err := json.Marshal(actionItemEventData{
		ActionItemID: id,
		BookingID:    bookingID,
		StudentID:    studentID,
		TopicID:      topicID,
	})
	if err != nil {
		panic("mentoring: marshal action item event: " + err.Error())
	}
	return Event{
		ID:          newEventID(),
		Type:        eventType,
		Version:     1,
		OccurredAt:  now.UTC(),
		Aggregate:   "action_item",
		AggregateID: id,
		AggVersion:  1,
		Data:        data,
	}
}
