package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// ConsumerEraseUser handles user.purge for the mentoring module.
const ConsumerEraseUser = "mentoring.erase.user"

const eventUserPurge = "user.purge"

// UserEraser deletes mentoring module data inside the purge transaction.
type UserEraser interface {
	EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error
}

// SubscribePurge registers the mentoring erase.user consumer. Deletes are idempotent,
// so a repeated delivery is safe.
func SubscribePurge(reg *events.Registry, eraser UserEraser) error {
	return reg.Subscribe(eventUserPurge, ConsumerEraseUser, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			UserID uuid.UUID `json:"userId"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("mentoring: decode user.purge: %w", err)
		}
		if data.UserID == uuid.Nil {
			return fmt.Errorf("mentoring: user.purge has no user id")
		}
		if err := eraser.EraseUser(ctx, tx, data.UserID); err != nil {
			return fmt.Errorf("mentoring: erase user data: %w", err)
		}
		return nil
	})
}
