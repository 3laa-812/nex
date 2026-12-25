package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EmailTokenBytes is the entropy of verification and reset tokens.
const EmailTokenBytes = 32

// dummyPasswordHash is compared against when an email is unknown, so response
// time does not reveal whether an account exists.
var dummyPasswordHash = []byte("$2a$10$7EqJtq98hPqEX7fNZaFWoOa2ZKm0eJ3gM4J1yQv5nKx8bZ0h1S2Ue")

// HashEmailToken is the stored form of a verification or reset token.
func HashEmailToken(plain string) []byte {
	sum := sha256.Sum256([]byte(plain))
	return sum[:]
}

// RegisterEmailCommand is one POST /v1/auth/email/register.
type RegisterEmailCommand struct {
	Email       string
	Password    string
	DisplayName string
	Locale      domain.Locale
}

// RegisterEmail creates an unverified email account and sends a verification
// link. An existing unverified account receives a fresh link instead. An
// existing verified account returns 409 email_taken.
func (s *Service) RegisterEmail(ctx context.Context, cmd RegisterEmailCommand) error {
	if s.creds == nil {
		return apperr.Wrap(apperr.KindUnavailable, "unavailable", "Email authentication is not configured.", nil)
	}
	email, err := domain.NormalizeEmail(cmd.Email)
	if err != nil {
		return Translate(err)
	}
	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return Translate(err)
	}
	name, err := domain.NormalizeDisplayName(cmd.DisplayName)
	if err != nil {
		return Translate(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cmd.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("identity: hash password: %w", err)
	}

	now := s.clock.Now().UTC()
	var (
		userID uuid.UUID
		locale = domain.DefaultLocale
		plain  string
	)
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, lookupErr := s.users.GetByEmail(ctx, tx, email)
		switch {
		case lookupErr == nil:
			if !u.Status.CanSignIn() {
				return domain.ErrUserNotActive
			}
			userID = u.ID
			locale = u.Locale
			cred, cerr := s.creds.GetCredential(ctx, tx, u.ID)
			switch {
			case cerr == nil:
				if cred.EmailVerifiedAt != nil {
					return domain.ErrEmailTaken
				}
				if err := s.creds.UpsertCredential(ctx, tx, domain.EmailCredential{
					UserID: u.ID, PasswordHash: string(hash),
				}); err != nil {
					return err
				}
			case errors.Is(cerr, domain.ErrCredentialNotFound):
				// A Google account claiming this email can add a password. The
				// email still has to be verified before password sign-in works.
				if err := s.creds.UpsertCredential(ctx, tx, domain.EmailCredential{
					UserID: u.ID, PasswordHash: string(hash),
				}); err != nil {
					return err
				}
				if err := s.users.LinkIdentity(ctx, tx, domain.ProviderEmail, email, u.ID); err != nil {
					return err
				}
			default:
				return cerr
			}
		case errors.Is(lookupErr, domain.ErrUserNotFound):
			if cmd.Locale != "" && !cmd.Locale.Valid() {
				return domain.ErrLocaleInvalid
			}
			if cmd.Locale != "" {
				locale = cmd.Locale
			}
			newUser, err := domain.NewUser(s.ids.New(), email, name, now)
			if err != nil {
				return err
			}
			newUser.Locale = locale
			if err := s.users.Insert(ctx, tx, newUser); err != nil {
				return err
			}
			userID = newUser.ID
			if err := s.creds.UpsertCredential(ctx, tx, domain.EmailCredential{
				UserID: userID, PasswordHash: string(hash),
			}); err != nil {
				return err
			}
			if err := s.users.LinkIdentity(ctx, tx, domain.ProviderEmail, email, userID); err != nil {
				return err
			}
			if err := s.roles.Grant(ctx, tx, userID, domain.RoleStudent); err != nil {
				return err
			}
			if err := s.appendEvent(ctx, tx, UserRegistered(s.ids.New(), userID, locale, now)); err != nil {
				return err
			}
		default:
			return lookupErr
		}

		token, err := s.issueEmailToken(ctx, tx, userID, domain.EmailTokenVerify, domain.VerifyTokenTTL, now)
		if err != nil {
			return err
		}
		plain = token
		return nil
	})
	if err != nil {
		return Translate(err)
	}
	link := s.emailLink("/verify-email", plain)
	if err := s.sendVerification(ctx, email, string(locale), link); err != nil {
		s.log.WarnContext(ctx, "identity: verification email failed", "user_id", userID, "err", err)
		return apperr.Wrap(apperr.KindUnavailable, "email_delivery_failed", "The verification email could not be sent. Try resend later.", err)
	}
	return nil
}

// VerifyEmail consumes a verification token and signs the user in.
func (s *Service) VerifyEmail(ctx context.Context, token, userAgent string) (Session, error) {
	if s.creds == nil {
		return Session{}, apperr.Wrap(apperr.KindUnavailable, "unavailable", "Email authentication is not configured.", nil)
	}
	if token == "" {
		return Session{}, Translate(domain.ErrEmailTokenInvalid)
	}
	now := s.clock.Now().UTC()
	var (
		userID  uuid.UUID
		user    domain.User
		roles   []domain.Role
		plain   string
		refresh domain.RefreshToken
	)
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		userID, err = s.creds.ConsumeEmailToken(ctx, tx, HashEmailToken(token), domain.EmailTokenVerify)
		if err != nil {
			return err
		}
		if err := s.creds.MarkEmailVerified(ctx, tx, userID, now); err != nil {
			return err
		}
		u, err := s.users.GetByID(ctx, tx, userID)
		if err != nil {
			return err
		}
		if !u.Status.CanSignIn() {
			return domain.ErrUserNotActive
		}
		user = u
		roles, err = s.roles.List(ctx, tx, userID)
		if err != nil {
			return err
		}
		plain, refresh, err = s.newRefreshToken(userID, userAgent, now)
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
	s.log.InfoContext(ctx, "identity: email verified", "user_id", userID)
	return session, nil
}

// EmailLoginCommand is one POST /v1/auth/email/login.
type EmailLoginCommand struct {
	Email     string
	Password  string
	UserAgent string
}

// LoginEmail verifies an email password and issues a token pair. An unverified
// account gets 403 email_not_verified.
func (s *Service) LoginEmail(ctx context.Context, cmd EmailLoginCommand) (Session, error) {
	if s.creds == nil {
		return Session{}, apperr.Wrap(apperr.KindUnavailable, "unavailable", "Email authentication is not configured.", nil)
	}
	email, err := domain.NormalizeEmail(cmd.Email)
	if err != nil {
		// Do not change the response for malformed emails: same as wrong password.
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
		if !u.Status.CanSignIn() {
			return domain.ErrUserNotActive
		}
		user = u
		roles, err = s.roles.List(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		plain, refresh, err = s.newRefreshToken(u.ID, cmd.UserAgent, now)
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
	return session, nil
}

// ResendVerification sends a fresh verification link when the account exists
// and is unverified. It always succeeds so it cannot enumerate accounts.
func (s *Service) ResendVerification(ctx context.Context, rawEmail string) error {
	if s.creds == nil {
		return nil
	}
	email, err := domain.NormalizeEmail(rawEmail)
	if err != nil {
		return nil
	}
	now := s.clock.Now().UTC()
	var plain string
	var found bool
	locale := domain.DefaultLocale
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByEmail(ctx, tx, email)
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if !u.Status.CanSignIn() {
			return nil
		}
		cred, err := s.creds.GetCredential(ctx, tx, u.ID)
		if err != nil || cred.EmailVerifiedAt != nil {
			return nil
		}
		token, err := s.issueEmailToken(ctx, tx, u.ID, domain.EmailTokenVerify, domain.VerifyTokenTTL, now)
		if err != nil {
			return err
		}
		plain = token
		locale = u.Locale
		found = true
		return nil
	})
	if err != nil {
		return Translate(err)
	}
	if found {
		if err := s.sendVerification(ctx, email, string(locale), s.emailLink("/verify-email", plain)); err != nil {
			s.log.WarnContext(ctx, "identity: verification email resend failed", "err", err)
		}
	}
	return nil
}

// ForgotPassword sends a reset link when the account has a password. It always
// succeeds so it cannot enumerate accounts.
func (s *Service) ForgotPassword(ctx context.Context, rawEmail string) error {
	if s.creds == nil {
		return nil
	}
	email, err := domain.NormalizeEmail(rawEmail)
	if err != nil {
		return nil
	}
	now := s.clock.Now().UTC()
	var plain string
	var found bool
	locale := domain.DefaultLocale
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByEmail(ctx, tx, email)
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if !u.Status.CanSignIn() {
			return nil
		}
		if _, err := s.creds.GetCredential(ctx, tx, u.ID); err != nil {
			return nil
		}
		token, err := s.issueEmailToken(ctx, tx, u.ID, domain.EmailTokenReset, domain.ResetTokenTTL, now)
		if err != nil {
			return err
		}
		plain = token
		locale = u.Locale
		found = true
		return nil
	})
	if err != nil {
		return Translate(err)
	}
	if found {
		if err := s.sendReset(ctx, email, string(locale), s.emailLink("/reset-password", plain)); err != nil {
			s.log.WarnContext(ctx, "identity: password reset email failed", "err", err)
		}
	}
	return nil
}

// ResetPassword consumes a reset token, stores the new password and revokes
// every existing session of the account.
func (s *Service) ResetPassword(ctx context.Context, token, newPassword string) error {
	if s.creds == nil {
		return apperr.Wrap(apperr.KindUnavailable, "unavailable", "Email authentication is not configured.", nil)
	}
	if err := domain.ValidatePassword(newPassword); err != nil {
		return Translate(err)
	}
	if token == "" {
		return Translate(domain.ErrEmailTokenInvalid)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("identity: hash password: %w", err)
	}
	now := s.clock.Now().UTC()
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		userID, err := s.creds.ConsumeEmailToken(ctx, tx, HashEmailToken(token), domain.EmailTokenReset)
		if err != nil {
			return err
		}
		if err := s.creds.UpsertCredential(ctx, tx, domain.EmailCredential{
			UserID: userID, PasswordHash: string(hash),
		}); err != nil {
			return err
		}
		if err := s.creds.MarkEmailVerified(ctx, tx, userID, now); err != nil {
			return err
		}
		_, err = s.tokens.RevokeUser(ctx, tx, userID)
		return err
	})
	if err != nil {
		return Translate(err)
	}
	return nil
}

// issueEmailToken invalidates older tokens of the same purpose and stores a
// new hashed token. It returns the plaintext token once.
func (s *Service) issueEmailToken(ctx context.Context, tx db.Tx, userID uuid.UUID, purpose string, ttl time.Duration, now time.Time) (string, error) {
	if err := s.creds.DeleteEmailTokens(ctx, tx, userID, purpose); err != nil {
		return "", err
	}
	raw := make([]byte, EmailTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("identity: generate email token: %w", err)
	}
	plain := base64.RawURLEncoding.EncodeToString(raw)
	tok := domain.EmailToken{
		ID:        s.ids.New(),
		UserID:    userID,
		Purpose:   purpose,
		TokenHash: HashEmailToken(plain),
		ExpiresAt: now.Add(ttl),
		CreatedAt: now,
	}
	if err := s.creds.InsertEmailToken(ctx, tx, tok); err != nil {
		return "", err
	}
	return plain, nil
}

func (s *Service) emailLink(path, token string) string {
	base := strings.TrimRight(s.cfg.AppURL, "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	return base + path + "?token=" + url.QueryEscape(token)
}

func (s *Service) sendVerification(ctx context.Context, to, locale, link string) error {
	if s.mailer == nil {
		// Never log the recipient or the link: the link embeds a single-use
		// token, and both are personal data.
		s.log.WarnContext(ctx, "identity: mailer is not configured; verification email not sent")
		return nil
	}
	return s.mailer.SendVerification(ctx, to, locale, link)
}

func (s *Service) sendReset(ctx context.Context, to, locale, link string) error {
	if s.mailer == nil {
		s.log.WarnContext(ctx, "identity: mailer is not configured; password reset email not sent")
		return nil
	}
	return s.mailer.SendPasswordReset(ctx, to, locale, link)
}
