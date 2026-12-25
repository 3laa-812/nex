package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Password bounds. bcrypt only uses the first 72 bytes, so the maximum is 72.
const (
	MinPasswordLength = 8
	MaxPasswordLength = 72
)

// Email token purposes.
const (
	EmailTokenVerify = "verify_email"
	EmailTokenReset  = "reset_password"
)

// Email token lifetimes.
const (
	VerifyTokenTTL = 24 * time.Hour
	ResetTokenTTL  = time.Hour
)

// ValidatePassword checks the password policy. Passwords are never trimmed.
func ValidatePassword(password string) error {
	if len(password) < MinPasswordLength || len(password) > MaxPasswordLength {
		return ErrPasswordInvalid
	}
	if strings.TrimSpace(password) == "" {
		return ErrPasswordInvalid
	}
	return nil
}

// EmailCredential is the stored password credential of one account.
type EmailCredential struct {
	UserID          uuid.UUID
	PasswordHash    string
	EmailVerifiedAt *time.Time
}

// EmailToken is one hashed verification or reset token.
type EmailToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Purpose   string
	TokenHash []byte
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}
