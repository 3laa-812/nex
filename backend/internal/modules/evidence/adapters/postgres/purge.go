package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser deletes the purged student's evidence and projections, and clears
// the id where the account reviewed another student's evidence.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	q := s.q.WithTx(tx)
	if err := q.SetEvidencePurgeUser(ctx, userID.String()); err != nil {
		return err
	}
	if err := q.PurgeEvidenceItems(ctx, userID); err != nil {
		return err
	}
	if err := q.EraseEvidenceReviewer(ctx, &userID); err != nil {
		return err
	}
	if err := q.PurgeSkillConfidence(ctx, userID); err != nil {
		return err
	}
	return q.PurgeProfileSettings(ctx, userID)
}
