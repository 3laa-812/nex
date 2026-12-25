package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser deletes simulation data owned by the purged account.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	q := s.qtx(tx)
	if err := q.PurgeSimulationRuns(ctx, userID); err != nil {
		return err
	}
	return q.PurgeCareerFitReports(ctx, userID)
}
