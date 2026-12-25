package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// DeletionGracePeriod is the window in which a user can cancel deletion.
const DeletionGracePeriod = 30 * 24 * time.Hour

// DeletionState is the response of POST /v1/me/deletion.
type DeletionState struct {
	Status     string
	PurgeAfter time.Time
}

// ExportProvider supplies one module's personal data for an account export.
type ExportProvider interface {
	Name() string
	Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error)
}

// ExportAccount is GET /v1/me/export. It contains the identity-owned personal
// data plus cross-module categories supplied by ExportProviders.
type ExportAccount struct {
	GeneratedAt       time.Time
	Account           Me
	Roles             []domain.Role
	StudentProfile    *StudentProfileView
	MentorProfile     *MentorProfileView
	MentorApplication *domain.MentorApplication
	Categories        map[string]any
}

// RequestDeletion marks the account deleted, removes its public handle and
// revokes every session. It is idempotent inside the grace period.
func (s *Service) RequestDeletion(ctx context.Context, userID uuid.UUID) (DeletionState, error) {
	now := s.clock.Now().UTC()
	var out DeletionState
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, userID)
		if err != nil {
			return err
		}
		if u.Status == domain.StatusDeleted {
			deletedAt := now
			if u.DeletedAt != nil {
				deletedAt = *u.DeletedAt
			}
			out = DeletionState{Status: "scheduled", PurgeAfter: deletedAt.Add(DeletionGracePeriod)}
			return nil
		}
		if err := s.users.DeleteAccount(ctx, tx, userID); err != nil {
			return err
		}
		if _, err := s.tokens.RevokeUser(ctx, tx, userID); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, tx, AuditEntry{
			ActorID:    userID,
			Action:     "identity.account.delete_requested",
			TargetType: "user",
			TargetID:   userID,
			Meta:       map[string]any{"purgeAfter": now.Add(DeletionGracePeriod).Format(time.RFC3339)},
		}); err != nil {
			return err
		}
		out = DeletionState{Status: "scheduled", PurgeAfter: now.Add(DeletionGracePeriod)}
		return nil
	})
	if err != nil {
		return DeletionState{}, Translate(err)
	}
	return out, nil
}

// RestoreAccount cancels a scheduled deletion with the account password and
// signs the user in again. It works only inside the 30-day grace period.
func (s *Service) RestoreAccount(ctx context.Context, cmd EmailLoginCommand) (Session, error) {
	if s.creds == nil {
		return Session{}, apperr.Wrap(apperr.KindUnavailable, "unavailable", "Email authentication is not configured.", nil)
	}
	email, err := domain.NormalizeEmail(cmd.Email)
	if err != nil {
		return Session{}, Translate(domain.ErrInvalidCredentials)
	}
	now := s.clock.Now().UTC()
	var (
		user    domain.User
		roles   []domain.Role
		plain   string
		refresh domain.RefreshToken
	)
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByEmail(ctx, tx, email)
		if errors.Is(err, domain.ErrUserNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(cmd.Password))
			return domain.ErrInvalidCredentials
		}
		if err != nil {
			return err
		}
		cred, err := s.creds.GetCredential(ctx, tx, u.ID)
		if errors.Is(err, domain.ErrCredentialNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(cmd.Password))
			return domain.ErrInvalidCredentials
		}
		if err != nil {
			return err
		}
		if bcrypt.CompareHashAndPassword([]byte(cred.PasswordHash), []byte(cmd.Password)) != nil {
			return domain.ErrInvalidCredentials
		}
		if cred.EmailVerifiedAt == nil {
			return domain.ErrEmailNotVerified
		}
		if u.Status != domain.StatusDeleted {
			return apperr.Wrap(apperr.KindConflict, "invalid_state", "This account is not scheduled for deletion.", nil)
		}
		ok, err := s.users.RestoreDeletedUser(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		if !ok {
			return apperr.Wrap(apperr.KindConflict, "invalid_state", "The deletion grace period has ended.", nil)
		}
		u.Status = domain.StatusActive
		u.DeletedAt = nil
		user = u
		roles, err = s.roles.List(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		plain, refresh, err = s.newRefreshToken(u.ID, cmd.UserAgent, now)
		if err != nil {
			return err
		}
		if err := s.tokens.Insert(ctx, tx, refresh); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, AuditEntry{
			ActorID:    u.ID,
			Action:     "identity.account.restored",
			TargetType: "user",
			TargetID:   u.ID,
		})
	})
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) {
			return Session{}, err
		}
		return Session{}, Translate(err)
	}
	session, err := s.issue(user, roles, plain, refresh.ExpiresAt)
	if err != nil {
		return Session{}, err
	}
	s.log.InfoContext(ctx, "identity: account restored", "user_id", user.ID)
	return session, nil
}

// CancelDeletion restores an account deleted inside the grace period.
func (s *Service) CancelDeletion(ctx context.Context, userID uuid.UUID) error {
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := s.users.RestoreDeletedUser(ctx, tx, userID)
		if err != nil {
			return err
		}
		if !ok {
			return apperr.Wrap(apperr.KindConflict, "invalid_state", "This account cannot be restored.", nil)
		}
		return nil
	})
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) {
			return err
		}
		return Translate(err)
	}
	return nil
}

// ExportAccountData returns the identity-owned data of one account. It runs in
// a read transaction and audits the export.
func (s *Service) ExportAccountData(ctx context.Context, userID uuid.UUID) (ExportAccount, error) {
	now := s.clock.Now().UTC()
	var out ExportAccount
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, userID)
		if err != nil {
			return err
		}
		roles, err := s.roles.List(ctx, tx, userID)
		if err != nil {
			return err
		}
		out.GeneratedAt = now
		out.Account = s.meView(ctx, u, roles)
		out.Roles = roles
		out.Categories = map[string]any{}

		p, err := s.profiles.GetStudent(ctx, tx, userID)
		switch {
		case err == nil:
			out.StudentProfile = &StudentProfileView{Profile: p, Version: p.Version}
		case errors.Is(err, domain.ErrProfileNotFound):
		default:
			return err
		}
		mp, err := s.profiles.GetMentor(ctx, tx, userID)
		switch {
		case err == nil:
			out.MentorProfile = &MentorProfileView{Profile: mp, Version: mp.Version}
		case errors.Is(err, domain.ErrProfileNotFound):
		default:
			return err
		}
		app, err := s.apps.LatestForUser(ctx, tx, userID)
		switch {
		case err == nil:
			out.MentorApplication = &app
		case errors.Is(err, domain.ErrApplicationNotFound):
		default:
			return err
		}
		for _, provider := range s.exports {
			data, err := provider.Export(ctx, tx, userID)
			if err != nil {
				return err
			}
			out.Categories[provider.Name()] = data
		}
		return s.audit.Record(ctx, tx, AuditEntry{
			ActorID:    userID,
			Action:     "identity.account.exported",
			TargetType: "user",
			TargetID:   userID,
		})
	})
	if err != nil {
		return ExportAccount{}, Translate(err)
	}
	return out, nil
}

// PurgeDueAccounts emits user.purge for deleted accounts past the grace period
// and marks them purged. Each module listens to user.purge and erases its data.
func (s *Service) PurgeDueAccounts(ctx context.Context, limit int) (int, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	now := s.clock.Now().UTC()
	cutoff := now.Add(-DeletionGracePeriod)
	count := 0
	var due []uuid.UUID
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		due, err = s.users.ListDueForPurge(ctx, tx, cutoff, limit)
		return err
	})
	if err != nil {
		return 0, Translate(err)
	}
	for _, id := range due {
		purged := false
		err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			ok, err := s.users.PurgeAccountData(ctx, tx, id, now)
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
			purged = true
			return s.appendEvent(ctx, tx, UserPurge(s.ids.New(), id, now))
		})
		if err != nil {
			return count, err
		}
		if purged {
			count++
		}
	}
	return count, nil
}

// AccountExportRecord is the storage row for an async account export.
type AccountExportRecord struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	Status            string
	Data              []byte
	DownloadTokenHash string
	CreatedAt         time.Time
	ReadyAt           *time.Time
	ExpiresAt         *time.Time
	Error             string
}

// ExportStore persists async account exports.
type ExportStore interface {
	Create(ctx context.Context, tx db.Tx, rec AccountExportRecord) error
	Get(ctx context.Context, tx db.Tx, id, userID uuid.UUID) (AccountExportRecord, error)
	MarkRunning(ctx context.Context, tx db.Tx, id uuid.UUID) error
	MarkReady(ctx context.Context, tx db.Tx, id uuid.UUID, data []byte, tokenHash string, expiresAt time.Time) error
	MarkFailed(ctx context.Context, tx db.Tx, id uuid.UUID, errMsg string) error
}

// ExportJobEnqueuer schedules export generation.
type ExportJobEnqueuer interface {
	EnqueueExport(ctx context.Context, tx db.Tx, exportID, userID uuid.UUID) error
}

// AccountExportStatus is the API-facing status of an async export.
type AccountExportStatus struct {
	ID          uuid.UUID
	Status      string
	DownloadURL string
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	Error       string
}

// RequestAccountExport creates a queued export and schedules generation.
func (s *Service) RequestAccountExport(ctx context.Context, userID uuid.UUID) (AccountExportStatus, error) {
	if s.exportStore == nil {
		return AccountExportStatus{}, apperr.Wrap(apperr.KindUnavailable, "unavailable", "Export storage is not configured.", nil)
	}
	id := s.ids.New()
	now := s.clock.Now().UTC()
	rec := AccountExportRecord{ID: id, UserID: userID, Status: "queued", CreatedAt: now}
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.exportStore.Create(ctx, tx, rec); err != nil {
			return err
		}
		if s.exportEnqueuer != nil {
			return s.exportEnqueuer.EnqueueExport(ctx, tx, id, userID)
		}
		return nil
	})
	if err != nil {
		return AccountExportStatus{}, Translate(err)
	}
	if s.exportEnqueuer == nil {
		if err := s.GenerateAccountExport(ctx, id, userID); err != nil {
			return AccountExportStatus{}, Translate(err)
		}
		return AccountExportStatus{ID: id, Status: "ready", CreatedAt: now, ExpiresAt: ptrTime(now.Add(24 * time.Hour))}, nil
	}
	return AccountExportStatus{ID: id, Status: "queued", CreatedAt: now}, nil
}

func ptrTime(t time.Time) *time.Time { return &t }

// GetAccountExport returns the status of one export owned by the user.
func (s *Service) GetAccountExport(ctx context.Context, userID, id uuid.UUID) (AccountExportStatus, error) {
	if s.exportStore == nil {
		return AccountExportStatus{}, apperr.Wrap(apperr.KindUnavailable, "unavailable", "Export storage is not configured.", nil)
	}
	var rec AccountExportRecord
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		rec, err = s.exportStore.Get(ctx, tx, id, userID)
		return err
	})
	if err != nil {
		return AccountExportStatus{}, Translate(err)
	}
	status := rec.Status
	if rec.ExpiresAt != nil && rec.ExpiresAt.Before(s.clock.Now().UTC()) && status == "ready" {
		status = "expired"
	}
	out := AccountExportStatus{ID: rec.ID, Status: status, CreatedAt: rec.CreatedAt, ExpiresAt: rec.ExpiresAt, Error: rec.Error}
	if status == "ready" {
		out.DownloadURL = "/v1/me/exports/" + rec.ID.String() + "/download"
	}
	return out, nil
}

// DownloadAccountExport returns the generated bytes for a ready export.
func (s *Service) DownloadAccountExport(ctx context.Context, userID, id uuid.UUID, token string) ([]byte, error) {
	if s.exportStore == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "Export storage is not configured.", nil)
	}
	var rec AccountExportRecord
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		rec, err = s.exportStore.Get(ctx, tx, id, userID)
		return err
	})
	if err != nil {
		return nil, Translate(err)
	}
	if rec.Status != "ready" {
		return nil, apperr.Wrap(apperr.KindConflict, "export_not_ready", "The export is not ready.", nil)
	}
	if rec.ExpiresAt != nil && rec.ExpiresAt.Before(s.clock.Now().UTC()) {
		return nil, apperr.Wrap(apperr.KindGone, "export_expired", "The export has expired.", nil)
	}
	if token != "" && rec.DownloadTokenHash != "" {
		sum := sha256.Sum256([]byte(token))
		if hex.EncodeToString(sum[:]) != rec.DownloadTokenHash {
			return nil, apperr.Wrap(apperr.KindUnauthorized, "invalid_token", "The download token is invalid.", nil)
		}
	}
	if len(rec.Data) == 0 {
		return nil, apperr.Wrap(apperr.KindNotFound, "export_not_found", "The export data is missing.", nil)
	}
	return rec.Data, nil
}

// GenerateAccountExport builds the export payload for one queued request.
func (s *Service) GenerateAccountExport(ctx context.Context, exportID, userID uuid.UUID) error {
	now := s.clock.Now().UTC()
	if s.exportStore != nil {
		if err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			return s.exportStore.MarkRunning(ctx, tx, exportID)
		}); err != nil {
			s.log.WarnContext(ctx, "identity: mark export running failed", "export_id", exportID, "err", err)
		}
	}
	exp, err := s.ExportAccountData(ctx, userID)
	if err != nil {
		if s.exportStore != nil {
			if merr := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				return s.exportStore.MarkFailed(ctx, tx, exportID, err.Error())
			}); merr != nil {
				s.log.WarnContext(ctx, "identity: mark export failed failed", "export_id", exportID, "err", merr)
			}
		}
		return err
	}
	data, err := json.Marshal(exp)
	if err != nil {
		if s.exportStore != nil {
			if merr := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				return s.exportStore.MarkFailed(ctx, tx, exportID, err.Error())
			}); merr != nil {
				s.log.WarnContext(ctx, "identity: mark export failed failed", "export_id", exportID, "err", merr)
			}
		}
		return err
	}
	expires := now.Add(24 * time.Hour)
	if s.exportStore != nil {
		err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			return s.exportStore.MarkReady(ctx, tx, exportID, data, "", expires)
		})
		if err != nil {
			return err
		}
	}
	// Token is not returned through status; the endpoint is protected by auth.
	return nil
}
