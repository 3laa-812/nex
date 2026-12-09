package httpx

import (
	"encoding/base64"
	"encoding/json"

	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// NormalizeLimit applies the API default (20) and maximum (100).
// Zero or negative means the client omitted the parameter.
func NormalizeLimit(limit int) int {
	switch {
	case limit < 1:
		return defaultLimit
	case limit > maxLimit:
		return maxLimit
	default:
		return limit
	}
}

type cursorEnvelope struct {
	V int             `json:"v"`
	K json.RawMessage `json:"k"`
}

// EncodeCursor returns an opaque keyset cursor for the sort key.
func EncodeCursor(key any) (string, error) {
	raw, err := json.Marshal(key)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(cursorEnvelope{V: 1, K: raw})
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(body), nil
}

// DecodeCursor parses a cursor produced by EncodeCursor into dest.
// An empty cursor is not an error and leaves dest unchanged.
func DecodeCursor(cursor string, dest any) error {
	if cursor == "" {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return apperr.BadRequest("cursor is invalid")
	}
	var env cursorEnvelope
	if err := json.Unmarshal(raw, &env); err != nil || env.V != 1 || len(env.K) == 0 {
		return apperr.BadRequest("cursor is invalid")
	}
	if err := json.Unmarshal(env.K, dest); err != nil {
		return apperr.BadRequest("cursor is invalid")
	}
	return nil
}
