// Package auth holds the authenticated principal, the JWT signer and verifier,
// and the role middleware (backend design §16, ADR-0007).
package auth

import (
	"context"

	"github.com/google/uuid"
)

// Principal is the authenticated caller of one request.
type Principal struct {
	UserID uuid.UUID
	Roles  []string
	// SessionID is the "sid" claim. Logout and token families use it.
	SessionID string
}

// Has reports whether the principal holds role.
func (p Principal) Has(role string) bool {
	for _, r := range p.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAny reports whether the principal holds at least one of roles.
func (p Principal) HasAny(roles ...string) bool {
	for _, role := range roles {
		if p.Has(role) {
			return true
		}
	}
	return false
}

type ctxKey struct{}

// WithPrincipal stores p in ctx. The auth middleware does this once per
// request; handlers only read it.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// PrincipalFrom returns the principal of the request.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}
