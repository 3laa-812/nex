// Package provider holds the identity module's sign-in provider adapters.
package provider

import (
	"context"
	"crypto"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
)

// Google verifies Google ID tokens against Google's published JWKS.
type Google struct {
	// ClientID is the OAuth client id the token must be issued for.
	ClientID string
	// HTTPClient fetches the JWKS. Defaults to a client with a 5s timeout.
	HTTPClient *http.Client
	// JWKSURL overrides Google's certs endpoint (tests).
	JWKSURL string

	mu      sync.Mutex
	keys    map[string]*rsa.PublicKey
	expires time.Time
}

const defaultGoogleJWKSURL = "https://www.googleapis.com/oauth2/v3/certs"

func (g *Google) client() *http.Client {
	if g.HTTPClient != nil {
		return g.HTTPClient
	}
	return &http.Client{Timeout: 5 * time.Second}
}

func (g *Google) jwksURL() string {
	if g.JWKSURL != "" {
		return g.JWKSURL
	}
	return defaultGoogleJWKSURL
}

// Verify checks a Google ID token and returns the verified identity.
func (g *Google) Verify(ctx context.Context, proof string) (app.VerifiedIdentity, error) {
	if g.ClientID == "" {
		return app.VerifiedIdentity{}, errors.New("identity: google client id is not configured")
	}
	parts := strings.Split(proof, ".")
	if len(parts) != 3 {
		return app.VerifiedIdentity{}, errors.New("identity: malformed id token")
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return app.VerifiedIdentity{}, fmt.Errorf("identity: decode header: %w", err)
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return app.VerifiedIdentity{}, fmt.Errorf("identity: decode payload: %w", err)
	}
	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return app.VerifiedIdentity{}, fmt.Errorf("identity: decode signature: %w", err)
	}

	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return app.VerifiedIdentity{}, fmt.Errorf("identity: parse header: %w", err)
	}
	if header.Alg != "RS256" {
		return app.VerifiedIdentity{}, errors.New("identity: unsupported algorithm")
	}
	if header.Kid == "" {
		return app.VerifiedIdentity{}, errors.New("identity: missing key id")
	}

	var claims struct {
		Iss           string      `json:"iss"`
		Sub           string      `json:"sub"`
		Aud           interface{} `json:"aud"`
		Exp           int64       `json:"exp"`
		Iat           int64       `json:"iat"`
		Email         string      `json:"email"`
		EmailVerified bool        `json:"email_verified"`
		Name          string      `json:"name"`
	}
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return app.VerifiedIdentity{}, fmt.Errorf("identity: parse claims: %w", err)
	}
	if claims.Sub == "" {
		return app.VerifiedIdentity{}, errors.New("identity: missing subject")
	}
	switch claims.Iss {
	case "accounts.google.com", "https://accounts.google.com":
	default:
		return app.VerifiedIdentity{}, errors.New("identity: invalid issuer")
	}
	if !audienceMatches(claims.Aud, g.ClientID) {
		return app.VerifiedIdentity{}, errors.New("identity: invalid audience")
	}
	now := time.Now().Unix()
	if claims.Exp == 0 || now > claims.Exp {
		return app.VerifiedIdentity{}, errors.New("identity: token expired")
	}
	if claims.Iat != 0 && now < claims.Iat-300 {
		return app.VerifiedIdentity{}, errors.New("identity: token not yet valid")
	}

	key, err := g.key(ctx, header.Kid)
	if err != nil {
		return app.VerifiedIdentity{}, err
	}
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, sha256Digest([]byte(parts[0]+"."+parts[1])), sigBytes); err != nil {
		return app.VerifiedIdentity{}, errors.New("identity: invalid signature")
	}

	return app.VerifiedIdentity{
		Provider:      domain.ProviderGoogle,
		Subject:       claims.Sub,
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
		Name:          claims.Name,
	}, nil
}

func sha256Digest(msg []byte) []byte {
	h := crypto.SHA256.New()
	h.Write(msg)
	return h.Sum(nil)
}

func audienceMatches(aud interface{}, clientID string) bool {
	switch v := aud.(type) {
	case string:
		return v == clientID
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok && s == clientID {
				return true
			}
		}
	}
	return false
}

func (g *Google) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if time.Now().Before(g.expires) {
		if k, ok := g.keys[kid]; ok {
			return k, nil
		}
	}
	keys, maxAge, err := fetchJWKS(ctx, g.client(), g.jwksURL())
	if err != nil {
		return nil, err
	}
	g.keys = keys
	g.expires = time.Now().Add(maxAge)
	if k, ok := g.keys[kid]; ok {
		return k, nil
	}
	return nil, errors.New("identity: signing key not found")
}

type jwk struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
}

func fetchJWKS(ctx context.Context, client *http.Client, url string) (map[string]*rsa.PublicKey, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("identity: jwks status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}
	var doc struct {
		Keys []jwk `json:"keys"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, 0, err
	}
	out := make(map[string]*rsa.PublicKey, len(doc.Keys))
	for _, k := range doc.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			continue
		}
		e := 0
		for _, b := range eBytes {
			e = e<<8 + int(b)
		}
		out[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: e}
	}
	maxAge := time.Hour
	if cc := resp.Header.Get("Cache-Control"); cc != "" {
		for _, part := range strings.Split(cc, ",") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "max-age=") {
				if n, err := time.ParseDuration(part[len("max-age="):] + "s"); err == nil {
					maxAge = n
				}
			}
		}
	}
	if len(out) == 0 {
		return nil, 0, errors.New("identity: no rsa keys in jwks")
	}
	return out, maxAge, nil
}
