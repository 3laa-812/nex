package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// AccessTokenIssuer signs the access token for a principal. The platform auth
// signer implements it; tests use a stub that returns a fixed token.
type AccessTokenIssuer interface {
	Sign(p auth.Principal) (auth.AccessToken, error)
}

// VerifiedIdentity is what a provider proof resolves to. The email is the
// provider's claim and may be empty when the provider does not share it.
type VerifiedIdentity struct {
	Provider      domain.Provider
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
}

// IdentityProvider verifies a sign-in proof. The Google implementation checks
// the ID token against Google's keys; tests use a fake so no network is needed.
type IdentityProvider interface {
	Verify(ctx context.Context, proof string) (VerifiedIdentity, error)
}

// AuditEntry is one audited admin action. The audit log table lands with M1-T7;
// until then the wired Auditor is a no-op, so the use case is already correct
// and only the storage is missing.
type AuditEntry struct {
	ActorID    uuid.UUID
	Action     string
	TargetType string
	TargetID   uuid.UUID
	Meta       map[string]any
}

// Auditor records audited actions inside the caller's transaction.
type Auditor interface {
	Record(ctx context.Context, tx db.Tx, e AuditEntry) error
}

// Flags resolves the feature flags a client sees in /me/bootstrap. The platform
// flags manager implements it.
type Flags interface {
	Resolve(ctx context.Context, userID uuid.UUID, roles []string, locale string) map[string]bool
}

// Config carries the token lifetimes the service needs.
type Config struct {
	// RefreshTTL overrides domain.RefreshTokenTTL when non-zero.
	RefreshTTL time.Duration
	// AppURL is the frontend base URL used in verification and reset links.
	AppURL string
}

// Service holds the identity use cases. Every method is one use case and owns
// exactly one transaction.
type Service struct {
	tx             db.TxRunner
	users          UserRepository
	roles          RoleRepository
	tokens         TokenRepository
	profiles       ProfileRepository
	apps           ApplicationRepository
	creds          CredentialRepository
	mailer         Mailer
	events         EventAppender
	signer         AccessTokenIssuer
	provider       IdentityProvider
	audit          Auditor
	flags          Flags
	wsTickets      WSTicketIssuer
	notify         NotifyReader
	exports        []ExportProvider
	exportStore    ExportStore
	exportEnqueuer ExportJobEnqueuer
	clock          Clock
	ids            IDGenerator
	cfg            Config
	log            *slog.Logger
}

// Deps is everything New needs. It is a struct rather than a long parameter
// list so adding a port does not break every call site.
type Deps struct {
	Tx       db.TxRunner
	Users    UserRepository
	Roles    RoleRepository
	Tokens   TokenRepository
	Profiles ProfileRepository
	Apps     ApplicationRepository
	// Credentials and Mailer are needed for email/password auth. They are
	// optional so existing Google-only wiring and tests keep working.
	Credentials CredentialRepository
	Mailer      Mailer
	Events      EventAppender
	Signer      AccessTokenIssuer
	Provider    IdentityProvider
	Audit       Auditor
	Flags       Flags
	// WSTickets is optional: without it POST /v1/ws/ticket answers 503.
	WSTickets WSTicketIssuer
	// Notify is optional: without it bootstrap reports zero unread/cursor.
	Notify NotifyReader
	// Exports is optional: modules that supply personal data for account export.
	Exports []ExportProvider
	// ExportStore is optional: without it async exports are unavailable.
	ExportStore ExportStore
	// ExportEnqueuer is optional: without it exports generate synchronously.
	ExportEnqueuer ExportJobEnqueuer
	Clock          Clock
	IDs            IDGenerator
	Config         Config
	Log            *slog.Logger
}

// New validates the dependencies and returns the service. A missing required
// dependency is a wiring bug, so it fails here rather than on the first request.
func New(d Deps) (*Service, error) {
	switch {
	case d.Tx == nil:
		return nil, errors.New("identity: TxRunner is required")
	case d.Users == nil:
		return nil, errors.New("identity: UserRepository is required")
	case d.Roles == nil:
		return nil, errors.New("identity: RoleRepository is required")
	case d.Tokens == nil:
		return nil, errors.New("identity: TokenRepository is required")
	case d.Profiles == nil:
		return nil, errors.New("identity: ProfileRepository is required")
	case d.Apps == nil:
		return nil, errors.New("identity: ApplicationRepository is required")
	case d.Events == nil:
		return nil, errors.New("identity: EventAppender is required")
	case d.Signer == nil:
		return nil, errors.New("identity: AccessTokenIssuer is required")
	case d.Provider == nil:
		return nil, errors.New("identity: IdentityProvider is required")
	case d.Clock == nil:
		return nil, errors.New("identity: Clock is required")
	case d.IDs == nil:
		return nil, errors.New("identity: IDGenerator is required")
	}
	if d.Audit == nil {
		d.Audit = noopAuditor{}
	}
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	if d.Config.RefreshTTL <= 0 {
		d.Config.RefreshTTL = domain.RefreshTokenTTL
	}
	return &Service{
		tx:             d.Tx,
		users:          d.Users,
		roles:          d.Roles,
		tokens:         d.Tokens,
		profiles:       d.Profiles,
		apps:           d.Apps,
		creds:          d.Credentials,
		mailer:         d.Mailer,
		events:         d.Events,
		signer:         d.Signer,
		provider:       d.Provider,
		audit:          d.Audit,
		flags:          d.Flags,
		wsTickets:      d.WSTickets,
		notify:         d.Notify,
		exports:        d.Exports,
		exportStore:    d.ExportStore,
		exportEnqueuer: d.ExportEnqueuer,
		clock:          d.Clock,
		ids:            d.IDs,
		cfg:            d.Config,
		log:            d.Log,
	}, nil
}

// SetNotify wires the notify reader after construction to avoid a cycle.
func (s *Service) SetNotify(n NotifyReader) { s.notify = n }

// SetExports wires module export providers after construction to avoid cycles.
func (s *Service) SetExports(providers []ExportProvider) { s.exports = providers }

// SetExportStore wires async export storage after construction.
func (s *Service) SetExportStore(store ExportStore) { s.exportStore = store }

// SetExportEnqueuer wires async export scheduling after construction.
func (s *Service) SetExportEnqueuer(enqueuer ExportJobEnqueuer) { s.exportEnqueuer = enqueuer }

// noopAuditor is used until the audit log table lands (M1-T7).
type noopAuditor struct{}

func (noopAuditor) Record(context.Context, db.Tx, AuditEntry) error { return nil }

// appendEvent writes one event through the outbox appender.
func (s *Service) appendEvent(ctx context.Context, tx db.Tx, e Event) error {
	return s.events.Append(ctx, tx, e)
}
