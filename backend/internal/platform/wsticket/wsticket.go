// Package wsticket issues and redeems single-use WebSocket tickets (backend
// design §12). A ticket lives in Redis for 60 seconds and is bound to a user,
// so the socket handshake never carries the long-lived access token.
package wsticket

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// TTL is how long a minted ticket is valid for (design §12).
const TTL = 60 * time.Second

// ticketBytes is the entropy of a ticket value: 256 bits, so it cannot be
// guessed before it expires.
const ticketBytes = 32

// ErrNotFound means the ticket is unknown, already used, or expired.
var ErrNotFound = errors.New("wsticket: ticket not found")

// Claim is what a valid ticket resolves to. RoomID is set for a room socket,
// nil for the user's personal socket.
type Claim struct {
	UserID    uuid.UUID  `json:"userId"`
	RoomID    *uuid.UUID `json:"roomId,omitempty"`
	IssuedAt  time.Time  `json:"issuedAt"`
	ExpiresAt time.Time  `json:"expiresAt"`
}

// Ticket is a minted ticket and when it stops being valid.
type Ticket struct {
	Value     string
	ExpiresAt time.Time
}

// Store is the single-use backend. Take removes the key and returns its value
// in one atomic step, so two connections cannot redeem the same ticket.
type Store interface {
	Put(ctx context.Context, key, value string, ttl time.Duration) error
	// Take returns ErrNotFound when the key does not exist.
	Take(ctx context.Context, key string) (string, error)
}

// Clock is the time source, so tests control expiry.
type Clock interface {
	Now() time.Time
}

// Issuer mints tickets and redeems them.
type Issuer struct {
	store Store
	clock Clock
}

// NewIssuer returns an issuer over store. A nil store makes Issue fail.
func NewIssuer(store Store, clock Clock) *Issuer {
	return &Issuer{store: store, clock: clock}
}

func (i *Issuer) key(value string) string { return "ws:tk:" + value }

// Issue mints a ticket for the claim and stores it for TTL.
func (i *Issuer) Issue(ctx context.Context, c Claim) (Ticket, error) {
	if i.store == nil {
		return Ticket{}, errors.New("wsticket: store is not configured")
	}
	raw := make([]byte, ticketBytes)
	if _, err := rand.Read(raw); err != nil {
		return Ticket{}, fmt.Errorf("wsticket: generate value: %w", err)
	}
	now := i.clock.Now().UTC()
	c.IssuedAt = now
	c.ExpiresAt = now.Add(TTL)

	value := base64.RawURLEncoding.EncodeToString(raw)
	payload, err := json.Marshal(c)
	if err != nil {
		return Ticket{}, fmt.Errorf("wsticket: encode claim: %w", err)
	}
	if err := i.store.Put(ctx, i.key(value), string(payload), TTL); err != nil {
		return Ticket{}, fmt.Errorf("wsticket: store: %w", err)
	}
	return Ticket{Value: value, ExpiresAt: c.ExpiresAt}, nil
}

// Redeem consumes a ticket. The second redemption of the same value fails, so
// a leaked ticket is good for at most one connection.
func (i *Issuer) Redeem(ctx context.Context, value string) (Claim, error) {
	if value == "" {
		return Claim{}, ErrNotFound
	}
	if i.store == nil {
		return Claim{}, errors.New("wsticket: store is not configured")
	}
	raw, err := i.store.Take(ctx, i.key(value))
	if err != nil {
		return Claim{}, err
	}
	var c Claim
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return Claim{}, fmt.Errorf("wsticket: decode claim: %w", err)
	}
	if !i.clock.Now().UTC().Before(c.ExpiresAt) {
		return Claim{}, ErrNotFound
	}
	return c, nil
}
