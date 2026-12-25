package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser deletes catalog data owned by the purged account.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	return q(tx).PurgeRoadmapFlags(ctx, userID)
}
