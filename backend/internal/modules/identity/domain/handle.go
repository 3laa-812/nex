package domain

import (
	"strings"
	"time"
)

// Handle is a public profile slug: the address of a Proof Profile
// (/profiles/<handle>). Rules (domain rules §2): 3 to 30 characters, lowercase
// letters, digits and hyphens, no leading or trailing hyphen, unique
// case-insensitively, never a reserved word.
type Handle string

// Handle length bounds. The database CHECK enforces the same range.
const (
	MinHandleLength = 3
	MaxHandleLength = 30
)

// HandleChangeWindow is how long a handle is locked after a change
// (domain rules §2 [ASSUMPTION]).
const HandleChangeWindow = 30 * 24 * time.Hour

// reservedHandles are words that would collide with a route, a brand or a
// support address. Lowercase; the comparison is case-insensitive.
var reservedHandles = map[string]struct{}{
	"admin": {}, "administrator": {}, "api": {}, "app": {}, "auth": {},
	"billing": {}, "blog": {}, "careers": {}, "contact": {}, "dashboard": {},
	"docs": {}, "employers": {}, "help": {}, "home": {}, "jobs": {},
	"login": {}, "logout": {}, "me": {}, "mentor": {}, "mentors": {},
	"missions": {}, "nex": {}, "notifications": {}, "null": {}, "org": {},
	"privacy": {}, "profiles": {}, "roadmaps": {}, "rooms": {}, "root": {},
	"search": {}, "security": {}, "settings": {}, "signup": {}, "simulations": {},
	"static": {}, "status": {}, "student": {}, "students": {}, "support": {},
	"system": {}, "team": {}, "terms": {}, "undefined": {}, "user": {},
	"users": {}, "verify": {}, "www": {},
}

// ParseHandle validates raw and returns it as a Handle. It rejects anything the
// database CHECK would reject, plus the reserved words, so the user gets a
// field error instead of a 500 from a constraint.
func ParseHandle(raw string) (Handle, error) {
	h := strings.ToLower(strings.TrimSpace(raw))
	if len(h) < MinHandleLength || len(h) > MaxHandleLength {
		return "", ErrHandleInvalid
	}
	if strings.HasPrefix(h, "-") || strings.HasSuffix(h, "-") {
		return "", ErrHandleInvalid
	}
	for _, r := range h {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '-':
		default:
			return "", ErrHandleInvalid
		}
	}
	if _, taken := reservedHandles[h]; taken {
		return "", ErrHandleReserved
	}
	return Handle(h), nil
}

// String returns the handle as a plain string.
func (h Handle) String() string { return string(h) }

// IsReserved reports whether h is a reserved word. It lets the app explain a
// rejection without re-parsing.
func IsReserved(h string) bool {
	_, ok := reservedHandles[strings.ToLower(strings.TrimSpace(h))]
	return ok
}

// HandleChangeAllowed reports whether a user may set a new handle now.
// A user who never set one may always do so; after that, once per window.
// A request for the handle the user already has is not a change and is allowed
// (the app treats it as a no-op).
func HandleChangeAllowed(current *Handle, changedAt *time.Time, next Handle, now time.Time) error {
	if current != nil && *current == next {
		return nil
	}
	if current == nil || changedAt == nil {
		return nil
	}
	if now.UTC().Before(changedAt.UTC().Add(HandleChangeWindow)) {
		return ErrHandleLocked
	}
	return nil
}
