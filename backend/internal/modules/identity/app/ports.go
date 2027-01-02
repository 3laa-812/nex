// Package app holds the identity module's use cases and the ports they depend
// on. It owns the transaction boundary: one use case, one transaction, and the
// outbox row appended inside it (backend design §7).
package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// UserRepository stores accounts. Every method takes the caller's transaction
// so a use case can write the account and its event atomically.
type UserRepository interface {
	// DisplayNames returns the names of the active accounts among ids.
	DisplayNames(ctx context.Context, tx db.Tx, ids []uuid.UUID) (map[uuid.UUID]string, error)
	GetByID(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.User, error)
	GetByEmail(ctx context.Context, tx db.Tx, email string) (domain.User, error)
	GetByHandle(ctx context.Context, tx db.Tx, handle domain.Handle) (domain.User, error)
	GetByAuthIdentity(ctx context.Context, tx db.Tx, provider domain.Provider, subject string) (domain.User, error)
	Insert(ctx context.Context, tx db.Tx, u domain.User) error
	// UpdateProfile writes the self-editable fields and returns the stored row.
	UpdateProfile(ctx context.Context, tx db.Tx, u domain.User) (domain.User, error)
	// SetHandle writes the handle only when the change window allows it, and
	// returns domain.ErrHandleLocked otherwise. The guard lives in the UPDATE.
	SetHandle(ctx context.Context, tx db.Tx, id uuid.UUID, h domain.Handle, windowStart time.Time) (domain.User, error)
	SetStatus(ctx context.Context, tx db.Tx, id uuid.UUID, s domain.Status) error
	LinkIdentity(ctx context.Context, tx db.Tx, provider domain.Provider, subject string, userID uuid.UUID) error
	// DeleteAccount marks the account deleted and removes its public handle.
	DeleteAccount(ctx context.Context, tx db.Tx, id uuid.UUID) error
	// RestoreDeletedUser cancels deletion inside the grace period. It returns
	// false when the account is not deletable or the grace period passed.
	RestoreDeletedUser(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
	// ListDueForPurge lists deleted accounts whose grace period has ended.
	ListDueForPurge(ctx context.Context, tx db.Tx, cutoff time.Time, limit int) ([]uuid.UUID, error)
	MarkPurged(ctx context.Context, tx db.Tx, id uuid.UUID, at time.Time) error
	// PurgeAccountData anonymizes the tombstone and erases identity data.
	PurgeAccountData(ctx context.Context, tx db.Tx, id uuid.UUID, at time.Time) (bool, error)
}

// RoleRepository stores role grants. Roles are additive and idempotent.
type RoleRepository interface {
	List(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.Role, error)
	Grant(ctx context.Context, tx db.Tx, userID uuid.UUID, role domain.Role) error
	Revoke(ctx context.Context, tx db.Tx, userID uuid.UUID, role domain.Role) (bool, error)
}

// TokenRepository stores refresh-token families. Rotation and reuse detection
// are guarded UPDATEs, so parallel refreshes cannot both win.
type TokenRepository interface {
	Insert(ctx context.Context, tx db.Tx, t domain.RefreshToken) error
	GetByHash(ctx context.Context, tx db.Tx, hash []byte) (domain.RefreshToken, error)
	// MarkUsed returns false when another request already used the token.
	MarkUsed(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
	RevokeFamily(ctx context.Context, tx db.Tx, familyID uuid.UUID) (int, error)
	RevokeUser(ctx context.Context, tx db.Tx, userID uuid.UUID) (int, error)
	DeleteExpired(ctx context.Context, tx db.Tx, before time.Time) (int, error)
}

// ProfileRepository stores the two profile tables. Both use optimistic
// concurrency: expectedVersion must match the stored version.
type ProfileRepository interface {
	GetStudent(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.StudentProfile, error)
	UpsertStudent(ctx context.Context, tx db.Tx, p domain.StudentProfile, expectedVersion int) (domain.StudentProfile, error)
	GetMentor(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.MentorProfile, error)
	UpsertMentor(ctx context.Context, tx db.Tx, p domain.MentorProfile, expectedVersion int) (domain.MentorProfile, error)
	SetMentorStatus(ctx context.Context, tx db.Tx, userID uuid.UUID, s domain.MentorStatus) (bool, error)
}

// ApplicationRepository stores mentor applications and their decisions.
type ApplicationRepository interface {
	Insert(ctx context.Context, tx db.Tx, a domain.MentorApplication) error
	Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.MentorApplication, error)
	LatestForUser(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.MentorApplication, error)
	ListByState(ctx context.Context, tx db.Tx, state domain.ApplicationState, after *Cursor, limit int) ([]domain.MentorApplication, error)
	// Decide writes the verdict only when the application is still submitted.
	// It returns false when another admin already decided it.
	Decide(ctx context.Context, tx db.Tx, a domain.MentorApplication) (bool, error)
}

// Cursor is a keyset position in the application queue.
type Cursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

// CredentialRepository stores email/password credentials and single-use
// hashed email tokens. Google-only accounts have no credential row.
type CredentialRepository interface {
	GetCredential(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.EmailCredential, error)
	UpsertCredential(ctx context.Context, tx db.Tx, c domain.EmailCredential) error
	MarkEmailVerified(ctx context.Context, tx db.Tx, userID uuid.UUID, at time.Time) error
	InsertEmailToken(ctx context.Context, tx db.Tx, t domain.EmailToken) error
	// ConsumeEmailToken marks the token used and returns its owner. It returns
	// domain.ErrEmailTokenInvalid when the token is unknown, used or expired.
	ConsumeEmailToken(ctx context.Context, tx db.Tx, hash []byte, purpose string) (uuid.UUID, error)
	DeleteEmailTokens(ctx context.Context, tx db.Tx, userID uuid.UUID, purpose string) error
}

// Mailer sends authentication emails (verification and password reset).
// locale is the recipient's preferred language (ar or en).
type Mailer interface {
	SendVerification(ctx context.Context, to, locale, link string) error
	SendPasswordReset(ctx context.Context, to, locale, link string) error
}

// EventAppender appends a domain event inside the caller's transaction.
// It is the outbox appender; the interface keeps the module testable.
type EventAppender interface {
	Append(ctx context.Context, tx db.Tx, e Event) error
}

// Event is the subset of the platform envelope this module fills in.
type Event struct {
	ID          uuid.UUID
	Type        string
	Version     int
	OccurredAt  time.Time
	Aggregate   string
	AggregateID uuid.UUID
	AggVersion  int
	Data        []byte
	TraceID     string
}

// WSTicketIssuer mints single-use realtime tickets. The platform wsticket
// issuer implements it over Redis.
type WSTicketIssuer interface {
	Issue(ctx context.Context, userID uuid.UUID) (ticket string, expiresAt time.Time, err error)
}

// Clock is the time source. Use cases never call time.Now.
type Clock interface {
	Now() time.Time
}

// IDGenerator mints UUIDv7 identifiers.
type IDGenerator interface {
	New() uuid.UUID
}
