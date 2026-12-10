package app

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
)

// Event types this module produces (docs/BE/06-events-and-jobs.md §6).
const (
	EventUserRegistered             = "user.registered"
	EventMentorApplicationSubmitted = "mentor.application.submitted"
	EventMentorApproved             = "mentor.approved"
	EventProfileUpdated             = "profile.updated"
	EventUserPurge                  = "user.purge"
)

// Aggregate names used in the envelope.
const (
	AggregateUser        = "user"
	AggregateApplication = "mentor_application"
)

// EventUserRegisteredData is the payload of user.registered.
type EventUserRegisteredData struct {
	UserID uuid.UUID `json:"userId"`
	Locale string    `json:"locale"`
}

// EventMentorApplicationSubmittedData is the payload of
// mentor.application.submitted.
type EventMentorApplicationSubmittedData struct {
	ApplicationID uuid.UUID `json:"applicationId"`
	UserID        uuid.UUID `json:"userId"`
}

// EventMentorApprovedData is the payload of mentor.approved.
type EventMentorApprovedData struct {
	UserID        uuid.UUID `json:"userId"`
	ApplicationID uuid.UUID `json:"applicationId"`
}

// EventProfileUpdatedData is the payload of profile.updated. Kind is
// "student" or "mentor".
type EventProfileUpdatedData struct {
	UserID uuid.UUID `json:"userId"`
	Kind   string    `json:"kind"`
}

// EventUserPurgeData is the payload of user.purge.
type EventUserPurgeData struct {
	UserID uuid.UUID `json:"userId"`
}

// Profile kinds carried by profile.updated.
const (
	ProfileKindStudent = "student"
	ProfileKindMentor  = "mentor"
)

// newEvent builds an envelope with a fresh id and the given aggregate version.
func newEvent(id uuid.UUID, eventType string, aggregate string, aggregateID uuid.UUID, version int, now time.Time, data any) Event {
	raw, err := json.Marshal(data)
	if err != nil {
		// The payloads above are plain structs of ids and strings; a marshal
		// failure means the type was changed to something unsupported, which is
		// a programming error worth failing loudly on at the call site.
		panic("identity: marshal " + eventType + " payload: " + err.Error())
	}
	return Event{
		ID:          id,
		Type:        eventType,
		Version:     1,
		OccurredAt:  now.UTC(),
		Aggregate:   aggregate,
		AggregateID: aggregateID,
		AggVersion:  version,
		Data:        raw,
	}
}

// UserRegistered is emitted when a first sign-in creates an account.
func UserRegistered(eventID, userID uuid.UUID, locale domain.Locale, now time.Time) Event {
	return newEvent(eventID, EventUserRegistered, AggregateUser, userID, 1, now,
		EventUserRegisteredData{UserID: userID, Locale: string(locale)})
}

// MentorApplicationSubmitted is emitted when an application enters the queue.
func MentorApplicationSubmitted(eventID, applicationID, userID uuid.UUID, now time.Time) Event {
	return newEvent(eventID, EventMentorApplicationSubmitted, AggregateApplication, applicationID, 1, now,
		EventMentorApplicationSubmittedData{ApplicationID: applicationID, UserID: userID})
}

// MentorApproved is emitted when an admin approves an application. It is the
// event the search index and the notification inbox listen to.
func MentorApproved(eventID, applicationID, userID uuid.UUID, now time.Time) Event {
	return newEvent(eventID, EventMentorApproved, AggregateApplication, applicationID, 2, now,
		EventMentorApprovedData{UserID: userID, ApplicationID: applicationID})
}

// ProfileUpdated is emitted after a student or mentor profile write, so caches
// and search documents can be invalidated.
func ProfileUpdated(eventID, userID uuid.UUID, kind string, version int, now time.Time) Event {
	return newEvent(eventID, EventProfileUpdated, AggregateUser, userID, version, now,
		EventProfileUpdatedData{UserID: userID, Kind: kind})
}

// UserPurge is emitted when a deleted account passes its grace period.
func UserPurge(eventID, userID uuid.UUID, now time.Time) Event {
	return newEvent(eventID, EventUserPurge, AggregateUser, userID, 1, now,
		EventUserPurgeData{UserID: userID})
}
