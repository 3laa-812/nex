package provider

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
)

const testGoogleClientID = "test-client-id"

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return key
}

func newJWKS(t *testing.T, key *rsa.PrivateKey, kid string) *httptest.Server {
	t.Helper()
	e := big.NewInt(int64(key.PublicKey.E)).Bytes()
	body, err := json.Marshal(map[string]any{
		"keys": []map[string]string{{
			"kid": kid,
			"kty": "RSA",
			"alg": "RS256",
			"use": "sig",
			"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(e),
		}},
	})
	if err != nil {
		t.Fatalf("marshal jwks: %v", err)
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "max-age=3600")
		_, _ = w.Write(body)
	}))
}

func signToken(t *testing.T, key *rsa.PrivateKey, header, claims map[string]any) string {
	t.Helper()
	headerJSON, err := json.Marshal(header)
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal claims: %v", err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(claimsJSON)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func validClaims() map[string]any {
	now := time.Now()
	return map[string]any{
		"iss":            "https://accounts.google.com",
		"sub":            "1234567890",
		"aud":            testGoogleClientID,
		"exp":            now.Add(time.Hour).Unix(),
		"iat":            now.Unix(),
		"email":          "student@example.com",
		"email_verified": true,
		"name":           "Test Student",
	}
}

func newProvider(t *testing.T, key *rsa.PrivateKey, kid string) (*Google, *httptest.Server) {
	t.Helper()
	srv := newJWKS(t, key, kid)
	t.Cleanup(srv.Close)
	return &Google{ClientID: testGoogleClientID, JWKSURL: srv.URL}, srv
}

func TestGoogleVerifyValidToken(t *testing.T) {
	key := newKey(t)
	g, _ := newProvider(t, key, "kid-1")
	token := signToken(t, key,
		map[string]any{"alg": "RS256", "kid": "kid-1", "typ": "JWT"},
		validClaims(),
	)

	id, err := g.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if id.Provider != domain.ProviderGoogle {
		t.Fatalf("provider = %q, want google", id.Provider)
	}
	if id.Subject != "1234567890" {
		t.Fatalf("subject = %q", id.Subject)
	}
	if id.Email != "student@example.com" || !id.EmailVerified {
		t.Fatalf("email = %q verified = %v", id.Email, id.EmailVerified)
	}
	if id.Name != "Test Student" {
		t.Fatalf("name = %q", id.Name)
	}
}

func TestGoogleVerifyRejectsExpiredToken(t *testing.T) {
	key := newKey(t)
	g, _ := newProvider(t, key, "kid-1")
	claims := validClaims()
	claims["exp"] = time.Now().Add(-time.Minute).Unix()
	token := signToken(t, key,
		map[string]any{"alg": "RS256", "kid": "kid-1"}, claims)

	if _, err := g.Verify(context.Background(), token); err == nil {
		t.Fatal("expected expired token to fail")
	}
}

func TestGoogleVerifyRejectsWrongAudience(t *testing.T) {
	key := newKey(t)
	g, _ := newProvider(t, key, "kid-1")
	claims := validClaims()
	claims["aud"] = "other-client"
	token := signToken(t, key,
		map[string]any{"alg": "RS256", "kid": "kid-1"}, claims)

	if _, err := g.Verify(context.Background(), token); err == nil {
		t.Fatal("expected wrong audience to fail")
	}
}

func TestGoogleVerifyRejectsWrongIssuer(t *testing.T) {
	key := newKey(t)
	g, _ := newProvider(t, key, "kid-1")
	claims := validClaims()
	claims["iss"] = "https://evil.example.com"
	token := signToken(t, key,
		map[string]any{"alg": "RS256", "kid": "kid-1"}, claims)

	if _, err := g.Verify(context.Background(), token); err == nil {
		t.Fatal("expected wrong issuer to fail")
	}
}

func TestGoogleVerifyRejectsBadSignature(t *testing.T) {
	key := newKey(t)
	other := newKey(t)
	g, _ := newProvider(t, key, "kid-1")
	token := signToken(t, other,
		map[string]any{"alg": "RS256", "kid": "kid-1"}, validClaims())

	if _, err := g.Verify(context.Background(), token); err == nil {
		t.Fatal("expected bad signature to fail")
	}
}

func TestGoogleVerifyRejectsUnsupportedAlgorithm(t *testing.T) {
	key := newKey(t)
	g, _ := newProvider(t, key, "kid-1")
	token := signToken(t, key,
		map[string]any{"alg": "HS256", "kid": "kid-1"}, validClaims())

	if _, err := g.Verify(context.Background(), token); err == nil {
		t.Fatal("expected unsupported algorithm to fail")
	}
}

func TestGoogleVerifyRejectsMalformedToken(t *testing.T) {
	key := newKey(t)
	g, _ := newProvider(t, key, "kid-1")

	if _, err := g.Verify(context.Background(), "not-a-token"); err == nil {
		t.Fatal("expected malformed token to fail")
	}
}

func TestGoogleVerifyRequiresClientID(t *testing.T) {
	g := &Google{}
	token := signToken(t, newKey(t),
		map[string]any{"alg": "RS256", "kid": "kid-1"}, validClaims())

	if _, err := g.Verify(context.Background(), token); err == nil {
		t.Fatal("expected missing client id to fail")
	}
}

func TestGoogleVerifyCachesJWKS(t *testing.T) {
	key := newKey(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		e := big.NewInt(int64(key.PublicKey.E)).Bytes()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{{
				"kid": "kid-1",
				"kty": "RSA",
				"alg": "RS256",
				"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
				"e":   base64.RawURLEncoding.EncodeToString(e),
			}},
		})
	}))
	defer srv.Close()

	g := &Google{ClientID: testGoogleClientID, JWKSURL: srv.URL}
	token := signToken(t, key,
		map[string]any{"alg": "RS256", "kid": "kid-1"}, validClaims())

	for i := 0; i < 3; i++ {
		if _, err := g.Verify(context.Background(), token); err != nil {
			t.Fatalf("verify %d: %v", i, err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("jwks fetches = %d, want 1", calls.Load())
	}
}
