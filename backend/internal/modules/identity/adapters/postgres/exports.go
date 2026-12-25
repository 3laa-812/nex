package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Exports implements identityapp.ExportStore.
type Exports struct{}

// Create inserts a new account export row.
func (Exports) Create(ctx context.Context, tx db.Tx, rec identityapp.AccountExportRecord) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO identity.account_exports (id, user_id, status, created_at)
		VALUES ($1, $2, $3, $4)
	`, rec.ID, rec.UserID, rec.Status, rec.CreatedAt)
	return err
}

// Get returns an account export row owned by the user.
func (Exports) Get(ctx context.Context, tx db.Tx, id, userID uuid.UUID) (identityapp.AccountExportRecord, error) {
	var rec identityapp.AccountExportRecord
	var readyAt, expiresAt *time.Time
	var errMsg *string
	var tokenHash *string
	var data []byte
	err := tx.QueryRow(ctx, `
		SELECT id, user_id, status, data, download_token_hash, created_at, ready_at, expires_at, error
		FROM identity.account_exports
		WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(
		&rec.ID, &rec.UserID, &rec.Status, &data, &tokenHash, &rec.CreatedAt, &readyAt, &expiresAt, &errMsg,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return identityapp.AccountExportRecord{}, domain.ErrUserNotFound
		}
		return identityapp.AccountExportRecord{}, err
	}
	rec.Data = data
	if tokenHash != nil {
		rec.DownloadTokenHash = *tokenHash
	}
	rec.ReadyAt = readyAt
	rec.ExpiresAt = expiresAt
	if errMsg != nil {
		rec.Error = *errMsg
	}
	return rec, nil
}

// MarkRunning marks an export as running.
func (Exports) MarkRunning(ctx context.Context, tx db.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		UPDATE identity.account_exports SET status = 'running' WHERE id = $1 AND status = 'queued'
	`, id)
	return err
}

// MarkReady stores the generated export payload.
func (Exports) MarkReady(ctx context.Context, tx db.Tx, id uuid.UUID, data []byte, tokenHash string, expiresAt time.Time) error {
	_, err := tx.Exec(ctx, `
		UPDATE identity.account_exports
		SET status = 'ready', data = $2, download_token_hash = $3, ready_at = now(), expires_at = $4
		WHERE id = $1
	`, id, data, tokenHash, expiresAt)
	return err
}

// MarkFailed records an export failure.
func (Exports) MarkFailed(ctx context.Context, tx db.Tx, id uuid.UUID, errMsg string) error {
	_, err := tx.Exec(ctx, `
		UPDATE identity.account_exports SET status = 'failed', error = $2 WHERE id = $1
	`, id, errMsg)
	return err
}
