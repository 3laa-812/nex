package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// ClaimDigestDelivery records a weekly digest delivery slot atomically.
// It returns false when a digest was already sent for (userID, periodKey) (D-09).
func (s *Store) ClaimDigestDelivery(ctx context.Context, tx db.Tx, userID uuid.UUID, periodKey, locale string) (bool, error) {
	tag, err := tx.Exec(ctx, `
		INSERT INTO notify.digest_deliveries (user_id, period_key, locale)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, period_key) DO NOTHING
	`, userID, periodKey, locale)
	if err != nil {
		return false, fmt.Errorf("notify: claim digest delivery: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}
