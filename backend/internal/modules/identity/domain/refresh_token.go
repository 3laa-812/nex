package domain

import (
	"time"

	"github.com/google/uuid"
)

// RefreshToken is one link in a rotation chain. Tokens are stored hashed; the
// plaintext exists only in the response to the client.
//
// Rotation (backend design §16): every use mints a new token in the same family
// and marks the old one used. Presenting an already-used token is treated as
// theft and revokes the whole family.
type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	FamilyID  uuid.UUID
	TokenHash []byte
	ExpiresAt time.Time
	UsedAt    *time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
	UserAgent *string
}

// RefreshTokenTTL is how long a refresh token stays valid. Rotation slides the
// window forward on every use.
const RefreshTokenTTL = 30 * 24 * time.Hour

// RefreshGraceWindow is how long after a rotation the previous token is still
// accepted. It exists because the BFF refreshes with a single flight and a
// browser may retry a request that already rotated the token; without a grace
// window that retry would look like reuse and log the user out.
// See docs/BE/04-api-contract.md §2 and the frontend contract items.
const RefreshGraceWindow = 30 * time.Second

// Usable reports whether the token can be exchanged at now, ignoring reuse.
func (t RefreshToken) Usable(now time.Time) error {
	switch {
	case t.RevokedAt != nil:
		return ErrTokenRevoked
	case !now.UTC().Before(t.ExpiresAt.UTC()):
		return ErrTokenExpired
	default:
		return nil
	}
}

// ReuseVerdict is what to do with a token that has already been used.
type ReuseVerdict int

// Reuse verdicts.
const (
	// ReuseGrace means the token was rotated within the grace window: the
	// client is retrying, so the request is served without revoking anything.
	ReuseGrace ReuseVerdict = iota
	// ReuseTheft means the token was used long ago: someone replayed it, so
	// the family must be revoked.
	ReuseTheft
)

// ClassifyReuse decides whether a used token is a benign retry or a replay.
// A token used inside the grace window is a retry; anything else is theft.
func ClassifyReuse(t RefreshToken, now time.Time) ReuseVerdict {
	if t.UsedAt != nil && now.UTC().Before(t.UsedAt.UTC().Add(RefreshGraceWindow)) {
		return ReuseGrace
	}
	return ReuseTheft
}

// NewRefreshToken builds a token row. The caller supplies the id, the family and
// the hash; the plaintext never reaches this layer.
func NewRefreshToken(id, userID, familyID uuid.UUID, hash []byte, now time.Time, userAgent *string) RefreshToken {
	at := now.UTC()
	return RefreshToken{
		ID:        id,
		UserID:    userID,
		FamilyID:  familyID,
		TokenHash: hash,
		ExpiresAt: at.Add(RefreshTokenTTL),
		CreatedAt: at,
		UserAgent: userAgent,
	}
}

// Rotated returns the successor token in the same family, and the token it
// replaces. The replaced token is marked used at now.
func (t RefreshToken) Rotated(nextID uuid.UUID, nextHash []byte, now time.Time, userAgent *string) (RefreshToken, RefreshToken) {
	used := t
	at := now.UTC()
	used.UsedAt = &at
	return used, NewRefreshToken(nextID, t.UserID, t.FamilyID, nextHash, now, userAgent)
}

// Revoked returns the token marked revoked at now.
func (t RefreshToken) Revoked(now time.Time) RefreshToken {
	at := now.UTC()
	out := t
	out.RevokedAt = &at
	return out
}
