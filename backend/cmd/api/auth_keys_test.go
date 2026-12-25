package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
)

func TestAuthKeysEnvPEMTakesPrecedence(t *testing.T) {
	pub, priv, err := auth.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	pemBytes, err := auth.EncodePrivateKeyPEM(priv)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	filePath := filepath.Join(dir, "key.pem")
	// Write a different key to the file to prove PEM wins.
	otherPub, otherPriv, err := auth.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	otherPEM, err := auth.EncodePrivateKeyPEM(otherPriv)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filePath, otherPEM, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Env:                "local",
		AuthPrivateKeyPEM:  string(pemBytes),
		AuthPrivateKeyFile: filePath,
		AuthKID:            "k1",
		AuthActiveKID:      "k1",
		AuthIssuer:         "nex",
	}
	gotPriv, gotKeys, err := authKeys(cfg, obs.NewLogger("error", "test"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotPriv) != string(priv) {
		t.Fatal("env PEM was not used")
	}
	if _, ok := gotKeys["k1"]; !ok {
		t.Fatal("missing active key")
	}
	if string(gotKeys["k1"]) != string(pub) {
		t.Fatal("derived public key does not match env key")
	}
	_ = otherPub
}

func TestAuthKeysFileFallback(t *testing.T) {
	_, priv, err := auth.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	pemBytes, err := auth.EncodePrivateKeyPEM(priv)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	filePath := filepath.Join(dir, "key.pem")
	if err := os.WriteFile(filePath, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Env:                "local",
		AuthPrivateKeyFile: filePath,
		AuthKID:            "k1",
		AuthActiveKID:      "k1",
		AuthIssuer:         "nex",
	}
	gotPriv, gotKeys, err := authKeys(cfg, obs.NewLogger("error", "test"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotPriv) != string(priv) {
		t.Fatal("file key was not used")
	}
	if _, ok := gotKeys["k1"]; !ok {
		t.Fatal("missing active key")
	}
}

func TestAuthKeysEphemeralWhenNone(t *testing.T) {
	cfg := config.Config{
		Env:           "local",
		AuthKID:       "k1",
		AuthActiveKID: "k1",
		AuthIssuer:    "nex",
	}
	priv, keys, err := authKeys(cfg, obs.NewLogger("error", "test"))
	if err != nil {
		t.Fatal(err)
	}
	if len(priv) != 64 {
		t.Fatalf("private key len = %d", len(priv))
	}
	if _, ok := keys["k1"]; !ok {
		t.Fatal("missing ephemeral key")
	}
}

func TestAuthKeysInvalidPEM(t *testing.T) {
	cfg := config.Config{
		Env:               "local",
		AuthPrivateKeyPEM: "not a key",
		AuthKID:           "k1",
		AuthActiveKID:     "k1",
		AuthIssuer:        "nex",
	}
	if _, _, err := authKeys(cfg, obs.NewLogger("error", "test")); err == nil {
		t.Fatal("invalid PEM accepted")
	}
}
