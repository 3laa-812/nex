package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
)

// Errors from key handling.
var (
	ErrInvalidPrivateKey = errors.New("auth: invalid ed25519 private key")
	ErrUnknownKeyID      = errors.New("auth: unknown key id")
)

// GenerateKey returns a new ed25519 key pair. Development uses it when no key
// file is configured; production loads a PEM file instead.
func GenerateKey() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("auth: generate key: %w", err)
	}
	return pub, priv, nil
}

// EncodePrivateKeyPEM writes the key as PKCS#8 PEM, the format
// NEX_AUTH_PRIVATE_KEY_FILE expects.
func EncodePrivateKeyPEM(priv ed25519.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, fmt.Errorf("auth: marshal private key: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

// ParsePrivateKeyPEM reads a PKCS#8 ed25519 private key.
func ParsePrivateKeyPEM(data []byte) (ed25519.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("%w: no PEM block", ErrInvalidPrivateKey)
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidPrivateKey, err)
	}
	edKey, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%w: not an ed25519 key", ErrInvalidPrivateKey)
	}
	return edKey, nil
}

// JWK is one key in a JSON Web Key Set (RFC 7517).
type JWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
}

// JWKS is the document served at /.well-known/jwks.json.
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// PublicKeysJWKS renders public keys as a JWKS. Rotation keeps the old key
// here until every token signed with it has expired.
func PublicKeysJWKS(keys map[string]ed25519.PublicKey) (JWKS, error) {
	if len(keys) == 0 {
		return JWKS{}, ErrUnknownKeyID
	}
	out := JWKS{Keys: make([]JWK, 0, len(keys))}
	for kid, pub := range keys {
		if len(pub) != ed25519.PublicKeySize {
			return JWKS{}, fmt.Errorf("%w: key %s has the wrong size", ErrInvalidPrivateKey, kid)
		}
		out.Keys = append(out.Keys, JWK{
			Kty: "OKP",
			Crv: "Ed25519",
			X:   base64.RawURLEncoding.EncodeToString(pub),
			Kid: kid,
			Use: "sig",
			Alg: "EdDSA",
		})
	}
	return out, nil
}

// MarshalJWKS renders the key set as JSON.
func MarshalJWKS(keys map[string]ed25519.PublicKey) ([]byte, error) {
	set, err := PublicKeysJWKS(keys)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(set)
	if err != nil {
		return nil, fmt.Errorf("auth: marshal jwks: %w", err)
	}
	return raw, nil
}
