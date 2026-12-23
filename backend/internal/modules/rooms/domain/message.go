package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// MessageKind is the kind of room message.
type MessageKind string

// Message kinds.
const (
	MessageChat    MessageKind = "chat"
	MessageGoal    MessageKind = "goal"
	MessageCheckin MessageKind = "checkin"
	MessageSystem  MessageKind = "system"
)

// MaxMessageLength is the character limit of a message body.
const MaxMessageLength = 2000

// Valid reports whether the kind is known.
func (k MessageKind) Valid() bool {
	switch k {
	case MessageChat, MessageGoal, MessageCheckin, MessageSystem:
		return true
	}
	return false
}

// Message is one message in a room, ordered by Seq.
type Message struct {
	ID        uuid.UUID
	RoomID    uuid.UUID
	Seq       int64
	AuthorID  uuid.UUID
	Kind      MessageKind
	Body      string
	ClientID  uuid.UUID
	CreatedAt time.Time
}

// ValidateMessage checks kind and body before it reaches the store.
func ValidateMessage(kind MessageKind, body string) error {
	if !kind.Valid() {
		return ErrInvalidMessage
	}
	trimmed := strings.TrimSpace(body)
	if trimmed == "" || len([]rune(trimmed)) > MaxMessageLength {
		return ErrInvalidMessage
	}
	return nil
}

// Sentinel errors of room messages.
var (
	ErrNotMember      = errors.New("rooms: user is not a member")
	ErrInvalidMessage = errors.New("rooms: invalid message")
)
