package app

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Me is the signed-in user as GET /v1/me returns it: identity plus the resolved
// flags and entitlements the BFF needs once per session.
type Me struct {
	User         UserView
	Flags        map[string]bool
	Entitlements []string
	// HandleChangedAt is when the handle was last set, so the client can show
	// the next date it may change.
	HandleChangedAt *time.Time
	// HandleChangeableAt is nil when the handle may change now.
	HandleChangeableAt *time.Time
}

// NotifyReader is the notify module port for the bootstrap summary.
type NotifyReader interface {
	UnreadCount(ctx context.Context, userID uuid.UUID) (int, error)
	SyncCursor(ctx context.Context, userID uuid.UUID) (int64, error)
}

// Bootstrap is GET /v1/me/bootstrap: everything the app shell needs in one call.
type Bootstrap struct {
	Me Me
	// UnreadCount is the caller's unread inbox count.
	UnreadCount int
	// SyncCursor is the latest per-user sync sequence.
	SyncCursor int64
	// OnboardingDone reports whether the student profile is complete enough to
	// show the dashboard instead of the onboarding flow.
	OnboardingDone bool
}

// GetMe returns the caller's account, roles, flags and entitlements.
func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (Me, error) {
	var out Me
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, userID)
		if err != nil {
			return err
		}
		roles, err := s.roles.List(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = s.meView(ctx, u, roles)
		return nil
	})
	if err != nil {
		return Me{}, Translate(err)
	}
	return out, nil
}

// Bootstrap returns the app shell payload.
func (s *Service) Bootstrap(ctx context.Context, userID uuid.UUID) (Bootstrap, error) {
	var out Bootstrap
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, userID)
		if err != nil {
			return err
		}
		roles, err := s.roles.List(ctx, tx, userID)
		if err != nil {
			return err
		}
		out.Me = s.meView(ctx, u, roles)

		// A student who has not finished onboarding gets the onboarding flow.
		// A mentor or admin has no student profile and is not sent there.
		if hasRole(roles, domain.RoleStudent) {
			p, err := s.profiles.GetStudent(ctx, tx, userID)
			switch {
			case err == nil:
				out.OnboardingDone = p.OnboardingDone
			case errors.Is(err, domain.ErrProfileNotFound):
				out.OnboardingDone = false
			default:
				return err
			}
		} else {
			out.OnboardingDone = true
		}
		return nil
	})
	if err != nil {
		return Bootstrap{}, Translate(err)
	}
	if s.notify != nil {
		unread, err := s.notify.UnreadCount(ctx, userID)
		if err != nil {
			return Bootstrap{}, Translate(err)
		}
		cursor, err := s.notify.SyncCursor(ctx, userID)
		if err != nil {
			return Bootstrap{}, Translate(err)
		}
		out.UnreadCount = unread
		out.SyncCursor = cursor
	}
	return out, nil
}

// UpdateMeCommand is one PATCH /v1/me. Nil fields are left unchanged.
type UpdateMeCommand struct {
	UserID      uuid.UUID
	DisplayName *string
	Locale      *domain.Locale
	Timezone    *string
	// Handle is set through its own path because it carries a change window.
	Handle *string
}

// UpdateMe applies a partial profile edit and returns the new state.
func (s *Service) UpdateMe(ctx context.Context, cmd UpdateMeCommand) (Me, error) {
	now := s.clock.Now()
	var out Me

	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, cmd.UserID)
		if err != nil {
			return err
		}
		if !u.IsActive() {
			return domain.ErrUserNotActive
		}

		// Build the edit from the current values, then overlay what was sent.
		// PATCH semantics: an absent field keeps its value.
		edit := domain.ProfileEdit{
			DisplayName: u.DisplayName,
			Locale:      u.Locale,
			Timezone:    u.Timezone,
		}
		if cmd.DisplayName != nil {
			edit.DisplayName = *cmd.DisplayName
		}
		if cmd.Locale != nil {
			edit.Locale = *cmd.Locale
		}
		if cmd.Timezone != nil {
			edit.Timezone = *cmd.Timezone
		}
		updated, err := u.Apply(edit)
		if err != nil {
			return err
		}

		// Only write when something actually changed, so a no-op PATCH does not
		// bump updated_at or emit an event.
		if updated.DisplayName != u.DisplayName || updated.Locale != u.Locale || updated.Timezone != u.Timezone {
			u, err = s.users.UpdateProfile(ctx, tx, updated)
			if err != nil {
				return err
			}
		}

		if cmd.Handle != nil {
			u, err = s.setHandle(ctx, tx, u, *cmd.Handle, now)
			if err != nil {
				return err
			}
		}

		roles, err := s.roles.List(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		out = s.meView(ctx, u, roles)
		return nil
	})
	if err != nil {
		return Me{}, Translate(err)
	}
	return out, nil
}

// setHandle validates and writes a handle inside the caller's transaction.
// The 30-day window is checked here for a clear error and again in the UPDATE
// so two racing requests cannot both win.
func (s *Service) setHandle(ctx context.Context, tx db.Tx, u domain.User, raw string, now time.Time) (domain.User, error) {
	h, err := domain.ParseHandle(raw)
	if err != nil {
		return domain.User{}, err
	}
	if err := domain.HandleChangeAllowed(u.Handle, u.HandleChangedAt, h, now); err != nil {
		return domain.User{}, err
	}
	if u.Handle != nil && *u.Handle == h {
		// Same handle: nothing to write, and it must not consume the window.
		return u, nil
	}
	// The window start is the earliest timestamp that still blocks a change.
	windowStart := now.Add(-domain.HandleChangeWindow)
	updated, err := s.users.SetHandle(ctx, tx, u.ID, h, windowStart)
	if err != nil {
		return domain.User{}, err
	}
	return updated, nil
}

// meView assembles the /v1/me payload, including the resolved flags.
func (s *Service) meView(ctx context.Context, u domain.User, roles []domain.Role) Me {
	roleStrings := make([]string, 0, len(roles))
	for _, r := range roles {
		roleStrings = append(roleStrings, string(r))
	}
	flags := map[string]bool{}
	if s.flags != nil {
		flags = s.flags.Resolve(ctx, u.ID, roleStrings, string(u.Locale))
	}
	out := Me{
		User:            toUserView(u, roles),
		Flags:           flags,
		Entitlements:    entitlements(roles),
		HandleChangedAt: u.HandleChangedAt,
	}
	if u.HandleChangedAt != nil {
		next := u.HandleChangedAt.UTC().Add(domain.HandleChangeWindow)
		if next.After(s.clock.Now()) {
			out.HandleChangeableAt = &next
		}
	}
	return out
}

// entitlements maps roles to the plan features the client may show. In the MVP
// everything is free; the list exists so the client has a stable shape and B2
// can add Pro without a contract change.
func entitlements(roles []domain.Role) []string {
	out := []string{"core"}
	if hasRole(roles, domain.RoleMentor) {
		out = append(out, "mentor")
	}
	if hasRole(roles, domain.RoleAdmin) {
		out = append(out, "admin")
	}
	return out
}

func hasRole(roles []domain.Role, want domain.Role) bool {
	for _, r := range roles {
		if r == want {
			return true
		}
	}
	return false
}
