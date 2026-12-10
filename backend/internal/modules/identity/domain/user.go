package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Status is the account state. A suspended account cannot sign in, book, join
// rooms or submit; a deleted account is gone from every public surface.
type Status string

// Account states (backend design §3).
const (
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
	StatusDeleted   Status = "deleted"
)

// Valid reports whether s is a known status.
func (s Status) Valid() bool {
	switch s {
	case StatusActive, StatusSuspended, StatusDeleted:
		return true
	default:
		return false
	}
}

// CanSignIn reports whether an account in this state may obtain tokens.
func (s Status) CanSignIn() bool { return s == StatusActive }

// Role is one authorisation role. Roles are additive: a user may hold several.
type Role string

// Roles (backend design §3). org_admin is reserved for B2 employer accounts.
const (
	RoleStudent  Role = "student"
	RoleMentor   Role = "mentor"
	RoleReviewer Role = "reviewer"
	RoleEmployer Role = "employer"
	RoleOrgAdmin Role = "org_admin"
	RoleAdmin    Role = "admin"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool {
	switch r {
	case RoleStudent, RoleMentor, RoleReviewer, RoleEmployer, RoleOrgAdmin, RoleAdmin:
		return true
	default:
		return false
	}
}

// Locale is the UI language. Arabic is the default for every new account.
type Locale string

// Supported locales.
const (
	LocaleArabic  Locale = "ar"
	LocaleEnglish Locale = "en"
)

// Valid reports whether l is a supported locale.
func (l Locale) Valid() bool { return l == LocaleArabic || l == LocaleEnglish }

// DefaultLocale is what a new account gets.
const DefaultLocale = LocaleArabic

// DefaultTimezone is what a new account gets until it is set.
const DefaultTimezone = "Africa/Cairo"

// Provider is a sign-in identity provider.
type Provider string

// Sign-in providers. Google is the MVP path; email backs magic links.
const (
	ProviderGoogle Provider = "google"
	ProviderEmail  Provider = "email"
)

// Valid reports whether p is a known provider.
func (p Provider) Valid() bool { return p == ProviderGoogle || p == ProviderEmail }

// MaxDisplayNameLength bounds the display name. The database enforces the same
// range so a direct write cannot exceed it.
const MaxDisplayNameLength = 80

// User is an account. Handle is nil until the student picks one.
type User struct {
	ID              uuid.UUID
	Email           string
	DisplayName     string
	Handle          *Handle
	HandleChangedAt *time.Time
	Locale          Locale
	Timezone        string
	AvatarMediaID   *uuid.UUID
	Status          Status
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}

// IsActive reports whether the account may act.
func (u User) IsActive() bool { return u.Status == StatusActive }

// NormalizeEmail trims and lowercases an address. The column is citext, so the
// stored value is case-insensitive either way; normalising keeps comparisons in
// Go honest too.
//
// The check is deliberately narrow: one "@", no whitespace or control
// characters, a non-empty local part, and a dotted domain. The provider is the
// authority on deliverability; this only keeps obviously bad input out of the
// table, where it would become a permanent 409 on sign-up.
func NormalizeEmail(email string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(email))
	if e == "" || len(e) > 254 {
		return "", ErrEmailInvalid
	}
	for _, r := range e {
		if r <= ' ' || r == 0x7f {
			return "", ErrEmailInvalid
		}
	}
	local, domainPart, found := strings.Cut(e, "@")
	if !found || local == "" || domainPart == "" {
		return "", ErrEmailInvalid
	}
	if strings.Contains(domainPart, "@") {
		return "", ErrEmailInvalid
	}
	if !strings.Contains(domainPart, ".") || strings.HasPrefix(domainPart, ".") ||
		strings.HasSuffix(domainPart, ".") || strings.Contains(domainPart, "..") {
		return "", ErrEmailInvalid
	}
	return e, nil
}

// NewUser builds an active account with the default locale and timezone.
// The email must already be normalised by the caller.
func NewUser(id uuid.UUID, email, displayName string, now time.Time) (User, error) {
	name, err := NormalizeDisplayName(displayName)
	if err != nil {
		return User{}, err
	}
	if email == "" {
		return User{}, ErrEmailInvalid
	}
	return User{
		ID:          id,
		Email:       email,
		DisplayName: name,
		Locale:      DefaultLocale,
		Timezone:    DefaultTimezone,
		Status:      StatusActive,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}, nil
}

// NormalizeDisplayName trims and bounds a display name.
func NormalizeDisplayName(name string) (string, error) {
	n := strings.TrimSpace(name)
	if n == "" {
		return "", ErrDisplayNameInvalid
	}
	if len([]rune(n)) > MaxDisplayNameLength {
		return "", ErrDisplayNameInvalid
	}
	return n, nil
}

// ProfileEdit is the set of fields a user may change about themselves.
type ProfileEdit struct {
	DisplayName string
	Locale      Locale
	Timezone    string
}

// Validate checks an edit. An empty locale or timezone means "leave it alone"
// and is filled from the current user by Apply.
func (e ProfileEdit) Validate() error {
	if _, err := NormalizeDisplayName(e.DisplayName); err != nil {
		return err
	}
	if e.Locale != "" && !e.Locale.Valid() {
		return ErrLocaleInvalid
	}
	if e.Timezone != "" && !ValidTimezone(e.Timezone) {
		return ErrTimezoneInvalid
	}
	return nil
}

// Apply returns the user with the edit applied. It does not mutate the receiver.
func (u User) Apply(e ProfileEdit) (User, error) {
	if err := e.Validate(); err != nil {
		return User{}, err
	}
	name, err := NormalizeDisplayName(e.DisplayName)
	if err != nil {
		return User{}, err
	}
	out := u
	out.DisplayName = name
	if e.Locale != "" {
		out.Locale = e.Locale
	}
	if e.Timezone != "" {
		out.Timezone = e.Timezone
	}
	return out, nil
}

// ValidTimezone reports whether tz is a loadable IANA zone name.
func ValidTimezone(tz string) bool {
	if tz == "" || tz == "Local" || tz == "UTC" {
		// UTC is allowed; Local is machine-dependent and must never be stored.
		return tz == "UTC"
	}
	_, err := time.LoadLocation(tz)
	return err == nil
}
