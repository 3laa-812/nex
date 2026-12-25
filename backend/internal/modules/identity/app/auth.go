package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// RefreshTokenBytes is the entropy of a refresh token: 256 bits, as the
// contract requires (docs/BE/04-api-contract.md §2).
const RefreshTokenBytes = 32

// Session is what a successful sign-in or refresh returns.
type Session struct {
	User          UserView
	AccessToken   string
	AccessExpiry  time.Time
	RefreshToken  string
	RefreshExpiry time.Time
}

// ExchangeCommand is one POST /v1/auth/exchange.
type ExchangeCommand struct {
	// Proof is the provider's ID token.
	Proof string
	// UserAgent is stored with the refresh token so a user can see their
	// sessions later.
	UserAgent string
}

// Exchange verifies a provider proof, finds or creates the account, and issues
// a token pair. A first sign-in creates the user, links the identity, grants the
// student role and appends user.registered, all in one transaction.
func (s *Service) Exchange(ctx context.Context, cmd ExchangeCommand) (Session, error) {
	if cmd.Proof == "" {
		return Session{}, Translate(domain.ErrIdentitySubjectEmpty)
	}
	// The provider call is a network round trip, so it happens before the
	// transaction opens (backend design §7: no network call inside a tx).
	identity, err := s.provider.Verify(ctx, cmd.Proof)
	if err != nil {
		// A proof the provider does not accept is a failed sign-in, not a
		// server fault, so it stays a 401 (docs/BE/04-api-contract.md §2).
		return Session{}, apperr.Wrap(apperr.KindUnauthorized, CodeInvalidProof,
			"The sign-in proof was rejected.", fmt.Errorf("identity: verify proof: %w", err))
	}
	if identity.Subject == "" {
		return Session{}, Translate(domain.ErrIdentitySubjectEmpty)
	}
	if !identity.Provider.Valid() {
		return Session{}, Translate(domain.ErrIdentityInvalid)
	}
	// An identity may only create or link an account when the provider has
	// verified its email. Otherwise an attacker could claim another person's
	// address and take over the account keyed by it.
	if identity.Email != "" && !identity.EmailVerified {
		return Session{}, apperr.Wrap(apperr.KindUnauthorized, CodeInvalidProof,
			"The sign-in proof email is not verified.", nil)
	}

	now := s.clock.Now()
	var (
		user    domain.User
		roles   []domain.Role
		created bool
		plain   string
		refresh domain.RefreshToken
	)

	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByAuthIdentity(ctx, tx, identity.Provider, identity.Subject)
		switch {
		case err == nil:
			// Returning user.
			user = u
		case errors.Is(err, domain.ErrUserNotFound):
			// First sign-in: create the account. A provider that does not share
			// an email cannot create one, because email is the account key.
			if identity.Email == "" {
				return domain.ErrEmailInvalid
			}
			email, err := domain.NormalizeEmail(identity.Email)
			if err != nil {
				return err
			}
			// The same person may already exist through another provider. Link
			// the identity instead of failing on the unique email.
			existing, lookupErr := s.users.GetByEmail(ctx, tx, email)
			switch {
			case lookupErr == nil:
				user = existing
			case errors.Is(lookupErr, domain.ErrUserNotFound):
				newUser, err := domain.NewUser(s.ids.New(), email, identity.Name, now)
				if err != nil {
					return err
				}
				if err := s.users.Insert(ctx, tx, newUser); err != nil {
					return err
				}
				user = newUser
				created = true
			default:
				return lookupErr
			}
			if err := s.users.LinkIdentity(ctx, tx, identity.Provider, identity.Subject, user.ID); err != nil {
				return err
			}
			if created {
				// Every new account starts as a student: the role is what the
				// onboarding flow and the dashboard key off.
				if err := s.roles.Grant(ctx, tx, user.ID, domain.RoleStudent); err != nil {
					return err
				}
				if err := s.appendEvent(ctx, tx, UserRegistered(s.ids.New(), user.ID, user.Locale, now)); err != nil {
					return err
				}
			}
		default:
			return err
		}

		// A suspended or deleted account cannot sign in (domain rules §2).
		if !user.Status.CanSignIn() {
			return domain.ErrUserNotActive
		}

		roles, err = s.roles.List(ctx, tx, user.ID)
		if err != nil {
			return err
		}

		plain, refresh, err = s.newRefreshToken(user.ID, cmd.UserAgent, now)
		if err != nil {
			return err
		}
		return s.tokens.Insert(ctx, tx, refresh)
	})
	if err != nil {
		return Session{}, Translate(err)
	}

	session, err := s.issue(user, roles, plain, refresh.ExpiresAt)
	if err != nil {
		return Session{}, err
	}
	s.log.InfoContext(ctx, "identity: signed in", "user_id", user.ID, "created", created)
	return session, nil
}

// RefreshCommand is one POST /v1/auth/refresh.
type RefreshCommand struct {
	Token     string
	UserAgent string
}

// Refresh rotates a refresh token. Rotation is guarded in SQL, so two parallel
// refreshes with the same token produce one winner. A token replayed after the
// grace window revokes the whole family: that is theft, not a retry.
func (s *Service) Refresh(ctx context.Context, cmd RefreshCommand) (Session, error) {
	if cmd.Token == "" {
		return Session{}, Translate(domain.ErrTokenNotFound)
	}
	hash := HashRefreshToken(cmd.Token)
	now := s.clock.Now()

	var (
		user    domain.User
		roles   []domain.Role
		plain   string
		refresh domain.RefreshToken
	)

	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		current, err := s.tokens.GetByHash(ctx, tx, hash)
		if err != nil {
			return err
		}
		if err := current.Usable(now); err != nil {
			return err
		}

		if current.UsedAt != nil {
			// Already rotated. Inside the grace window this is the BFF retrying;
			// outside it, the token leaked.
			if domain.ClassifyReuse(current, now) == domain.ReuseTheft {
				if _, err := s.tokens.RevokeFamily(ctx, tx, current.FamilyID); err != nil {
					return err
				}
				s.log.WarnContext(ctx, "identity: refresh token reuse, family revoked",
					"user_id", current.UserID, "family_id", current.FamilyID)
				return domain.ErrTokenUsed
			}
			// Grace replay: issue a new pair in the same family without
			// revoking anything. The old token stays used.
			plain, refresh, err = s.newRefreshToken(current.UserID, cmd.UserAgent, now)
			if err != nil {
				return err
			}
			refresh.FamilyID = current.FamilyID
			if err := s.tokens.Insert(ctx, tx, refresh); err != nil {
				return err
			}
		} else {
			won, err := s.tokens.MarkUsed(ctx, tx, current.ID)
			if err != nil {
				return err
			}
			if !won {
				// Another request rotated it between our read and our write.
				// Treat it as a grace retry: the winner already issued a token.
				return domain.ErrTokenUsed
			}
			plain, refresh, err = s.newRefreshToken(current.UserID, cmd.UserAgent, now)
			if err != nil {
				return err
			}
			refresh.FamilyID = current.FamilyID
			if err := s.tokens.Insert(ctx, tx, refresh); err != nil {
				return err
			}
		}

		u, err := s.users.GetByID(ctx, tx, current.UserID)
		if err != nil {
			return err
		}
		if !u.Status.CanSignIn() {
			return domain.ErrUserNotActive
		}
		user = u
		roles, err = s.roles.List(ctx, tx, u.ID)
		return err
	})
	if err != nil {
		return Session{}, Translate(err)
	}

	session, err := s.issue(user, roles, plain, refresh.ExpiresAt)
	if err != nil {
		return Session{}, err
	}
	return session, nil
}

// LogoutCommand is one POST /v1/auth/logout.
type LogoutCommand struct {
	// RefreshToken identifies the family to revoke. It is optional: a client
	// that lost it still gets its access token dropped by the caller.
	RefreshToken string
	// UserID is the authenticated principal. When no refresh token is given,
	// every session of the user is revoked.
	UserID uuid.UUID
}

// Logout revokes the token family of the presented refresh token, or every
// session of the user when no token is presented.
func (s *Service) Logout(ctx context.Context, cmd LogoutCommand) error {
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if cmd.RefreshToken != "" {
			current, err := s.tokens.GetByHash(ctx, tx, HashRefreshToken(cmd.RefreshToken))
			switch {
			case err == nil:
				// Only the owner may revoke a family; a token presented by
				// someone else must not log the real user out.
				if cmd.UserID != uuid.Nil && current.UserID != cmd.UserID {
					return domain.ErrTokenNotFound
				}
				_, err = s.tokens.RevokeFamily(ctx, tx, current.FamilyID)
				return err
			case errors.Is(err, domain.ErrTokenNotFound):
				// Already gone: logout is idempotent.
				return nil
			default:
				return err
			}
		}
		if cmd.UserID == uuid.Nil {
			return nil
		}
		_, err := s.tokens.RevokeUser(ctx, tx, cmd.UserID)
		return err
	})
	if err != nil {
		return Translate(err)
	}
	return nil
}

// newRefreshToken mints a plaintext token and its stored row. The plaintext is
// returned once and never stored.
func (s *Service) newRefreshToken(userID uuid.UUID, userAgent string, now time.Time) (string, domain.RefreshToken, error) {
	raw := make([]byte, RefreshTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", domain.RefreshToken{}, fmt.Errorf("identity: generate refresh token: %w", err)
	}
	plain := base64.RawURLEncoding.EncodeToString(raw)
	var agent *string
	if userAgent != "" {
		agent = &userAgent
	}
	tok := domain.NewRefreshToken(s.ids.New(), userID, s.ids.New(), HashRefreshToken(plain), now, agent)
	if s.cfg.RefreshTTL > 0 {
		tok.ExpiresAt = now.UTC().Add(s.cfg.RefreshTTL)
	}
	return plain, tok, nil
}

// issue signs the access token and assembles the session.
func (s *Service) issue(u domain.User, roles []domain.Role, refresh string, refreshExpiry time.Time) (Session, error) {
	roleStrings := make([]string, 0, len(roles))
	for _, r := range roles {
		roleStrings = append(roleStrings, string(r))
	}
	tok, err := s.signer.Sign(auth.Principal{
		UserID:    u.ID,
		Roles:     roleStrings,
		SessionID: u.ID.String(),
	})
	if err != nil {
		return Session{}, fmt.Errorf("identity: sign access token: %w", err)
	}
	return Session{
		User:          toUserView(u, roles),
		AccessToken:   tok.Token,
		AccessExpiry:  tok.ExpiresAt,
		RefreshToken:  refresh,
		RefreshExpiry: refreshExpiry,
	}, nil
}

// HashRefreshToken is the stored form of a refresh token: SHA-256 of the
// plaintext. A database leak therefore does not leak usable tokens, and lookup
// stays a single indexed equality.
func HashRefreshToken(plain string) []byte {
	sum := sha256.Sum256([]byte(plain))
	return sum[:]
}
