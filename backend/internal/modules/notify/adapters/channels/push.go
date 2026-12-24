package channels

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
)

// WebPush sends RFC 8030 Web Push messages with VAPID (RFC 8292) and
// aes128gcm content encoding (RFC 8291), using only the standard library.
type WebPush struct {
	publicKey  string
	privateKey string
	subject    string
	client     *http.Client
	now        func() time.Time
}

// NewWebPush builds a sender. publicKey is the base64url uncompressed VAPID
// public key, privateKey the base64url raw 32-byte private scalar.
func NewWebPush(publicKey, privateKey, subject string, client *http.Client) *WebPush {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	if subject == "" {
		subject = "mailto:admin@nex.local"
	}
	return &WebPush{
		publicKey: strings.TrimSpace(publicKey), privateKey: strings.TrimSpace(privateKey),
		subject: subject, client: client, now: func() time.Time { return time.Now().UTC() },
	}
}

// Configured reports whether both VAPID keys are present.
func (w *WebPush) Configured() bool {
	return w != nil && w.publicKey != "" && w.privateKey != ""
}

// Send implements notifyapp.PushSender. gone is true for HTTP 404/410.
func (w *WebPush) Send(ctx context.Context, d domain.Device, payload []byte) (bool, error) {
	if !w.Configured() {
		return false, errors.New("web push is not configured")
	}
	body, err := encryptPush(d.P256dh, d.Auth, payload)
	if err != nil {
		return false, err
	}
	jwt, err := w.vapidToken(d.Endpoint)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.Endpoint, bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("TTL", "600")
	req.Header.Set("Urgency", "normal")
	req.Header.Set("Authorization", "vapid t="+jwt+", k="+w.publicKey)
	resp, err := w.client.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return false, nil
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return true, nil
	default:
		return false, fmt.Errorf("web push: status %d", resp.StatusCode)
	}
}

func decodeBase64URL(s string) ([]byte, error) {
	s = strings.TrimRight(strings.TrimSpace(s), "=")
	return base64.RawURLEncoding.DecodeString(s)
}

func encryptPush(p256dhB64, authB64 string, payload []byte) ([]byte, error) {
	if len(payload) > 3800 {
		return nil, errors.New("web push: payload too large")
	}
	uaBytes, err := decodeBase64URL(p256dhB64)
	if err != nil {
		return nil, fmt.Errorf("web push: bad p256dh: %w", err)
	}
	uaPub, err := ecdh.P256().NewPublicKey(uaBytes)
	if err != nil {
		return nil, fmt.Errorf("web push: bad p256dh key: %w", err)
	}
	auth, err := decodeBase64URL(authB64)
	if err != nil || len(auth) == 0 {
		return nil, errors.New("web push: bad auth secret")
	}
	eph, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	shared, err := eph.ECDH(uaPub)
	if err != nil {
		return nil, err
	}
	asPub := eph.PublicKey().Bytes()
	info := append([]byte("WebPush: info\x00"), uaBytes...)
	info = append(info, asPub...)
	ikm, err := hkdf.Key(sha256.New, shared, auth, string(info), 32)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plaintext := make([]byte, 0, len(payload)+1)
	plaintext = append(plaintext, payload...)
	plaintext = append(plaintext, 0x02)
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)
	const rs = 4096
	out := make([]byte, 0, 16+4+1+len(asPub)+len(ciphertext))
	out = append(out, salt...)
	var rsBuf [4]byte
	binary.BigEndian.PutUint32(rsBuf[:], rs)
	out = append(out, rsBuf[:]...)
	out = append(out, byte(len(asPub))) //nolint:gosec
	out = append(out, asPub...)
	out = append(out, ciphertext...)
	return out, nil
}

func (w *WebPush) vapidToken(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", errors.New("web push: bad endpoint")
	}
	priv, err := decodeBase64URL(w.privateKey)
	if err != nil || len(priv) != 32 {
		return "", errors.New("web push: bad VAPID private key")
	}
	curve := elliptic.P256()
	x, y := curve.ScalarBaseMult(priv) //nolint:staticcheck
	key := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y}, //nolint:staticcheck
		D:         new(big.Int).SetBytes(priv),               //nolint:staticcheck
	}
	header, _ := json.Marshal(map[string]string{"alg": "ES256", "typ": "JWT"})
	claims, _ := json.Marshal(map[string]any{
		"aud": u.Scheme + "://" + u.Host,
		"exp": w.now().Add(12 * time.Hour).Unix(),
		"sub": w.subject,
	})
	enc := base64.RawURLEncoding
	signing := enc.EncodeToString(header) + "." + enc.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return signing + "." + enc.EncodeToString(sig), nil
}
