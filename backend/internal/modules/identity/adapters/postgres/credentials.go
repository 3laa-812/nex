package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	identitydb "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Credentials implements app.CredentialRepository.
type Credentials struct{}

// GetCredential implements app.CredentialRepository.
func (r *Credentials) GetCredential(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.EmailCredential, error) {
	row, err := q(tx).GetEmailCredential(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.EmailCredential{}, domain.ErrCredentialNotFound
	}
	if err != nil {
		return domain.EmailCredential{}, fmt.Errorf("identity: get email credential: %w", err)
	}
	c := domain.EmailCredential{UserID: row.UserID, PasswordHash: row.PasswordHash}
	if row.EmailVerifiedAt.Valid {
		at := row.EmailVerifiedAt.Time.UTC()
		c.EmailVerifiedAt = &at
	}
	return c, nil
}

// UpsertCredential implements app.CredentialRepository.
func (r *Credentials) UpsertCredential(ctx context.Context, tx db.Tx, c domain.EmailCredential) error {
	var verified pgtype.Timestamptz
	if c.EmailVerifiedAt != nil {
		verified = pgtype.Timestamptz{Time: c.EmailVerifiedAt.UTC(), Valid: true}
	}
	err := q(tx).UpsertEmailCredential(ctx, identitydb.UpsertEmailCredentialParams{
		UserID:          c.UserID,
		PasswordHash:    c.PasswordHash,
		EmailVerifiedAt: verified,
	})
	if err != nil {
		return fmt.Errorf("identity: upsert email credential: %w", err)
	}
	return nil
}

// MarkEmailVerified implements app.CredentialRepository.
func (r *Credentials) MarkEmailVerified(ctx context.Context, tx db.Tx, userID uuid.UUID, at time.Time) error {
	err := q(tx).MarkEmailVerified(ctx, identitydb.MarkEmailVerifiedParams{
		UserID:     userID,
		VerifiedAt: at.UTC(),
	})
	if err != nil {
		return fmt.Errorf("identity: mark email verified: %w", err)
	}
	return nil
}

// InsertEmailToken implements app.CredentialRepository.
func (r *Credentials) InsertEmailToken(ctx context.Context, tx db.Tx, t domain.EmailToken) error {
	err := q(tx).InsertEmailToken(ctx, identitydb.InsertEmailTokenParams{
		ID:        t.ID,
		UserID:    t.UserID,
		Purpose:   t.Purpose,
		TokenHash: t.TokenHash,
		ExpiresAt: t.ExpiresAt.UTC(),
	})
	if err != nil {
		return fmt.Errorf("identity: insert email token: %w", err)
	}
	return nil
}

// ConsumeEmailToken implements app.CredentialRepository.
func (r *Credentials) ConsumeEmailToken(ctx context.Context, tx db.Tx, hash []byte, purpose string) (uuid.UUID, error) {
	userID, err := q(tx).ConsumeEmailToken(ctx, identitydb.ConsumeEmailTokenParams{
		TokenHash: hash,
		Purpose:   purpose,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, domain.ErrEmailTokenInvalid
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("identity: consume email token: %w", err)
	}
	return userID, nil
}

// DeleteEmailTokens implements app.CredentialRepository.
func (r *Credentials) DeleteEmailTokens(ctx context.Context, tx db.Tx, userID uuid.UUID, purpose string) error {
	err := q(tx).DeleteEmailTokens(ctx, identitydb.DeleteEmailTokensParams{
		UserID:  userID,
		Purpose: purpose,
	})
	if err != nil {
		return fmt.Errorf("identity: delete email tokens: %w", err)
	}
	return nil
}
