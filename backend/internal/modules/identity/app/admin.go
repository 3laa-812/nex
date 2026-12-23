package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// SuspendUser marks the account suspended and revokes its refresh tokens.
func (s *Service) SuspendUser(ctx context.Context, userID uuid.UUID) error {
	return s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.users.SetStatus(ctx, tx, userID, domain.StatusSuspended); err != nil {
			return err
		}
		_, err := s.tokens.RevokeUser(ctx, tx, userID)
		return err
	})
}
