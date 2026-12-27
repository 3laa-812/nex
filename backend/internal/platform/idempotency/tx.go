package idempotency

import (
	"context"
	"encoding/json"
	"sync/atomic"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Key carries the verified idempotency metadata for the active request so
// critical use cases can commit the response inside their own DB transaction (D-18).
type Key struct {
	UserID      uuid.UUID
	Key         string
	Route       string
	RequestHash []byte
	committed   atomic.Bool
}

// MarkCommitted records that the idempotency key was completed inside the
// handler's database transaction, so Middleware skips a second out-of-tx write.
func (k *Key) MarkCommitted() {
	if k != nil {
		k.committed.Store(true)
	}
}

// Committed reports whether the key was already completed inside a DB transaction.
func (k *Key) Committed() bool {
	return k != nil && k.committed.Load()
}

type keyContextKey struct{}

// WithKey attaches an idempotency Key to ctx.
func WithKey(ctx context.Context, k *Key) context.Context {
	return context.WithValue(ctx, keyContextKey{}, k)
}

// KeyFrom extracts the request's idempotency Key from ctx, if present.
func KeyFrom(ctx context.Context) (*Key, bool) {
	k, ok := ctx.Value(keyContextKey{}).(*Key)
	return k, ok && k != nil
}

// Completer persists a completed idempotency response inside an open transaction.
type Completer interface {
	CompleteTx(ctx context.Context, tx db.Tx, userID uuid.UUID, key string, status int, body []byte) error
}

// CompleteInTx completes the request's idempotency key inside tx when present.
// It is a safe no-op when no idempotency key is attached to ctx.
// Call this as the final write inside the business transaction so the business
// effect, outbox events, and replay payload commit atomically (D-18).
func CompleteInTx(ctx context.Context, tx db.Tx, completer Completer, status int, payload any) error {
	k, ok := KeyFrom(ctx)
	if !ok || completer == nil {
		return nil
	}
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			return err
		}
	}
	if err := completer.CompleteTx(ctx, tx, k.UserID, k.Key, status, body); err != nil {
		return err
	}
	k.MarkCommitted()
	return nil
}
