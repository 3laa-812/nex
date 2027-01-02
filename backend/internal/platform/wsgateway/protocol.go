// Package wsgateway implements the WebSocket gateway protocol (04-api-contract
// §6): ticket auth, room hub actors, Redis fan-out, presence, limits and
// graceful drain.
package wsgateway

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Limits from the protocol contract.
const (
	MaxFrameBytes      = 4096
	SendBuffer         = 256
	MaxConnsPerUser    = 5
	RatePerSecond      = 10.0
	RateBurst          = 20.0
	PresenceTTL        = 60 * time.Second
	HeartbeatInterval  = 25 * time.Second
	ReplayLimit        = 200
	writeTimeout       = 5 * time.Second
	slowConsumerReason = "slow consumer"
	drainReason        = "service restart"
)

// Envelope is the wire format for every frame.
type Envelope struct {
	T   string          `json:"t"`
	ID  string          `json:"id,omitempty"`
	Seq int64           `json:"seq,omitempty"`
	Ch  string          `json:"ch,omitempty"`
	D   json.RawMessage `json:"d,omitempty"`
}

// SubscribeData is the payload of sub frames.
type SubscribeData struct {
	LastSeq *int64 `json:"lastSeq,omitempty"`
}

// AckData is the payload of ack frames.
type AckData struct {
	Seq int64 `json:"seq"`
}

// MessageData is the payload of msg frames from clients.
type MessageData struct {
	Kind     string `json:"kind"`
	Body     string `json:"body"`
	ClientID string `json:"clientId,omitempty"`
}

// PresenceData is the payload of presence frames.
type PresenceData struct {
	Joined []string `json:"joined"`
	Left   []string `json:"left"`
}

// ReconnectData tells a client how long to wait before reconnecting.
type ReconnectData struct {
	DelayMs int `json:"delayMs"`
}

// ErrorData is the payload of error frames.
type ErrorData struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// EventMessage is the message body carried in an event frame.
type EventMessage struct {
	ID        string    `json:"id"`
	RoomID    string    `json:"roomId"`
	Seq       int64     `json:"seq"`
	AuthorID  string    `json:"authorId"`
	Kind      string    `json:"kind"`
	Body      string    `json:"body"`
	ClientID  string    `json:"clientId"`
	CreatedAt time.Time `json:"createdAt"`
}

// RoomChannel returns the channel name of a room.
func RoomChannel(roomID uuid.UUID) string { return "room:" + roomID.String() }

// UserChannel returns the channel name of a user inbox.
func UserChannel(userID uuid.UUID) string { return "user:" + userID.String() }

func parseRoomChannel(ch string) (uuid.UUID, bool) {
	rest, ok := strings.CutPrefix(ch, "room:")
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(rest)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

func parseUserChannel(ch string) (uuid.UUID, bool) {
	rest, ok := strings.CutPrefix(ch, "user:")
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(rest)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

func mustRaw(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func messageEnvelope(channel string, m Message) Envelope {
	return Envelope{
		T:   "event",
		ID:  m.ID.String(),
		Seq: m.Seq,
		Ch:  channel,
		D: mustRaw(EventMessage{
			ID:        m.ID.String(),
			RoomID:    m.RoomID.String(),
			Seq:       m.Seq,
			AuthorID:  m.AuthorID.String(),
			Kind:      m.Kind,
			Body:      m.Body,
			ClientID:  m.ClientID.String(),
			CreatedAt: m.CreatedAt,
		}),
	}
}

// Message is a room message as the gateway sees it.
type Message struct {
	ID        uuid.UUID
	RoomID    uuid.UUID
	Seq       int64
	AuthorID  uuid.UUID
	Kind      string
	Body      string
	ClientID  uuid.UUID
	CreatedAt time.Time
}

// Port errors returned by a Rooms adapter.
var (
	ErrForbidden      = errors.New("wsgateway: forbidden")
	ErrInvalidMessage = errors.New("wsgateway: invalid message")
	ErrRoomNotFound   = errors.New("wsgateway: room not found")
)

// frameEvict is a control message between nodes. It is acted on, never
// forwarded to a client.
const frameEvict = "evict"

type evictData struct {
	UserID string `json:"userId,omitempty"`
}

// EvictionEnvelope tells every node to stop sending a room to one user, or to
// everyone when userID is nil.
func EvictionEnvelope(roomID uuid.UUID, userID *uuid.UUID) Envelope {
	var d evictData
	if userID != nil {
		d.UserID = userID.String()
	}
	return Envelope{T: frameEvict, Ch: RoomChannel(roomID), D: mustRaw(d)}
}
