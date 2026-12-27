package app

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// AdminRoleCounter counts active users holding the admin role inside a
// transaction. It guards first-admin bootstrap (D-01) and last-admin
// protection (D-02).
type AdminRoleCounter interface {
	CountActiveAdmins(ctx context.Context, tx db.Tx) (int, error)
}

func (s *Service) countActiveAdmins(ctx context.Context, tx db.Tx) (int, error) {
	c, ok := s.roles.(AdminRoleCounter)
	if !ok {
		return 0, apperr.Wrap(apperr.KindInternal, "admin_counter_unavailable", "Admin role counter is not configured.", nil)
	}
	return c.CountActiveAdmins(ctx, tx)
}

func isAdminManagedRole(role domain.Role) bool {
	return role == domain.RoleAdmin || role == domain.RoleReviewer
}

// BootstrapAdmin grants the first admin role via the guarded CLI (D-01).
// The target account must already exist, be active, and have a verified email.
// It refuses to run once any active admin exists.
func (s *Service) BootstrapAdmin(ctx context.Context, rawEmail string) (uuid.UUID, error) {
	email, err := domain.NormalizeEmail(rawEmail)
	if err != nil {
		return uuid.Nil, apperr.BadRequest("A valid verified email is required.")
	}
	var targetID uuid.UUID
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		n, err := s.countActiveAdmins(ctx, tx)
		if err != nil {
			return err
		}
		if n > 0 {
			return apperr.Wrap(apperr.KindConflict, "admin_already_exists", "An active admin already exists; use the admin role API.", nil)
		}
		u, err := s.users.GetByEmail(ctx, tx, email)
		if errors.Is(err, domain.ErrUserNotFound) {
			return apperr.Wrap(apperr.KindNotFound, "user_not_found", "No account exists for that email.", err)
		}
		if err != nil {
			return err
		}
		if u.Status != domain.StatusActive {
			return apperr.Wrap(apperr.KindConflict, "invalid_state", "The target account must be active.", nil)
		}
		if s.creds != nil {
			cred, cerr := s.creds.GetCredential(ctx, tx, u.ID)
			if cerr == nil && cred.EmailVerifiedAt == nil {
				return apperr.Wrap(apperr.KindConflict, "email_not_verified", "The target account email must be verified.", nil)
			}
			if cerr != nil && !errors.Is(cerr, domain.ErrCredentialNotFound) {
				return cerr
			}
		}
		if err := s.roles.Grant(ctx, tx, u.ID, domain.RoleAdmin); err != nil {
			return err
		}
		if _, err := s.tokens.RevokeUser(ctx, tx, u.ID); err != nil {
			return err
		}
		targetID = u.ID
		return s.audit.Record(ctx, tx, AuditEntry{
			ActorID:    u.ID,
			Action:     "identity.admin.bootstrap",
			TargetType: "user",
			TargetID:   u.ID,
			Meta:       map[string]any{"role": string(domain.RoleAdmin), "source": "cli"},
		})
	})
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) {
			return uuid.Nil, err
		}
		return uuid.Nil, Translate(err)
	}
	return targetID, nil
}

// GrantRole grants an admin-managed role (admin or reviewer) to a target user
// with a mandatory reason and audit record (D-02, D-03). Self-escalation is
// rejected. Mentor approval never grants reviewer automatically.
func (s *Service) GrantRole(ctx context.Context, actorID, targetUserID uuid.UUID, role domain.Role, reason string) error {
	reason = strings.TrimSpace(reason)
	if !isAdminManagedRole(role) {
		return apperr.BadRequest("Only admin or reviewer roles can be managed through this operation.")
	}
	if reason == "" {
		return apperr.BadRequest("A reason is required to grant a role.")
	}
	if actorID == targetUserID {
		return apperr.Wrap(apperr.KindForbidden, "self_escalation_forbidden", "Admins cannot grant roles to themselves.", nil)
	}
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, targetUserID)
		if errors.Is(err, domain.ErrUserNotFound) {
			return apperr.Wrap(apperr.KindNotFound, "user_not_found", "Target user not found.", err)
		}
		if err != nil {
			return err
		}
		if u.Status != domain.StatusActive {
			return apperr.Wrap(apperr.KindConflict, "invalid_state", "Cannot grant a role to an inactive account.", nil)
		}
		if err := s.roles.Grant(ctx, tx, targetUserID, role); err != nil {
			return err
		}
		// Revoke existing refresh tokens so role changes take effect promptly.
		if _, err := s.tokens.RevokeUser(ctx, tx, targetUserID); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, AuditEntry{
			ActorID:    actorID,
			Action:     "identity.role.granted",
			TargetType: "user",
			TargetID:   targetUserID,
			Meta:       map[string]any{"role": string(role), "reason": reason},
		})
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

// RevokeRole revokes an admin-managed role (admin or reviewer) with a
// mandatory reason and audit record (D-02, D-03). The last active admin cannot
// be revoked.
func (s *Service) RevokeRole(ctx context.Context, actorID, targetUserID uuid.UUID, role domain.Role, reason string) error {
	reason = strings.TrimSpace(reason)
	if !isAdminManagedRole(role) {
		return apperr.BadRequest("Only admin or reviewer roles can be managed through this operation.")
	}
	if reason == "" {
		return apperr.BadRequest("A reason is required to revoke a role.")
	}
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if role == domain.RoleAdmin {
			n, err := s.countActiveAdmins(ctx, tx)
			if err != nil {
				return err
			}
			if n <= 1 {
				return apperr.Wrap(apperr.KindConflict, "last_admin_protected", "Cannot revoke the last active admin.", nil)
			}
		}
		revoked, err := s.roles.Revoke(ctx, tx, targetUserID, role)
		if err != nil {
			return err
		}
		if !revoked {
			return apperr.Wrap(apperr.KindNotFound, "role_not_found", "The user does not hold that role.", nil)
		}
		if _, err := s.tokens.RevokeUser(ctx, tx, targetUserID); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, AuditEntry{
			ActorID:    actorID,
			Action:     "identity.role.revoked",
			TargetType: "user",
			TargetID:   targetUserID,
			Meta:       map[string]any{"role": string(role), "reason": reason},
		})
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

// SuspendUserWithReason suspends an account with a mandatory reason, revokes
// all active refresh tokens, and appends an audit record (D-06).
func (s *Service) SuspendUserWithReason(ctx context.Context, actorID, userID uuid.UUID, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return apperr.BadRequest("A reason is required to suspend an account.")
	}
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, userID)
		if errors.Is(err, domain.ErrUserNotFound) {
			return apperr.Wrap(apperr.KindNotFound, "user_not_found", "Target user not found.", err)
		}
		if err != nil {
			return err
		}
		if u.Status == domain.StatusDeleted {
			return apperr.Wrap(apperr.KindConflict, "invalid_state", "Cannot suspend a deleted account.", nil)
		}
		if err := s.users.SetStatus(ctx, tx, userID, domain.StatusSuspended); err != nil {
			return err
		}
		if _, err := s.tokens.RevokeUser(ctx, tx, userID); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, AuditEntry{
			ActorID:    actorID,
			Action:     "identity.account.suspended",
			TargetType: "user",
			TargetID:   userID,
			Meta:       map[string]any{"reason": reason},
		})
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

// ReactivateUser restores a suspended account to active with a mandatory
// reason and audit record (D-06). Deleted/purged accounts cannot be reactivated.
func (s *Service) ReactivateUser(ctx context.Context, actorID, userID uuid.UUID, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return apperr.BadRequest("A reason is required to reactivate an account.")
	}
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, userID)
		if errors.Is(err, domain.ErrUserNotFound) {
			return apperr.Wrap(apperr.KindNotFound, "user_not_found", "Target user not found.", err)
		}
		if err != nil {
			return err
		}
		if u.Status != domain.StatusSuspended {
			return apperr.Wrap(apperr.KindConflict, "invalid_state", "Only suspended accounts can be reactivated.", nil)
		}
		if err := s.users.SetStatus(ctx, tx, userID, domain.StatusActive); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, AuditEntry{
			ActorID:    actorID,
			Action:     "identity.account.reactivated",
			TargetType: "user",
			TargetID:   userID,
			Meta:       map[string]any{"reason": reason},
		})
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
