package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// ConsumerEraseUser handles user.purge for the evidence module.
const ConsumerEraseUser = "evidence.erase.user"

const eventUserPurge = "user.purge"

// UserEraser deletes evidence module data inside the purge transaction.
type UserEraser interface {
	EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error
}

// SubscribePurge registers the evidence erase.user consumer. Deletes are idempotent,
// so a repeated delivery is safe.
func SubscribePurge(reg *events.Registry, eraser UserEraser) error {
	return reg.Subscribe(eventUserPurge, ConsumerEraseUser, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			UserID uuid.UUID `json:"userId"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("evidence: decode user.purge: %w", err)
		}
		if data.UserID == uuid.Nil {
			return fmt.Errorf("evidence: user.purge has no user id")
		}
		if err := eraser.EraseUser(ctx, tx, data.UserID); err != nil {
			return fmt.Errorf("evidence: erase user data: %w", err)
		}
		return nil
	})
}
