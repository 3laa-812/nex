package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// ConsumerEraseUser handles user.purge for the search module.
const ConsumerEraseUser = "search.erase.user"

const eventUserPurge = "user.purge"

// SubscribePurge registers the search erase.user consumer. It removes the
// deleted mentor's search document inside the purge transaction.
func SubscribePurge(reg *events.Registry) error {
	return reg.Subscribe(eventUserPurge, ConsumerEraseUser, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			UserID uuid.UUID `json:"userId"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("search: decode user.purge: %w", err)
		}
		if data.UserID == uuid.Nil {
			return fmt.Errorf("search: user.purge has no user id")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM search.mentor_docs WHERE mentor_id = $1`, data.UserID); err != nil {
			return fmt.Errorf("search: erase mentor doc: %w", err)
		}
		return nil
	})
}
