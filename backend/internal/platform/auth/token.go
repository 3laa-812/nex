package auth

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
)

// Token errors. The HTTP layer maps them to problem codes.
var (
	ErrTokenExpired = errors.New("auth: token expired")
	ErrTokenInvalid = errors.New("auth: token invalid")
)

// Claims are the access-token claims from backend design §16:
// sub, roles, sid, exp, iat, jti plus iss and aud.
type Claims struct {
	Roles     []string `json:"roles"`
	SessionID string   `json:"sid"`
	jwt.RegisteredClaims
}

// AccessToken is a signed token and its metadata.
type AccessToken struct {
	Token     string
	ExpiresAt time.Time
	JTI       string
}

// SignerConfig configures Signer.
type SignerConfig struct {
	PrivateKey ed25519.PrivateKey
	KID        string
	Issuer     string
	Audience   string
	// TTL is the access-token lifetime; 15 minutes by default.
	TTL time.Duration
}

// Signer signs access tokens with an ed25519 key.
type Signer struct {
	key      ed25519.PrivateKey
	kid      string
	issuer   string
	audience string
	ttl      time.Duration
	clock    clock.Clock
	ids      ids.Generator
}

// NewSigner validates the config and returns a Signer.
func NewSigner(cfg SignerConfig, c clock.Clock, idgen ids.Generator) (*Signer, error) {
	switch {
	case len(cfg.PrivateKey) != ed25519.PrivateKeySize:
		return nil, ErrInvalidPrivateKey
	case cfg.KID == "":
		return nil, errors.New("auth: signer key id is required")
	case cfg.Issuer == "":
		return nil, errors.New("auth: issuer is required")
	}
	if cfg.TTL <= 0 {
		cfg.TTL = 15 * time.Minute
	}
	if c == nil {
		c = clock.System{}
	}
	if idgen == nil {
		idgen = ids.V7{}
	}
	return &Signer{
		key:      cfg.PrivateKey,
		kid:      cfg.KID,
		issuer:   cfg.Issuer,
		audience: cfg.Audience,
		ttl:      cfg.TTL,
		clock:    c,
		ids:      idgen,
	}, nil
}

// KID is the key id of this signer.
func (s *Signer) KID() string { return s.kid }

// PublicKey is the verification key matching this signer.
func (s *Signer) PublicKey() ed25519.PublicKey {
	return s.key.Public().(ed25519.PublicKey)
}

// Sign returns a token for p.
func (s *Signer) Sign(p Principal) (AccessToken, error) {
	if p.UserID == uuid.Nil {
		return AccessToken{}, errors.New("auth: principal has no user id")
	}
	now := s.clock.Now()
	exp := now.Add(s.ttl)
	jti := s.ids.New().String()
	claims := Claims{
		Roles:     p.Roles,
		SessionID: p.SessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   p.UserID.String(),
			Audience:  audienceList(s.audience),
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        jti,
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	tok.Header["kid"] = s.kid
	signed, err := tok.SignedString(s.key)
	if err != nil {
		return AccessToken{}, fmt.Errorf("auth: sign token: %w", err)
	}
	return AccessToken{Token: signed, ExpiresAt: exp, JTI: jti}, nil
}

// VerifierConfig configures Verifier. PublicKeys may hold several keys so a
// rotation keeps old tokens valid until they expire.
type VerifierConfig struct {
	PublicKeys map[string]ed25519.PublicKey
	Issuer     string
	Audience   string
}

// Verifier checks access tokens.
type Verifier struct {
	keys     map[string]ed25519.PublicKey
	issuer   string
	audience string
}

// TokenVerifier is the interface the middleware depends on.
type TokenVerifier interface {
	Verify(token string) (Principal, error)
}

// NewVerifier validates the config and returns a Verifier.
func NewVerifier(cfg VerifierConfig) (*Verifier, error) {
	if len(cfg.PublicKeys) == 0 {
		return nil, ErrUnknownKeyID
	}
	for kid, key := range cfg.PublicKeys {
		if len(key) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("%w: key %s has the wrong size", ErrInvalidPrivateKey, kid)
		}
	}
	return &Verifier{keys: cfg.PublicKeys, issuer: cfg.Issuer, audience: cfg.Audience}, nil
}

// Verify parses and validates token and returns its principal.
func (v *Verifier) Verify(token string) (Principal, error) {
	var claims Claims
	opts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithExpirationRequired(),
		// Small leeway so minor clock differences between nodes do not reject
		// a fresh token.
		jwt.WithLeeway(30 * time.Second),
	}
	if v.issuer != "" {
		opts = append(opts, jwt.WithIssuer(v.issuer))
	}
	if v.audience != "" {
		opts = append(opts, jwt.WithAudience(v.audience))
	}
	parser := jwt.NewParser(opts...)
	if _, err := parser.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		key, ok := v.keys[kid]
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrUnknownKeyID, kid)
		}
		return key, nil
	}); err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return Principal{}, fmt.Errorf("%w: %w", ErrTokenExpired, err)
		default:
			return Principal{}, fmt.Errorf("%w: %w", ErrTokenInvalid, err)
		}
	}
	if claims.Subject == "" {
		return Principal{}, fmt.Errorf("%w: missing subject", ErrTokenInvalid)
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return Principal{}, fmt.Errorf("%w: bad subject", ErrTokenInvalid)
	}
	return Principal{UserID: userID, Roles: claims.Roles, SessionID: claims.SessionID}, nil
}

func audienceList(aud string) jwt.ClaimStrings {
	if aud == "" {
		return nil
	}
	return jwt.ClaimStrings{aud}
}
