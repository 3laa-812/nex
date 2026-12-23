// Package domain holds the rooms entities and rules (05-domain-rules §10).
package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// RoomKind is the kind of room.
type RoomKind string

// Room kinds.
const (
	KindFocus         RoomKind = "focus"
	KindStudy         RoomKind = "study"
	KindMission       RoomKind = "mission"
	KindMockInterview RoomKind = "mock_interview"
)

// Valid reports whether the kind is known.
func (k RoomKind) Valid() bool {
	switch k {
	case KindFocus, KindStudy, KindMission, KindMockInterview:
		return true
	}
	return false
}

// Visibility is who can see and join a room.
type Visibility string

// Room visibility values.
const (
	VisibilityPublic Visibility = "public"
	VisibilityInvite Visibility = "invite"
)

// Valid reports whether the visibility is known.
func (v Visibility) Valid() bool {
	return v == VisibilityPublic || v == VisibilityInvite
}

// RoomStatus is the lifecycle state of a room.
type RoomStatus string

// Room statuses.
const (
	StatusOpen   RoomStatus = "open"
	StatusClosed RoomStatus = "closed"
)

// MemberRole is a member's role in a room.
type MemberRole string

// Member roles.
const (
	RoleHost   MemberRole = "host"
	RoleMember MemberRole = "member"
)

// Capacity limits.
const (
	MinCapacity = 2
	MaxCapacity = 50
)

// MaxRoomsPerUser is the number of rooms one user may be in at once.
const MaxRoomsPerUser = 3

// Room is one study or collaboration room.
type Room struct {
	ID          uuid.UUID
	OwnerID     uuid.UUID
	Kind        RoomKind
	Title       string
	Subject     json.RawMessage
	Visibility  Visibility
	InviteCode  *string
	Capacity    int
	MemberCount int
	Status      RoomStatus
	Schedule    json.RawMessage
	Version     int
	CreatedAt   time.Time
}

// CreateInput is the validated input to create a room.
type CreateInput struct {
	Kind       RoomKind
	Title      string
	Capacity   int
	Visibility Visibility
	Subject    json.RawMessage
}

// Normalize applies defaults to empty fields.
func (in CreateInput) Normalize() CreateInput {
	if in.Visibility == "" {
		in.Visibility = VisibilityPublic
	}
	if len(in.Subject) == 0 || string(in.Subject) == "null" {
		in.Subject = json.RawMessage(`{}`)
	}
	return in
}

// Validate checks the room input before it reaches the store.
func (in CreateInput) Validate() error {
	if !in.Kind.Valid() {
		return ErrInvalidRoom
	}
	title := strings.TrimSpace(in.Title)
	if title == "" || len([]rune(title)) > 120 {
		return ErrInvalidRoom
	}
	if in.Capacity < MinCapacity || in.Capacity > MaxCapacity {
		return ErrInvalidRoom
	}
	if !in.Visibility.Valid() {
		return ErrInvalidRoom
	}
	if len(in.Subject) > 0 && !json.Valid(in.Subject) {
		return ErrInvalidRoom
	}
	return nil
}

// Sentinel errors of the rooms domain.
var (
	ErrRoomNotFound    = errors.New("rooms: room not found")
	ErrRoomFull        = errors.New("rooms: room is full")
	ErrTooManyRooms    = errors.New("rooms: user is in too many rooms")
	ErrRoomClosed      = errors.New("rooms: room is closed")
	ErrHostCannotLeave = errors.New("rooms: host cannot leave the room")
	ErrInvalidRoom     = errors.New("rooms: invalid room input")
)
