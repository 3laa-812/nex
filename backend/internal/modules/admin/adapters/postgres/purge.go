package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser removes the purged account id from moderation reports and clears
// reporter-written details. Report state is kept for moderation history.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	q := q(tx)
	if err := q.AnonymizeAdminReportsReporter(ctx, userID); err != nil {
		return err
	}
	return q.ClearAdminReportsHandler(ctx, &userID)
}
