package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

func verifiedGoogle(email string) VerifiedIdentity {
	return VerifiedIdentity{
		Provider:      domain.ProviderGoogle,
		Subject:       "google-sub-1",
		Email:         email,
		EmailVerified: true,
		Name:          "Student",
	}
}

func TestExchangeRejectsUnverifiedProviderEmail(t *testing.T) {
	env := newTestEnv(t)
	id := verifiedGoogle("victim@example.com")
	id.EmailVerified = false
	env.provider.identity = id

	_, err := env.svc.Exchange(context.Background(), ExchangeCommand{Proof: "token"})

	_ = requireAppErr(t, err, apperr.KindUnauthorized, CodeInvalidProof)
	require.Empty(t, env.users.byID, "an unverified identity must not create an account")
	require.Empty(t, env.tokens.byHash, "an unverified identity must not receive a session")
	require.Empty(t, env.events.events)
}

func TestExchangeCreatesAccountAndRotatesRefresh(t *testing.T) {
	env := newTestEnv(t)
	env.provider.identity = verifiedGoogle("student@example.com")
	ctx := context.Background()

	session, err := env.svc.Exchange(ctx, ExchangeCommand{Proof: "token", UserAgent: "test-agent"})
	require.NoError(t, err)
	require.Equal(t, "student@example.com", session.User.Email)
	require.Contains(t, session.User.Roles, domain.RoleStudent)
	require.NotEmpty(t, session.RefreshToken)
	require.Equal(t, 1, len(env.users.byID))
	require.NotEmpty(t, env.users.identities[identityKey{domain.ProviderGoogle, "google-sub-1"}])
	require.True(t, env.events.has(EventUserRegistered))

	stored, err := env.tokens.GetByHash(ctx, nil, HashRefreshToken(session.RefreshToken))
	require.NoError(t, err)
	require.Equal(t, stored.TokenHash, HashRefreshToken(session.RefreshToken))
	require.NotContains(t, env.tokens.byHash, session.RefreshToken, "the plaintext refresh token must not be stored")

	// A second sign-in reuses the account instead of creating or re-registering it.
	again, err := env.svc.Exchange(ctx, ExchangeCommand{Proof: "token"})
	require.NoError(t, err)
	require.Equal(t, session.User.ID, again.User.ID)
	require.Len(t, env.users.byID, 1)
	registered := 0
	for _, e := range env.events.events {
		if e.Type == EventUserRegistered {
			registered++
		}
	}
	require.Equal(t, 1, registered)

	// Refresh rotates the token and preserves one family.
	rotated, err := env.svc.Refresh(ctx, RefreshCommand{Token: session.RefreshToken})
	require.NoError(t, err)
	require.NotEqual(t, session.RefreshToken, rotated.RefreshToken)
	old, err := env.tokens.GetByHash(ctx, nil, HashRefreshToken(session.RefreshToken))
	require.NoError(t, err)
	require.NotNil(t, old.UsedAt)

	// Replaying the old token after the grace window revokes the whole family.
	env.clock.now = env.clock.now.Add(domain.RefreshGraceWindow + time.Second)
	_, err = env.svc.Refresh(ctx, RefreshCommand{Token: session.RefreshToken})
	_ = requireAppErr(t, err, apperr.KindUnauthorized, CodeTokenReused)
	_, err = env.svc.Refresh(ctx, RefreshCommand{Token: rotated.RefreshToken})
	_ = requireAppErr(t, err, apperr.KindUnauthorized, CodeTokenReused)
}

func TestExchangeLinksExistingEmailAccount(t *testing.T) {
	env := newTestEnv(t)
	existing, err := domain.NewUser(uuid.New(), "existing@example.com", "Existing", env.clock.now)
	require.NoError(t, err)
	env.users.put(existing)
	require.NoError(t, env.roles.Grant(context.Background(), nil, existing.ID, domain.RoleStudent))
	env.provider.identity = verifiedGoogle("Existing@Example.com")
	env.provider.identity.Subject = "google-link"

	session, err := env.svc.Exchange(context.Background(), ExchangeCommand{Proof: "token"})

	require.NoError(t, err)
	require.Equal(t, existing.ID, session.User.ID)
	require.Len(t, env.users.byID, 1, "duplicate email must link, not insert")
	require.Equal(t, existing.ID, env.users.identities[identityKey{domain.ProviderGoogle, "google-link"}])
	require.False(t, env.events.has(EventUserRegistered))
}

func TestExchangeBlocksSuspendedAccount(t *testing.T) {
	env := newTestEnv(t)
	env.provider.identity = verifiedGoogle("blocked@example.com")
	ctx := context.Background()
	session, err := env.svc.Exchange(ctx, ExchangeCommand{Proof: "token"})
	require.NoError(t, err)
	require.NoError(t, env.users.SetStatus(ctx, nil, session.User.ID, domain.StatusSuspended))

	_, err = env.svc.Exchange(ctx, ExchangeCommand{Proof: "token"})
	_ = requireAppErr(t, err, apperr.KindForbidden, CodeAccountBlocked)
}

func TestRefreshBlocksSuspendedAccount(t *testing.T) {
	env := newTestEnv(t)
	env.provider.identity = verifiedGoogle("blocked-refresh@example.com")
	ctx := context.Background()
	session, err := env.svc.Exchange(ctx, ExchangeCommand{Proof: "token"})
	require.NoError(t, err)
	require.NoError(t, env.users.SetStatus(ctx, nil, session.User.ID, domain.StatusSuspended))

	_, err = env.svc.Refresh(ctx, RefreshCommand{Token: session.RefreshToken})
	_ = requireAppErr(t, err, apperr.KindForbidden, CodeAccountBlocked)
}

func TestLogoutRevokesOnlyTheOwnersFamily(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	env.provider.identity = verifiedGoogle("owner@example.com")
	owner, err := env.svc.Exchange(ctx, ExchangeCommand{Proof: "token"})
	require.NoError(t, err)

	env.provider.identity = verifiedGoogle("other@example.com")
	env.provider.identity.Subject = "google-sub-2"
	other, err := env.svc.Exchange(ctx, ExchangeCommand{Proof: "token"})
	require.NoError(t, err)

	// Presenting another user's refresh token must not log them out.
	err = env.svc.Logout(ctx, LogoutCommand{RefreshToken: owner.RefreshToken, UserID: other.User.ID})
	_ = requireAppErr(t, err, apperr.KindUnauthorized, CodeTokenReused)
	_, err = env.svc.Refresh(ctx, RefreshCommand{Token: owner.RefreshToken})
	require.NoError(t, err, "an unrelated user must not revoke the owner's session")

	// The owner can revoke their own family.
	err = env.svc.Logout(ctx, LogoutCommand{RefreshToken: other.RefreshToken, UserID: other.User.ID})
	require.NoError(t, err)

	fresh, err := env.svc.Exchange(ctx, ExchangeCommand{Proof: "token"})
	require.NoError(t, err)
	err = env.svc.Logout(ctx, LogoutCommand{RefreshToken: fresh.RefreshToken, UserID: fresh.User.ID})
	require.NoError(t, err)
	_, err = env.svc.Refresh(ctx, RefreshCommand{Token: fresh.RefreshToken})
	_ = requireAppErr(t, err, apperr.KindUnauthorized, CodeTokenReused)
}
