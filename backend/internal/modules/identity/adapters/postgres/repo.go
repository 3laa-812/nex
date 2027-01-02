// Package postgres implements the identity module's repository ports with sqlc
// queries. It translates driver errors into domain errors so the app layer
// never inspects SQLSTATE codes.
//
// Every repository is stateless: each method takes the caller's transaction, so
// one instance serves every use case and no connection is held between calls.
// The ports are split per aggregate (users, roles, tokens, profiles,
// applications) so a use case depends only on what it actually writes.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	identitydb "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Store bundles the module's repositories. Wiring builds one and hands each
// port to the use cases that need it.
type Store struct {
	Users        *Users
	Roles        *Roles
	Tokens       *Tokens
	Profiles     *Profiles
	Applications *Applications
	Credentials  *Credentials
	Exports      *Exports
}

// New returns a Store of stateless repositories.
func New() *Store {
	return &Store{
		Users:        &Users{},
		Roles:        &Roles{},
		Tokens:       &Tokens{},
		Profiles:     &Profiles{},
		Applications: &Applications{},
		Credentials:  &Credentials{},
		Exports:      &Exports{},
	}
}

// q binds the generated queries to the caller's transaction.
func q(tx db.Tx) *identitydb.Queries { return identitydb.New(tx) }

// Users implements app.UserRepository.
type Users struct{}

// GetByID implements app.UserRepository.
func (r *Users) GetByID(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.User, error) {
	row, err := q(tx).GetUserByID(ctx, id)
	if err != nil {
		return domain.User{}, mapUserError(err)
	}
	return toUser(row), nil
}

// DisplayNames implements app.UserRepository.
func (r *Users) DisplayNames(ctx context.Context, tx db.Tx, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := q(tx).ListActiveDisplayNames(ctx, ids)
	if err != nil {
		return nil, mapUserError(err)
	}
	out := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		out[row.ID] = row.DisplayName
	}
	return out, nil
}

// GetByEmail implements app.UserRepository.
func (r *Users) GetByEmail(ctx context.Context, tx db.Tx, email string) (domain.User, error) {
	row, err := q(tx).GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, mapUserError(err)
	}
	return toUser(row), nil
}

// GetByHandle implements app.UserRepository.
func (r *Users) GetByHandle(ctx context.Context, tx db.Tx, h domain.Handle) (domain.User, error) {
	s := h.String()
	row, err := q(tx).GetUserByHandle(ctx, &s)
	if err != nil {
		return domain.User{}, mapUserError(err)
	}
	return toUser(row), nil
}

// GetByAuthIdentity implements app.UserRepository.
func (r *Users) GetByAuthIdentity(ctx context.Context, tx db.Tx, provider domain.Provider, subject string) (domain.User, error) {
	row, err := q(tx).GetUserByAuthIdentity(ctx, identitydb.GetUserByAuthIdentityParams{
		Provider: string(provider),
		Subject:  subject,
	})
	if err != nil {
		return domain.User{}, mapUserError(err)
	}
	return toUser(row), nil
}

// Insert implements app.UserRepository.
func (r *Users) Insert(ctx context.Context, tx db.Tx, u domain.User) error {
	_, err := q(tx).InsertUser(ctx, identitydb.InsertUserParams{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Locale:      string(u.Locale),
		Timezone:    u.Timezone,
	})
	if err != nil {
		return mapUserError(err)
	}
	return nil
}

// UpdateProfile implements app.UserRepository.
func (r *Users) UpdateProfile(ctx context.Context, tx db.Tx, u domain.User) (domain.User, error) {
	row, err := q(tx).UpdateUserProfile(ctx, identitydb.UpdateUserProfileParams{
		DisplayName: u.DisplayName,
		Locale:      string(u.Locale),
		Timezone:    u.Timezone,
		ID:          u.ID,
	})
	if err != nil {
		return domain.User{}, mapUserError(err)
	}
	return toUser(row), nil
}

// SetHandle implements app.UserRepository. windowStart is the earliest
// handle_changed_at that still blocks the change; the guard runs in the UPDATE.
func (r *Users) SetHandle(ctx context.Context, tx db.Tx, id uuid.UUID, h domain.Handle, windowStart time.Time) (domain.User, error) {
	s := h.String()
	row, err := q(tx).SetUserHandle(ctx, identitydb.SetUserHandleParams{
		Handle:      &s,
		ID:          id,
		WindowStart: pgtype.Timestamptz{Time: windowStart.UTC(), Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// The row exists but the window guard rejected the write, or the account
		// is not active. The app re-reads to tell the two apart.
		return domain.User{}, domain.ErrHandleLocked
	}
	if err != nil {
		return domain.User{}, mapUserError(err)
	}
	return toUser(row), nil
}

// SetStatus implements app.UserRepository.
func (r *Users) SetStatus(ctx context.Context, tx db.Tx, id uuid.UUID, s domain.Status) error {
	return q(tx).SetUserStatus(ctx, identitydb.SetUserStatusParams{Status: string(s), ID: id})
}

// LinkIdentity implements app.UserRepository.
func (r *Users) LinkIdentity(ctx context.Context, tx db.Tx, provider domain.Provider, subject string, userID uuid.UUID) error {
	err := q(tx).InsertAuthIdentity(ctx, identitydb.InsertAuthIdentityParams{
		Provider: string(provider),
		Subject:  subject,
		UserID:   userID,
	})
	if err != nil {
		return fmt.Errorf("identity: link %s identity: %w", provider, err)
	}
	return nil
}

// DeleteAccount implements app.UserRepository.
func (r *Users) DeleteAccount(ctx context.Context, tx db.Tx, id uuid.UUID) error {
	if err := q(tx).DeleteAccount(ctx, id); err != nil {
		return fmt.Errorf("identity: delete account: %w", err)
	}
	return nil
}

// RestoreDeletedUser implements app.UserRepository.
func (r *Users) RestoreDeletedUser(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	n, err := q(tx).RestoreDeletedUser(ctx, id)
	if err != nil {
		return false, fmt.Errorf("identity: restore deleted user: %w", err)
	}
	return n > 0, nil
}

// ListDueForPurge implements app.UserRepository.
func (r *Users) ListDueForPurge(ctx context.Context, tx db.Tx, cutoff time.Time, limit int) ([]uuid.UUID, error) {
	rows, err := q(tx).ListUsersDueForPurge(ctx, identitydb.ListUsersDueForPurgeParams{
		Cutoff: cutoff.UTC(),
		Lim:    int32(limit), // #nosec G115 -- the sweep clamps the page size
	})
	if err != nil {
		return nil, fmt.Errorf("identity: list users due for purge: %w", err)
	}
	return rows, nil
}

// MarkPurged implements app.UserRepository.
func (r *Users) MarkPurged(ctx context.Context, tx db.Tx, id uuid.UUID, at time.Time) error {
	err := q(tx).MarkUserPurged(ctx, identitydb.MarkUserPurgedParams{ID: id, PurgedAt: at.UTC()})
	if err != nil {
		return fmt.Errorf("identity: mark user purged: %w", err)
	}
	return nil
}

// Roles implements app.RoleRepository.
type Roles struct{}

// List implements app.RoleRepository.
func (r *Roles) List(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.Role, error) {
	rows, err := q(tx).ListUserRoles(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("identity: list roles: %w", err)
	}
	out := make([]domain.Role, 0, len(rows))
	for _, role := range rows {
		out = append(out, domain.Role(role))
	}
	return out, nil
}

// Grant implements app.RoleRepository.
func (r *Roles) Grant(ctx context.Context, tx db.Tx, userID uuid.UUID, role domain.Role) error {
	return q(tx).GrantRole(ctx, identitydb.GrantRoleParams{UserID: userID, Role: string(role)})
}

// Revoke implements app.RoleRepository.
func (r *Roles) Revoke(ctx context.Context, tx db.Tx, userID uuid.UUID, role domain.Role) (bool, error) {
	n, err := q(tx).RevokeRole(ctx, identitydb.RevokeRoleParams{UserID: userID, Role: string(role)})
	if err != nil {
		return false, fmt.Errorf("identity: revoke role: %w", err)
	}
	return n > 0, nil
}

// CountActiveAdmins counts active users holding the admin role inside tx.
// Used by guarded first-admin bootstrap (D-01) and last-admin protection (D-02).
func (r *Roles) CountActiveAdmins(ctx context.Context, tx db.Tx) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(DISTINCT r.user_id)
		FROM identity.user_roles r
		JOIN identity.users u ON u.id = r.user_id
		WHERE r.role = 'admin' AND u.status = 'active'
	`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("identity: count active admins: %w", err)
	}
	return count, nil
}

// Tokens implements app.TokenRepository.
type Tokens struct{}

// Insert implements app.TokenRepository.
func (r *Tokens) Insert(ctx context.Context, tx db.Tx, t domain.RefreshToken) error {
	_, err := q(tx).InsertRefreshToken(ctx, identitydb.InsertRefreshTokenParams{
		ID:        t.ID,
		UserID:    t.UserID,
		FamilyID:  t.FamilyID,
		TokenHash: t.TokenHash,
		ExpiresAt: t.ExpiresAt.UTC(),
		UserAgent: t.UserAgent,
	})
	if err != nil {
		return fmt.Errorf("identity: insert refresh token: %w", err)
	}
	return nil
}

// GetByHash implements app.TokenRepository.
func (r *Tokens) GetByHash(ctx context.Context, tx db.Tx, hash []byte) (domain.RefreshToken, error) {
	row, err := q(tx).GetRefreshTokenByHash(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RefreshToken{}, domain.ErrTokenNotFound
	}
	if err != nil {
		return domain.RefreshToken{}, fmt.Errorf("identity: get refresh token: %w", err)
	}
	return toRefreshToken(row), nil
}

// MarkUsed implements app.TokenRepository.
func (r *Tokens) MarkUsed(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	n, err := q(tx).MarkRefreshTokenUsed(ctx, id)
	if err != nil {
		return false, fmt.Errorf("identity: mark refresh token used: %w", err)
	}
	return n > 0, nil
}

// RevokeFamily implements app.TokenRepository.
func (r *Tokens) RevokeFamily(ctx context.Context, tx db.Tx, familyID uuid.UUID) (int, error) {
	n, err := q(tx).RevokeRefreshTokenFamily(ctx, familyID)
	if err != nil {
		return 0, fmt.Errorf("identity: revoke token family: %w", err)
	}
	return int(n), nil
}

// RevokeUser implements app.TokenRepository.
func (r *Tokens) RevokeUser(ctx context.Context, tx db.Tx, userID uuid.UUID) (int, error) {
	n, err := q(tx).RevokeUserRefreshTokens(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("identity: revoke user tokens: %w", err)
	}
	return int(n), nil
}

// DeleteExpired implements app.TokenRepository.
func (r *Tokens) DeleteExpired(ctx context.Context, tx db.Tx, before time.Time) (int, error) {
	n, err := q(tx).DeleteExpiredRefreshTokens(ctx, before.UTC())
	if err != nil {
		return 0, fmt.Errorf("identity: delete expired tokens: %w", err)
	}
	return int(n), nil
}

// ---- mapping ----

func mapUserError(err error) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrUserNotFound
	case db.IsCode(err, db.CodeUniqueViolation):
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.ConstraintName {
			case "users_email_key":
				return domain.ErrEmailTaken
			case "users_handle_key":
				return domain.ErrHandleTaken
			}
		}
		return fmt.Errorf("identity: user: %w", err)
	default:
		return fmt.Errorf("identity: user: %w", err)
	}
}

func toUser(row identitydb.IdentityUser) domain.User {
	u := domain.User{
		ID:            row.ID,
		Email:         row.Email,
		DisplayName:   row.DisplayName,
		Locale:        domain.Locale(row.Locale),
		Timezone:      row.Timezone,
		AvatarMediaID: row.AvatarMediaID,
		Status:        domain.Status(row.Status),
		CreatedAt:     row.CreatedAt.UTC(),
		UpdatedAt:     row.UpdatedAt.UTC(),
	}
	if row.Handle != nil {
		h := domain.Handle(*row.Handle)
		u.Handle = &h
	}
	if row.HandleChangedAt.Valid {
		at := row.HandleChangedAt.Time.UTC()
		u.HandleChangedAt = &at
	}
	if row.DeletedAt.Valid {
		at := row.DeletedAt.Time.UTC()
		u.DeletedAt = &at
	}
	return u
}

func toRefreshToken(row identitydb.IdentityRefreshToken) domain.RefreshToken {
	t := domain.RefreshToken{
		ID:        row.ID,
		UserID:    row.UserID,
		FamilyID:  row.FamilyID,
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt.UTC(),
		CreatedAt: row.CreatedAt.UTC(),
		UserAgent: row.UserAgent,
	}
	if row.UsedAt.Valid {
		at := row.UsedAt.Time.UTC()
		t.UsedAt = &at
	}
	if row.RevokedAt.Valid {
		at := row.RevokedAt.Time.UTC()
		t.RevokedAt = &at
	}
	return t
}

// encodeLinks writes profile links into the jsonb column.
func encodeLinks(links []domain.Link) (json.RawMessage, error) {
	if len(links) == 0 {
		return json.RawMessage(`[]`), nil
	}
	raw, err := json.Marshal(links)
	if err != nil {
		return nil, fmt.Errorf("identity: encode links: %w", err)
	}
	return raw, nil
}

// decodeLinks reads the jsonb column back into domain links.
func decodeLinks(raw json.RawMessage) ([]domain.Link, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var links []domain.Link
	if err := json.Unmarshal(raw, &links); err != nil {
		return nil, fmt.Errorf("identity: decode links: %w", err)
	}
	return links, nil
}
