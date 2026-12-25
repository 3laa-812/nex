package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	identitydb "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// PurgeAccountData erases identity-owned data after the grace period and
// anonymizes the tombstone row. Other modules erase their data from user.purge.
func (r *Users) PurgeAccountData(ctx context.Context, tx db.Tx, userID uuid.UUID, at time.Time) (bool, error) {
	qq := q(tx)
	n, err := qq.AnonymizeUserForPurge(ctx, identitydb.AnonymizeUserForPurgeParams{UserID: userID, PurgedAt: at.UTC()})
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, nil
	}
	steps := []error{
		qq.PurgeEmailTokens(ctx, userID),
		qq.PurgeEmailCredentials(ctx, userID),
		qq.PurgeRefreshTokens(ctx, userID),
		qq.PurgeAuthIdentities(ctx, userID),
		qq.PurgeStudentProfile(ctx, userID),
		qq.PurgeMentorProfile(ctx, userID),
		qq.ClearApplicationReviewer(ctx, &userID),
		qq.PurgeMentorApplications(ctx, userID),
		qq.PurgeUserRoles(ctx, userID),
	}
	for _, err := range steps {
		if err != nil {
			return false, err
		}
	}
	return true, nil
}
