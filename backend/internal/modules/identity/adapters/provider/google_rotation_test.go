package provider

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

type rotatingJWKS struct {
	mu    sync.Mutex
	key   *rsa.PrivateKey
	kid   string
	age   string
	calls atomic.Int32
}

func (r *rotatingJWKS) set(key *rsa.PrivateKey, kid string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.key = key
	r.kid = kid
}

func (r *rotatingJWKS) handler(w http.ResponseWriter, _ *http.Request) {
	r.calls.Add(1)
	r.mu.Lock()
	key, kid := r.key, r.kid
	r.mu.Unlock()
	if r.age != "" {
		w.Header().Set("Cache-Control", r.age)
	}
	e := big.NewInt(int64(key.PublicKey.E)).Bytes()
	_ = json.NewEncoder(w).Encode(map[string]any{
		"keys": []map[string]string{{
			"kid": kid,
			"kty": "RSA",
			"alg": "RS256",
			"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(e),
		}},
	})
}

func TestGoogleVerifyRefreshesUnknownKidForRotation(t *testing.T) {
	key1 := newKey(t)
	key2 := newKey(t)
	state := &rotatingJWKS{key: key1, kid: "kid-1"}
	srv := httptest.NewServer(http.HandlerFunc(state.handler))
	defer srv.Close()

	g := &Google{ClientID: testGoogleClientID, JWKSURL: srv.URL}
	token1 := signToken(t, key1, map[string]any{"alg": "RS256", "kid": "kid-1"}, validClaims())
	if _, err := g.Verify(context.Background(), token1); err != nil {
		t.Fatalf("verify key1: %v", err)
	}
	if got := state.calls.Load(); got != 1 {
		t.Fatalf("jwks fetches = %d, want 1", got)
	}

	// Google rotates to a new key with a new kid while the old cache is valid.
	state.set(key2, "kid-2")
	token2 := signToken(t, key2, map[string]any{"alg": "RS256", "kid": "kid-2"}, validClaims())
	if _, err := g.Verify(context.Background(), token2); err != nil {
		t.Fatalf("verify rotated key: %v", err)
	}
	if got := state.calls.Load(); got != 2 {
		t.Fatalf("jwks fetches after rotation = %d, want 2", got)
	}

	// The rotated key is now cached too.
	if _, err := g.Verify(context.Background(), token2); err != nil {
		t.Fatalf("verify rotated key again: %v", err)
	}
	if got := state.calls.Load(); got != 2 {
		t.Fatalf("jwks fetches after cached rotation = %d, want 2", got)
	}
}

func TestGoogleVerifyRefetchesAfterCacheExpiry(t *testing.T) {
	key := newKey(t)
	state := &rotatingJWKS{key: key, kid: "kid-1", age: "max-age=0"}
	srv := httptest.NewServer(http.HandlerFunc(state.handler))
	defer srv.Close()

	g := &Google{ClientID: testGoogleClientID, JWKSURL: srv.URL}
	token := signToken(t, key, map[string]any{"alg": "RS256", "kid": "kid-1"}, validClaims())
	for i := 0; i < 2; i++ {
		if _, err := g.Verify(context.Background(), token); err != nil {
			t.Fatalf("verify %d: %v", i, err)
		}
	}
	if got := state.calls.Load(); got != 2 {
		t.Fatalf("jwks fetches = %d, want 2 after max-age expiry", got)
	}
}

func TestGoogleVerifyRejectsUnknownSigningKey(t *testing.T) {
	key1 := newKey(t)
	key2 := newKey(t)
	state := &rotatingJWKS{key: key1, kid: "kid-1"}
	srv := httptest.NewServer(http.HandlerFunc(state.handler))
	defer srv.Close()

	g := &Google{ClientID: testGoogleClientID, JWKSURL: srv.URL}
	token := signToken(t, key2, map[string]any{"alg": "RS256", "kid": "kid-2"}, validClaims())
	if _, err := g.Verify(context.Background(), token); err == nil {
		t.Fatal("expected an unknown signing key to fail")
	}
}

func TestGoogleVerifyReportsUnverifiedEmailToApp(t *testing.T) {
	key := newKey(t)
	g, _ := newProvider(t, key, "kid-1")
	claims := validClaims()
	claims["email_verified"] = false
	token := signToken(t, key, map[string]any{"alg": "RS256", "kid": "kid-1"}, claims)

	id, err := g.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if id.EmailVerified {
		t.Fatal("email_verified=false was reported as verified")
	}
}
