package auth

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

// ParsePublicKeysJSON reads a public-key file. It accepts either a JSON object
// mapping each key id to a base64 (raw URL or standard) ed25519 public key, or
// an object with a "keys" array of {kid, x} entries.
func ParsePublicKeysJSON(data []byte) (map[string]ed25519.PublicKey, error) {
	out := make(map[string]ed25519.PublicKey)

	var asMap map[string]string
	if err := json.Unmarshal(data, &asMap); err == nil && len(asMap) > 0 {
		for kid, raw := range asMap {
			key, err := decodePublicKey(raw)
			if err != nil {
				return nil, fmt.Errorf("auth: key %s: %w", kid, err)
			}
			out[kid] = key
		}
		return out, nil
	}

	var wrapped struct {
		Keys []struct {
			KID string `json:"kid"`
			X   string `json:"x"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(data, &wrapped); err == nil && len(wrapped.Keys) > 0 {
		for _, entry := range wrapped.Keys {
			key, err := decodePublicKey(entry.X)
			if err != nil {
				return nil, fmt.Errorf("auth: key %s: %w", entry.KID, err)
			}
			out[entry.KID] = key
		}
		return out, nil
	}

	return nil, fmt.Errorf("%w: unsupported public key file format", ErrInvalidPrivateKey)
}

func decodePublicKey(raw string) (ed25519.PublicKey, error) {
	if raw == "" {
		return nil, fmt.Errorf("%w: empty public key", ErrInvalidPrivateKey)
	}
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		b, err = base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidPrivateKey, err)
		}
	}
	if len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: wrong public key size", ErrInvalidPrivateKey)
	}
	return ed25519.PublicKey(b), nil
}

// ValidateKeyRing checks that the active key exists, matches the private key,
// and that every public key is unique and well-formed.
func ValidateKeyRing(activeKID string, priv ed25519.PrivateKey, pubKeys map[string]ed25519.PublicKey) error {
	if activeKID == "" {
		return errors.New("auth: active key id is required")
	}
	if len(priv) != ed25519.PrivateKeySize {
		return ErrInvalidPrivateKey
	}
	if len(pubKeys) == 0 {
		return ErrUnknownKeyID
	}
	seen := make(map[string]bool, len(pubKeys))
	for kid, key := range pubKeys {
		if kid == "" {
			return fmt.Errorf("%w: empty key id", ErrInvalidPrivateKey)
		}
		if seen[kid] {
			return fmt.Errorf("%w: duplicate key id %s", ErrInvalidPrivateKey, kid)
		}
		seen[kid] = true
		if len(key) != ed25519.PublicKeySize {
			return fmt.Errorf("%w: key %s has the wrong size", ErrInvalidPrivateKey, kid)
		}
	}
	activePub, ok := pubKeys[activeKID]
	if !ok {
		return fmt.Errorf("%w: active key id %s is not published", ErrUnknownKeyID, activeKID)
	}
	if !bytes.Equal(activePub, priv.Public().(ed25519.PublicKey)) {
		return fmt.Errorf("%w: active public key does not match the private key", ErrInvalidPrivateKey)
	}
	return nil
}
