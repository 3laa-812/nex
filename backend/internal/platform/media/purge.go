package media

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// ConsumerEraseUser handles user.purge for platform media objects (D-05).
const ConsumerEraseUser = "platform.media.erase.user"

// PurgeRepo lists and marks media objects deleted during user purge.
type PurgeRepo interface {
	ListByOwner(ctx context.Context, tx db.Tx, ownerID uuid.UUID) ([]Object, error)
	MarkDeletedTx(ctx context.Context, tx db.Tx, id uuid.UUID) error
}

// SubscribePurge registers the media object-storage deletion consumer for
// user.purge. Every owned object and thumbnail is deleted from object storage
// before marking the row deleted; storage errors cause the consumer to fail so
// the job retries and never silently finishes with private files remaining.
func SubscribePurge(reg *events.Registry, repo PurgeRepo, store ObjectDeleter, log *slog.Logger) error {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return reg.Subscribe("user.purge", ConsumerEraseUser, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			UserID uuid.UUID `json:"userId"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("media: decode user.purge: %w", err)
		}
		if data.UserID == uuid.Nil {
			return fmt.Errorf("media: user.purge has no user id")
		}
		objects, err := repo.ListByOwner(ctx, tx, data.UserID)
		if err != nil {
			return err
		}
		for _, obj := range objects {
			if store != nil {
				if obj.ObjectKey != "" {
					if err := deleteIgnoreMissing(ctx, store, obj.ObjectKey); err != nil {
						return fmt.Errorf("media: purge delete %s: %w", obj.ID, err)
					}
				}
				if obj.ThumbnailKey != nil && *obj.ThumbnailKey != "" {
					if err := deleteIgnoreMissing(ctx, store, *obj.ThumbnailKey); err != nil {
						return fmt.Errorf("media: purge delete thumbnail %s: %w", obj.ID, err)
					}
				}
			}
			if err := repo.MarkDeletedTx(ctx, tx, obj.ID); err != nil {
				return err
			}
		}
		log.InfoContext(ctx, "media: purged user objects", "user_id", data.UserID, "count", len(objects))
		return nil
	})
}

func deleteIgnoreMissing(ctx context.Context, store ObjectDeleter, key string) error {
	err := store.Delete(ctx, key)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}
