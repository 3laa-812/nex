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

// ListDigestOptInUsers returns users who explicitly opted into the weekly email
// digest (`digest.weekly` / `email` / `enabled = true`) (D-09).
func (s *Store) ListDigestOptInUsers(ctx context.Context, tx db.Tx, limit int) ([]uuid.UUID, error) {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	rows, err := tx.Query(ctx, `
		SELECT user_id
		FROM notify.preferences
		WHERE type = 'digest.weekly'
		  AND channel = 'email'
		  AND enabled = true
		ORDER BY user_id
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("notify: list digest opt-in users: %w", err)
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("notify: scan digest user: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
