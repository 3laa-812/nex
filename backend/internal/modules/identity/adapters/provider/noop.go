// Package provider holds the identity module's sign-in provider adapters.
package provider

import (
	"context"
	"errors"

	"github.com/3laa-812/nex/backend/internal/modules/identity/app"
)

// Noop always fails to verify a proof. It keeps cmd/api runnable until a real
// provider (Google or email) is wired; tests inject their own.
type Noop struct{}

// Verify always fails, because no provider is configured.
func (Noop) Verify(context.Context, string) (app.VerifiedIdentity, error) {
	return app.VerifiedIdentity{}, errors.New("identity: no provider configured")
}
