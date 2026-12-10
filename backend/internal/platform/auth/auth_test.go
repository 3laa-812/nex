package auth_test

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
)

const (
	issuer   = "nex-test"
	audience = "nex-app"
)

func newSigner(t *testing.T, kid string, c clock.Clock) (*auth.Signer, ed25519.PublicKey) {
	t.Helper()
	pub, priv, err := auth.GenerateKey()
	require.NoError(t, err)
	s, err := auth.NewSigner(auth.SignerConfig{
		PrivateKey: priv,
		KID:        kid,
		Issuer:     issuer,
		Audience:   audience,
		TTL:        15 * time.Minute,
	}, c, nil)
	require.NoError(t, err)
	return s, pub
}

func TestSignerVerifyRoundTrip(t *testing.T) {
	now := time.Now().UTC()
	c := clock.Fixed{T: now}
	signer, pub := newSigner(t, "k1", c)

	user := uuid.Must(uuid.NewV7())
	tok, err := signer.Sign(auth.Principal{UserID: user, Roles: []string{"student", "mentor"}, SessionID: "s1"})
	require.NoError(t, err)
	require.WithinDuration(t, now.Add(15*time.Minute), tok.ExpiresAt, time.Second)
	require.NotEmpty(t, tok.JTI)

	verifier, err := auth.NewVerifier(auth.VerifierConfig{
		PublicKeys: map[string]ed25519.PublicKey{"k1": pub},
		Issuer:     issuer,
		Audience:   audience,
	})
	require.NoError(t, err)

	p, err := verifier.Verify(tok.Token)
	require.NoError(t, err)
	require.Equal(t, user, p.UserID)
	require.Equal(t, []string{"student", "mentor"}, p.Roles)
	require.Equal(t, "s1", p.SessionID)
	require.True(t, p.Has("mentor"))
	require.True(t, p.HasAny("admin", "student"))
	require.False(t, p.Has("admin"))
}

func TestVerifierRejectsExpired(t *testing.T) {
	// jwt checks exp against the real clock, so sign in the past.
	past := clock.Fixed{T: time.Now().UTC().Add(-2 * time.Hour)}
	oldSigner, oldPub := newSigner(t, "k0", past)
	oldTok, err := oldSigner.Sign(auth.Principal{UserID: uuid.Must(uuid.NewV7())})
	require.NoError(t, err)

	verifier, err := auth.NewVerifier(auth.VerifierConfig{PublicKeys: map[string]ed25519.PublicKey{"k0": oldPub}, Issuer: issuer, Audience: audience})
	require.NoError(t, err)
	_, err = verifier.Verify(oldTok.Token)
	require.ErrorIs(t, err, auth.ErrTokenExpired)
}

func TestVerifierRejectsTamperingAndUnknownKeys(t *testing.T) {
	c := clock.System{}
	signer, pub := newSigner(t, "k1", c)
	tok, err := signer.Sign(auth.Principal{UserID: uuid.Must(uuid.NewV7()), Roles: []string{"admin"}})
	require.NoError(t, err)

	verifier, err := auth.NewVerifier(auth.VerifierConfig{PublicKeys: map[string]ed25519.PublicKey{"k1": pub}, Issuer: issuer, Audience: audience})
	require.NoError(t, err)

	_, err = verifier.Verify(tok.Token + "x")
	require.ErrorIs(t, err, auth.ErrTokenInvalid)

	// A different key id is unknown to this verifier.
	otherSigner, _ := newSigner(t, "k9", c)
	otherTok, err := otherSigner.Sign(auth.Principal{UserID: uuid.Must(uuid.NewV7())})
	require.NoError(t, err)
	_, err = verifier.Verify(otherTok.Token)
	require.ErrorIs(t, err, auth.ErrTokenInvalid)

	// Wrong audience.
	_, otherPub := newSigner(t, "k2", c)
	wrongAud, err := auth.NewVerifier(auth.VerifierConfig{PublicKeys: map[string]ed25519.PublicKey{"k1": pub, "k2": otherPub}, Issuer: issuer, Audience: "someone-else"})
	require.NoError(t, err)
	_, err = wrongAud.Verify(tok.Token)
	require.ErrorIs(t, err, auth.ErrTokenInvalid)
}

func TestKeyRotationKeepsOldTokensValid(t *testing.T) {
	c := clock.System{}
	oldSigner, oldPub := newSigner(t, "2026-1", c)
	oldTok, err := oldSigner.Sign(auth.Principal{UserID: uuid.Must(uuid.NewV7())})
	require.NoError(t, err)

	newSigner, newPub := newSigner(t, "2026-2", c)

	// During rotation both public keys are published.
	verifier, err := auth.NewVerifier(auth.VerifierConfig{
		PublicKeys: map[string]ed25519.PublicKey{"2026-1": oldPub, "2026-2": newPub},
		Issuer:     issuer,
		Audience:   audience,
	})
	require.NoError(t, err)
	_, err = verifier.Verify(oldTok.Token)
	require.NoError(t, err)

	newTok, err := newSigner.Sign(auth.Principal{UserID: uuid.Must(uuid.NewV7())})
	require.NoError(t, err)
	_, err = verifier.Verify(newTok.Token)
	require.NoError(t, err)

	// After the overlap, the old key is removed and old tokens fail.
	onlyNew, err := auth.NewVerifier(auth.VerifierConfig{PublicKeys: map[string]ed25519.PublicKey{"2026-2": newPub}, Issuer: issuer, Audience: audience})
	require.NoError(t, err)
	_, err = onlyNew.Verify(oldTok.Token)
	require.ErrorIs(t, err, auth.ErrTokenInvalid)
}

func TestPrivateKeyPEM(t *testing.T) {
	_, priv, err := auth.GenerateKey()
	require.NoError(t, err)
	pemBytes, err := auth.EncodePrivateKeyPEM(priv)
	require.NoError(t, err)

	parsed, err := auth.ParsePrivateKeyPEM(pemBytes)
	require.NoError(t, err)
	require.Equal(t, priv, parsed)

	_, err = auth.ParsePrivateKeyPEM([]byte("not a key"))
	require.ErrorIs(t, err, auth.ErrInvalidPrivateKey)
}

func TestJWKS(t *testing.T) {
	pub, _, err := auth.GenerateKey()
	require.NoError(t, err)
	raw, err := auth.MarshalJWKS(map[string]ed25519.PublicKey{"k1": pub})
	require.NoError(t, err)

	var doc struct {
		Keys []struct {
			Kty string `json:"kty"`
			Crv string `json:"crv"`
			X   string `json:"x"`
			Kid string `json:"kid"`
			Use string `json:"use"`
			Alg string `json:"alg"`
		} `json:"keys"`
	}
	require.NoError(t, json.Unmarshal(raw, &doc))
	require.Len(t, doc.Keys, 1)
	require.Equal(t, "OKP", doc.Keys[0].Kty)
	require.Equal(t, "Ed25519", doc.Keys[0].Crv)
	require.Equal(t, "k1", doc.Keys[0].Kid)
	require.Equal(t, "sig", doc.Keys[0].Use)
	require.Equal(t, "EdDSA", doc.Keys[0].Alg)
	require.NotEmpty(t, doc.Keys[0].X)
}

func TestMiddleware(t *testing.T) {
	c := clock.System{}
	signer, pub := newSigner(t, "k1", c)
	verifier, err := auth.NewVerifier(auth.VerifierConfig{PublicKeys: map[string]ed25519.PublicKey{"k1": pub}, Issuer: issuer, Audience: audience})
	require.NoError(t, err)

	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, found := auth.PrincipalFrom(r.Context())
		require.True(t, found)
		w.Header().Set("X-User", p.UserID.String())
		w.WriteHeader(http.StatusOK)
	})
	next := auth.Middleware(verifier)(ok)

	t.Run("missing token", func(t *testing.T) {
		rec := httptest.NewRecorder()
		next.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil))
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.Contains(t, rec.Body.String(), "unauthenticated")
	})

	t.Run("bad token", func(t *testing.T) {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer nope")
		rec := httptest.NewRecorder()
		next.ServeHTTP(rec, req)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.Contains(t, rec.Body.String(), "token_invalid")
	})

	t.Run("valid token", func(t *testing.T) {
		user := uuid.Must(uuid.NewV7())
		tok, err := signer.Sign(auth.Principal{UserID: user, Roles: []string{"student"}})
		require.NoError(t, err)
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+tok.Token)
		rec := httptest.NewRecorder()
		next.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, user.String(), rec.Header().Get("X-User"))
	})
}

func TestRequireRoles(t *testing.T) {
	admin := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	next := auth.RequireRoles("admin")(admin)

	serve := func(p *auth.Principal) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", nil)
		if p != nil {
			req = req.WithContext(auth.WithPrincipal(req.Context(), *p))
		}
		rec := httptest.NewRecorder()
		next.ServeHTTP(rec, req)
		return rec
	}

	require.Equal(t, http.StatusUnauthorized, serve(nil).Code)
	student := auth.Principal{UserID: uuid.Must(uuid.NewV7()), Roles: []string{"student"}}
	rec := serve(&student)
	require.Equal(t, http.StatusForbidden, rec.Code)
	require.Contains(t, rec.Body.String(), "role_required")

	adminP := auth.Principal{UserID: uuid.Must(uuid.NewV7()), Roles: []string{"student", "admin"}}
	require.Equal(t, http.StatusNoContent, serve(&adminP).Code)
}
