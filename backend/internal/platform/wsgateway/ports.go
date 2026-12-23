package wsgateway

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/wsticket"
)

// Rooms is the room use-case port the gateway needs. The command wires the
// rooms module adapter into it.
type Rooms interface {
	IsMember(ctx context.Context, roomID, userID uuid.UUID) (bool, error)
	SendMessage(ctx context.Context, authorID, roomID uuid.UUID, kind, body string, clientID uuid.UUID) (Message, error)
	ListMessages(ctx context.Context, callerID, roomID uuid.UUID, afterSeq int64, limit int) ([]Message, error)
}

// Tickets redeems single-use WebSocket tickets.
type Tickets interface {
	Redeem(ctx context.Context, value string) (wsticket.Claim, error)
}

// Bus fans events out across gateway nodes.
type Bus interface {
	Publish(ctx context.Context, channel string, payload []byte) error
	Subscribe(ctx context.Context, channel string, handler func([]byte)) (func(), error)
}

// PresenceStore tracks which users are present in a room with a TTL.
type PresenceStore interface {
	// Join marks the user present and reports whether they were not present
	// before.
	Join(ctx context.Context, roomID, userID uuid.UUID) (bool, error)
	// Leave removes the user and reports whether they were present.
	Leave(ctx context.Context, roomID, userID uuid.UUID) (bool, error)
	Heartbeat(ctx context.Context, roomID, userID uuid.UUID) error
}
