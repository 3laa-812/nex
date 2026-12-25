package app

import (
	"bytes"
	"context"
	"log/slog"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

func tokenFromLink(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	require.NoError(t, err)
	token := u.Query().Get("token")
	require.NotEmpty(t, token)
	return token
}

func registerTestEmail(t *testing.T, env *testEnv, email, locale string) string {
	t.Helper()
	cmd := RegisterEmailCommand{
		Email:       email,
		Password:    "Str0ngPass!",
		DisplayName: "Student",
	}
	if locale != "" {
		cmd.Locale = domain.Locale(locale)
	}
	require.NoError(t, env.svc.RegisterEmail(context.Background(), cmd))
	require.NotEmpty(t, env.mailer.verifications)
	return tokenFromLink(t, env.mailer.verifications[len(env.mailer.verifications)-1].link)
}

func TestRegisterEmailStoresHashedTokenAndSendsLocalizedMail(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	token := registerTestEmail(t, env, "Student@Example.com", "")

	require.Len(t, env.users.byID, 1)
	var user domain.User
	for _, u := range env.users.byID {
		user = u
	}
	require.Equal(t, "student@example.com", user.Email)
	require.Equal(t, domain.LocaleArabic, user.Locale)
	require.True(t, env.events.has(EventUserRegistered))

	sent := env.mailer.verifications[0]
	require.Equal(t, "student@example.com", sent.to)
	require.Equal(t, "ar", sent.locale)
	require.True(t, strings.HasPrefix(sent.link, "https://app.nex.test/verify-email?token="))

	cred, err := env.creds.GetCredential(ctx, nil, user.ID)
	require.NoError(t, err)
	require.Nil(t, cred.EmailVerifiedAt)
	require.NotEqual(t, "Str0ngPass!", cred.PasswordHash)
	require.NotContains(t, cred.PasswordHash, "Str0ngPass!")

	hash := HashEmailToken(token)
	require.Contains(t, env.creds.tokens, string(hash))
	require.NotContains(t, env.creds.tokens, token, "the raw token must not be stored")
	stored := env.creds.tokens[string(hash)]
	require.Equal(t, user.ID, stored.UserID)
	require.Equal(t, domain.EmailTokenVerify, stored.Purpose)
	require.Equal(t, hash, stored.TokenHash)
}

func TestRegisterEmailUsesEnglishLocaleWhenRequested(t *testing.T) {
	env := newTestEnv(t)
	registerTestEmail(t, env, "english@example.com", "en")
	require.Equal(t, "en", env.mailer.verifications[0].locale)
}

func TestEmailLoginRequiresVerificationAndTokenIsSingleUse(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	token := registerTestEmail(t, env, "verify@example.com", "")

	_, err := env.svc.LoginEmail(ctx, EmailLoginCommand{Email: "verify@example.com", Password: "Str0ngPass!"})
	_ = requireAppErr(t, err, apperr.KindForbidden, "email_not_verified")

	session, err := env.svc.VerifyEmail(ctx, token, "agent")
	require.NoError(t, err)
	require.NotEmpty(t, session.AccessToken)
	require.NotEmpty(t, session.RefreshToken)
	require.Equal(t, "verify@example.com", session.User.Email)

	_, err = env.svc.VerifyEmail(ctx, token, "agent")
	_ = requireAppErr(t, err, apperr.KindValidation, "token_invalid")

	_, err = env.svc.LoginEmail(ctx, EmailLoginCommand{Email: "verify@example.com", Password: "wrong-password"})
	_ = requireAppErr(t, err, apperr.KindUnauthorized, "invalid_credentials")

	login, err := env.svc.LoginEmail(ctx, EmailLoginCommand{Email: "verify@example.com", Password: "Str0ngPass!"})
	require.NoError(t, err)
	require.Equal(t, session.User.ID, login.User.ID)
}

func TestVerifyEmailRejectsExpiredToken(t *testing.T) {
	env := newTestEnv(t)
	token := registerTestEmail(t, env, "expired@example.com", "")
	env.clock.now = env.clock.now.Add(domain.VerifyTokenTTL + time.Second)

	_, err := env.svc.VerifyEmail(context.Background(), token, "")
	_ = requireAppErr(t, err, apperr.KindValidation, "token_invalid")
	for _, c := range env.creds.creds {
		require.Nil(t, c.EmailVerifiedAt)
	}
}

func TestResendVerificationReplacesOldToken(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	oldToken := registerTestEmail(t, env, "resend@example.com", "en")
	env.clock.now = env.clock.now.Add(time.Minute)

	require.NoError(t, env.svc.ResendVerification(ctx, "resend@example.com"))
	require.Len(t, env.mailer.verifications, 2)
	require.Equal(t, "en", env.mailer.verifications[1].locale)
	newToken := tokenFromLink(t, env.mailer.verifications[1].link)
	require.NotEqual(t, oldToken, newToken)

	_, err := env.svc.VerifyEmail(ctx, oldToken, "")
	_ = requireAppErr(t, err, apperr.KindValidation, "token_invalid")
	_, err = env.svc.VerifyEmail(ctx, newToken, "")
	require.NoError(t, err)

	// Unknown and already-verified addresses get the same success with no mail.
	require.NoError(t, env.svc.ResendVerification(ctx, "missing@example.com"))
	require.NoError(t, env.svc.ResendVerification(ctx, "resend@example.com"))
	require.Len(t, env.mailer.verifications, 2)
}

func TestForgotPasswordResetRevokesSessionsAndIsSingleUse(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	verifyToken := registerTestEmail(t, env, "reset@example.com", "en")
	session, err := env.svc.VerifyEmail(ctx, verifyToken, "")
	require.NoError(t, err)

	env.clock.now = env.clock.now.Add(time.Minute)
	require.NoError(t, env.svc.ForgotPassword(ctx, "reset@example.com"))
	require.Len(t, env.mailer.resets, 1)
	sent := env.mailer.resets[0]
	require.Equal(t, "reset@example.com", sent.to)
	require.Equal(t, "en", sent.locale)
	require.True(t, strings.HasPrefix(sent.link, "https://app.nex.test/reset-password?token="))
	resetToken := tokenFromLink(t, sent.link)
	require.Contains(t, env.creds.tokens, string(HashEmailToken(resetToken)))
	require.NotContains(t, env.creds.tokens, resetToken)

	require.NoError(t, env.svc.ResetPassword(ctx, resetToken, "NewPassw0rd!"))
	err = env.svc.ResetPassword(ctx, resetToken, "AnotherPass1!")
	_ = requireAppErr(t, err, apperr.KindValidation, "token_invalid")

	_, err = env.svc.LoginEmail(ctx, EmailLoginCommand{Email: "reset@example.com", Password: "Str0ngPass!"})
	_ = requireAppErr(t, err, apperr.KindUnauthorized, "invalid_credentials")
	_, err = env.svc.LoginEmail(ctx, EmailLoginCommand{Email: "reset@example.com", Password: "NewPassw0rd!"})
	require.NoError(t, err)
	_, err = env.svc.Refresh(ctx, RefreshCommand{Token: session.RefreshToken})
	_ = requireAppErr(t, err, apperr.KindUnauthorized, CodeTokenReused)

	// Unknown accounts and passwordless accounts get no enumeration signal.
	require.NoError(t, env.svc.ForgotPassword(ctx, "missing@example.com"))
	require.Len(t, env.mailer.resets, 1)
}

func TestResetPasswordExpiresAndVerifiesUnverifiedAccount(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	registerTestEmail(t, env, "unverified-reset@example.com", "")

	require.NoError(t, env.svc.ForgotPassword(ctx, "unverified-reset@example.com"))
	require.Len(t, env.mailer.resets, 1)
	token := tokenFromLink(t, env.mailer.resets[0].link)
	require.Equal(t, "ar", env.mailer.resets[0].locale)

	// An expired reset link changes nothing.
	env.clock.now = env.clock.now.Add(domain.ResetTokenTTL + time.Second)
	err := env.svc.ResetPassword(ctx, token, "NewPassw0rd!")
	_ = requireAppErr(t, err, apperr.KindValidation, "token_invalid")

	require.NoError(t, env.svc.ForgotPassword(ctx, "unverified-reset@example.com"))
	require.Len(t, env.mailer.resets, 2)
	token = tokenFromLink(t, env.mailer.resets[1].link)
	require.NoError(t, env.svc.ResetPassword(ctx, token, "NewPassw0rd!"))

	_, err = env.svc.LoginEmail(ctx, EmailLoginCommand{Email: "unverified-reset@example.com", Password: "NewPassw0rd!"})
	require.NoError(t, err, "reset confirms email ownership and verifies the account")
}

func TestMailerNotConfiguredDoesNotLogTokensOrRecipients(t *testing.T) {
	var buf bytes.Buffer
	env := newTestEnvWith(t, func(d *Deps) {
		d.Mailer = nil
		d.Log = slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	})
	ctx := context.Background()
	require.NoError(t, env.svc.RegisterEmail(ctx, RegisterEmailCommand{
		Email: "private@example.com", Password: "Str0ngPass!", DisplayName: "Student",
	}))
	require.NoError(t, env.svc.ResendVerification(ctx, "private@example.com"))
	for _, u := range env.users.byID {
		require.NoError(t, env.creds.MarkEmailVerified(ctx, nil, u.ID, env.clock.now))
	}
	require.NoError(t, env.svc.ForgotPassword(ctx, "private@example.com"))

	logs := buf.String()
	require.Contains(t, logs, "mailer is not configured")
	require.NotContains(t, logs, "private@example.com")
	require.NotContains(t, logs, "token=")
	require.NotContains(t, logs, "/verify-email")
	require.NotContains(t, logs, "/reset-password")
}
